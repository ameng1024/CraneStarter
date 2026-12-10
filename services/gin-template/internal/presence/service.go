package presence

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"
)

// Store 在线状态存储抽象。换成 Postgres 或内存实现时只改这一层。
type Store interface {
	Touch(ctx context.Context, sn Session) error
	Remove(ctx context.Context, userID string, deviceID string) error
	Get(ctx context.Context, userID string, deviceID string) (Session, error)
	ListByUser(ctx context.Context, userID string) ([]Session, error)
	ListOnline(ctx context.Context, q ListQuery) (ListResult, error)
	Count(ctx context.Context, platform Platform, version string) (int, error)
	Stats(ctx context.Context) (Stats, error)
	Cleanup(ctx context.Context) (int, error)
	AppendSnapshot(ctx context.Context, snap Snapshot) error
	History(ctx context.Context, since time.Time) ([]Snapshot, error)
}

// RateLimiter 心跳限流抽象，RedisStore 已实现。
type RateLimiter interface {
	AllowHeartbeat(ctx context.Context, userID string, deviceID string, minInterval time.Duration) bool
}

// LastActiveRecorder 可选钩子：把最近活跃时间落到 PG，供用户管理列表展示
// 「最后活跃于 X」。实现必须是异步、幂等、可失败的，不能阻塞心跳。
type LastActiveRecorder interface {
	RecordLastActive(ctx context.Context, userID string, at time.Time)
}

// Config 服务参数。零值可用，全部有安全默认。
type Config struct {
	TTL          time.Duration // 在线保持时长，建议 = 心跳间隔 * 3
	MinHeartbeat time.Duration // 同一设备最小上报间隔，防刷
	OpTimeout    time.Duration // 单次存储操作超时
	MaxScan      int           // 列表/统计扫描上限
	Logger       *slog.Logger
}

func (c Config) withDefaults() Config {
	if c.TTL <= 0 {
		c.TTL = 90 * time.Second
	}
	if c.MinHeartbeat <= 0 {
		c.MinHeartbeat = 10 * time.Second
	}
	if c.OpTimeout <= 0 {
		c.OpTimeout = 800 * time.Millisecond
	}
	if c.MaxScan <= 0 {
		c.MaxScan = 5000
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	return c
}

// Service 业务层：参数校验、限流、超时、降级、埋点。
type Service struct {
	store    Store
	limiter  RateLimiter
	recorder LastActiveRecorder
	cfg      Config
}

// NewService 构造服务。recorder 可为 nil。
func NewService(store Store, cfg Config, recorder LastActiveRecorder) *Service {
	cfg = cfg.withDefaults()
	svc := &Service{store: store, cfg: cfg, recorder: recorder}
	if rl, ok := store.(RateLimiter); ok {
		svc.limiter = rl
	}
	return svc
}

// Heartbeat 处理一次心跳。成功返回最新会话。
//
// 健壮性约定：
//   - 参数非法 → ErrInvalidHeartbeat，路由层返回 400，客户端应修正而非无脑重试
//   - 存储故障 → ErrUnavailable，路由层返回 503，客户端退避重试；不影响业务接口可用
//   - 限流命中 → 返回 (nil, nil)，视为成功但跳过写入，避免移动端重试风暴
func (s *Service) Heartbeat(ctx context.Context, userID string, hb Heartbeat, ip string) (*Session, error) {
	if userID == "" {
		return nil, ErrInvalidHeartbeat
	}
	hb = sanitizeHeartbeat(hb)
	if hb.DeviceID == "" || !hb.Platform.Valid() {
		return nil, ErrInvalidHeartbeat
	}

	if s.limiter != nil && !s.limiter.AllowHeartbeat(ctx, userID, hb.DeviceID, s.cfg.MinHeartbeat) {
		return nil, nil
	}

	now := time.Now().UTC()
	sn := Session{
		UserID:     userID,
		DeviceID:   hb.DeviceID,
		Platform:   hb.Platform,
		AppVersion: hb.AppVersion,
		OSVersion:  hb.OSVersion,
		Channel:    hb.Channel,
		IP:         ip,
		LastSeenAt: now,
		ExpireAt:   now.Add(s.cfg.TTL),
	}

	opCtx, cancel := context.WithTimeout(ctx, s.cfg.OpTimeout)
	defer cancel()
	if err := s.store.Touch(opCtx, sn); err != nil {
		s.cfg.Logger.Error("presence heartbeat failed", "user_id", userID, "device_id", hb.DeviceID, "err", err)
		return nil, ErrUnavailable
	}

	if s.recorder != nil {
		s.recordAsync(userID, now)
	}
	return &sn, nil
}

// Offline 主动下线（退出登录、切换账号、解绑设备）。
func (s *Service) Offline(ctx context.Context, userID string, deviceID string) error {
	if userID == "" || deviceID == "" {
		return ErrInvalidHeartbeat
	}
	opCtx, cancel := context.WithTimeout(ctx, s.cfg.OpTimeout)
	defer cancel()
	if err := s.store.Remove(opCtx, userID, deviceID); err != nil {
		s.cfg.Logger.Error("presence offline failed", "user_id", userID, "device_id", deviceID, "err", err)
		return ErrUnavailable
	}
	return nil
}

// MyDevices 当前用户多端在线情况。
func (s *Service) MyDevices(ctx context.Context, userID string) ([]Session, error) {
	opCtx, cancel := context.WithTimeout(ctx, s.cfg.OpTimeout)
	defer cancel()
	list, err := s.store.ListByUser(opCtx, userID)
	if err != nil {
		return nil, ErrUnavailable
	}
	if list == nil {
		list = []Session{}
	}
	sortSessionsByLastSeen(list)
	return list, nil
}

// IsOnline 单个用户是否在线（任意设备）。
func (s *Service) IsOnline(ctx context.Context, userID string) (bool, error) {
	list, err := s.MyDevices(ctx, userID)
	if err != nil {
		return false, err
	}
	return len(list) > 0, nil
}

// List 后台在线列表。
func (s *Service) List(ctx context.Context, q ListQuery) (ListResult, error) {
	opCtx, cancel := context.WithTimeout(ctx, s.cfg.OpTimeout*2)
	defer cancel()
	res, err := s.store.ListOnline(opCtx, q)
	if err != nil {
		s.cfg.Logger.Error("presence list failed", "err", err)
		return ListResult{}, ErrUnavailable
	}
	if res.Items == nil {
		res.Items = []Session{}
	}
	return res, nil
}

// Stats 在线总览。
func (s *Service) Stats(ctx context.Context) (Stats, error) {
	opCtx, cancel := context.WithTimeout(ctx, s.cfg.OpTimeout*2)
	defer cancel()
	st, err := s.store.Stats(opCtx)
	if err != nil {
		s.cfg.Logger.Error("presence stats failed", "err", err)
		return Stats{}, ErrUnavailable
	}
	if st.ByPlatform == nil {
		st.ByPlatform = map[string]int{}
	}
	if st.ByVersion == nil {
		st.ByVersion = []VersionCount{}
	}
	return st, nil
}

// OnlineCount 轻量在线计数，只走 zcount，不读会话内容。
// 侧边栏角标每 10~15 秒轮询一次，必须比 /stats 便宜一个数量级。
// platform 传空表示全部。
func (s *Service) OnlineCount(ctx context.Context, platform Platform) (int, error) {
	opCtx, cancel := context.WithTimeout(ctx, s.cfg.OpTimeout)
	defer cancel()
	n, err := s.store.Count(opCtx, platform, "")
	if err != nil {
		s.cfg.Logger.Warn("presence count failed", "err", err)
		return 0, ErrUnavailable
	}
	return n, nil
}

// OnlineSummary 总数 + 各平台分布，全部由 zcount 得出，返回给菜单角标的 tooltip。
func (s *Service) OnlineSummary(ctx context.Context) (map[string]int, int, error) {
	out := make(map[string]int, len(AllPlatforms())+1)
	total := 0
	for _, p := range AllPlatforms() {
		n, err := s.OnlineCount(ctx, p)
		if err != nil {
			return nil, 0, err
		}
		out[string(p)] = n
		total += n
	}
	return out, total, nil
}

// RunCleanup 周期清理索引残留，配合 time.Ticker 或 cron 调用。
func (s *Service) RunCleanup(ctx context.Context) (int, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	n, err := s.store.Cleanup(opCtx)
	if err != nil {
		s.cfg.Logger.Warn("presence cleanup failed", "err", err)
		return 0, err
	}
	if n > 0 {
		s.cfg.Logger.Info("presence cleanup done", "removed", n)
	}
	return n, nil
}

func (s *Service) recordAsync(userID string, at time.Time) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				s.cfg.Logger.Error("presence recorder panic", "recover", r)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		s.recorder.RecordLastActive(ctx, userID, at)
	}()
}

// sanitizeHeartbeat 截断超长字段、去掉控制字符，防止脏数据把 Redis 和后台表格撑坏。
func sanitizeHeartbeat(hb Heartbeat) Heartbeat {
	hb.DeviceID = clampStr(hb.DeviceID, 64)
	hb.AppVersion = clampStr(hb.AppVersion, 32)
	hb.OSVersion = clampStr(hb.OSVersion, 32)
	hb.Channel = clampStr(hb.Channel, 32)
	hb.Platform = Platform(strings.ToLower(strings.TrimSpace(string(hb.Platform))))
	return hb
}

func clampStr(s string, max int) string {
	s = strings.TrimSpace(stripControl(s))
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max])
}

func stripControl(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
}

// IsNotFound 便于路由层区分 404 与其他错误。
func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

// SampleInterval 是历史曲线的采样间隔：每半小时整点（:00 / :30）落一个点。
const SampleInterval = 30 * time.Minute

// Sample 计算当前在线快照并写入历史。供定时采样和接口手动触发使用。
// At 会向下取整到采样间隔边界，保证点落在整点/半点上。
func (s *Service) Sample(ctx context.Context) (Snapshot, error) {
	opCtx, cancel := context.WithTimeout(ctx, s.cfg.OpTimeout)
	defer cancel()

	stats, err := s.store.Stats(opCtx)
	if err != nil {
		return Snapshot{}, ErrUnavailable
	}
	at := time.Now().UTC().Truncate(SampleInterval)
	snap := Snapshot{At: at, Total: stats.Total, ByPlatform: stats.ByPlatform}
	if err := s.store.AppendSnapshot(opCtx, snap); err != nil {
		s.cfg.Logger.Error("presence snapshot failed", "err", err)
		return Snapshot{}, ErrUnavailable
	}
	return snap, nil
}

// History 返回最近 hours 小时的采样点（升序）。hours 上限 7 天，防止一次拉太多。
func (s *Service) History(ctx context.Context, hours int) ([]Snapshot, error) {
	if hours <= 0 {
		hours = 24
	}
	if hours > 24*7 {
		hours = 24 * 7
	}
	opCtx, cancel := context.WithTimeout(ctx, 2*s.cfg.OpTimeout)
	defer cancel()

	points, err := s.store.History(opCtx, time.Now().UTC().Add(-time.Duration(hours)*time.Hour))
	if err != nil {
		s.cfg.Logger.Error("presence history failed", "err", err)
		return nil, ErrUnavailable
	}
	if points == nil {
		points = []Snapshot{}
	}
	return points, nil
}

// RunSamplerLoop 在每个采样边界（默认整点与半点）采一个点，ctx 取消时退出。
// 启动时不立即补点，而是等到下一个整点/半点，保证曲线上的点都对齐在 :00 / :30。
func (s *Service) RunSamplerLoop(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = SampleInterval
	}
	for {
		timer := time.NewTimer(time.Until(nextSampleAt(time.Now(), interval)))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if _, err := s.Sample(ctx); err != nil {
			s.cfg.Logger.Warn("presence snapshot skipped", "err", err)
		}
	}
}

// nextSampleAt 返回严格晚于 now 的下一个采样边界，按 UTC 纪元对齐（30 分钟整除一天）。
func nextSampleAt(now time.Time, interval time.Duration) time.Time {
	return now.UTC().Truncate(interval).Add(interval)
}

// TTL 返回在线保持时长，供调用方计算心跳间隔（建议 TTL/3）。
func (s *Service) TTL() time.Duration { return s.cfg.TTL }

// RunCleanupLoop 周期清理索引残留，ctx 取消时退出。建议每 5 分钟一次。
func (s *Service) RunCleanupLoop(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = s.RunCleanup(ctx)
		}
	}
}
