package presence

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	keyPrefix    = "presence:u:"
	idxAllKey    = "presence:idx:all"
	idxPlatFmt   = "presence:idx:p:%s"
	rateLimitFmt = "presence:rl:%s:%s"
	historyKey   = "presence:history"
)

const (
	// 采样点保留 25 小时：够 24 小时曲线，又不会无限增长。
	historyRetention = 25 * time.Hour
	historyTTL       = 48 * time.Hour
)

// RedisStore 基于 Redis 的在线状态存储。
//
// 数据结构：
//   - presence:u:{uid}:{device}  string(JSON)  TTL=ttl，心跳覆盖写即续期
//   - presence:idx:all           zset score=ExpireAt(unix 秒浮点) member=上面的 key
//   - presence:idx:p:{platform}  zset 同上，按平台分索引，避免统计时扫全库
//
// 在线判定的唯一依据是「key 存在且未过期」，不使用 bool 状态位，
// 因此进程崩溃、客户端被系统杀死都不会留下假在线数据。
type RedisStore struct {
	rdb     *redis.Client
	ttl     time.Duration
	maxScan int
	now     func() time.Time
}

// NewRedisStore 构造 Redis 存储。maxScan 为单次列表/统计最多读取的在线会话数，
// 超过后结果标记 Truncated，防止大表把内存打爆。
func NewRedisStore(rdb *redis.Client, ttl time.Duration, maxScan int) *RedisStore {
	if ttl <= 0 {
		ttl = 90 * time.Second
	}
	if maxScan <= 0 {
		maxScan = 5000
	}
	return &RedisStore{rdb: rdb, ttl: ttl, maxScan: maxScan, now: time.Now}
}

// SetClock 注入自定义时钟，仅用于单元测试（配合 miniredis 时间旅行）。
// 生产环境不要调用。
func (s *RedisStore) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

func sessionKey(userID string, deviceID string) string {
	return keyPrefix + userID + ":" + deviceID
}

func platformIdxKey(p Platform) string {
	return fmt.Sprintf(idxPlatFmt, p)
}

func scoreOf(t time.Time) float64 {
	return float64(t.UnixNano()) / 1e9
}

func scoreStr(t time.Time) string {
	return strconv.FormatFloat(scoreOf(t), 'f', 6, 64)
}

// Touch 写入或刷新一条在线会话，并同步更新两个索引。
func (s *RedisStore) Touch(ctx context.Context, sn Session) error {
	if sn.ExpireAt.IsZero() {
		sn.ExpireAt = s.now().Add(s.ttl)
	}
	if sn.LastSeenAt.IsZero() {
		sn.LastSeenAt = s.now()
	}
	payload, err := jsonMarshal(sn)
	if err != nil {
		return fmt.Errorf("presence: marshal session: %w", err)
	}
	key := sessionKey(sn.UserID, sn.DeviceID)
	score := scoreOf(sn.ExpireAt)
	pipe := s.rdb.Pipeline()
	pipe.Set(ctx, key, payload, s.ttl)
	pipe.ZAdd(ctx, idxAllKey, redis.Z{Score: score, Member: key})
	for _, p := range AllPlatforms() {
		if p != sn.Platform {
			pipe.ZRem(ctx, platformIdxKey(p), key)
		}
	}
	pipe.ZAdd(ctx, platformIdxKey(sn.Platform), redis.Z{Score: score, Member: key})
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("presence: touch: %w", err)
	}
	return nil
}

// Remove 主动下线（用户退出登录、解绑设备）。
func (s *RedisStore) Remove(ctx context.Context, userID string, deviceID string) error {
	key := sessionKey(userID, deviceID)
	pipe := s.rdb.Pipeline()
	pipe.Del(ctx, key)
	pipe.ZRem(ctx, idxAllKey, key)
	for _, p := range AllPlatforms() {
		pipe.ZRem(ctx, platformIdxKey(p), key)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("presence: remove: %w", err)
	}
	return nil
}

// Get 读取单条会话。
func (s *RedisStore) Get(ctx context.Context, userID string, deviceID string) (Session, error) {
	key := sessionKey(userID, deviceID)
	raw, err := s.rdb.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return Session{}, ErrNotFound
		}
		return Session{}, fmt.Errorf("presence: get: %w", err)
	}
	var sn Session
	if err := jsonUnmarshal(raw, &sn); err != nil {
		return Session{}, fmt.Errorf("presence: unmarshal: %w", err)
	}
	if !sn.ExpireAt.After(s.now()) {
		return Session{}, ErrNotFound
	}
	return sn, nil
}

// ListByUser 返回某用户全部在线设备。
func (s *RedisStore) ListByUser(ctx context.Context, userID string) ([]Session, error) {
	pattern := sessionKey(userID, "*")
	keys, err := s.scanKeys(ctx, pattern, 200)
	if err != nil {
		return nil, err
	}
	sessions, stale, err := s.hydrate(ctx, keys)
	if err != nil {
		return nil, err
	}
	s.dropStale(ctx, stale)
	return sessions, nil
}

// ListOnline 在线列表，支持平台 / 版本 / 用户 / 关键字过滤与分页。
func (s *RedisStore) ListOnline(ctx context.Context, q ListQuery) (ListResult, error) {
	now := s.now()
	keys, truncated, err := s.onlineKeys(ctx, q.Platform, now)
	if err != nil {
		return ListResult{}, err
	}
	sessions, stale, err := s.hydrate(ctx, keys)
	if err != nil {
		return ListResult{}, err
	}
	s.dropStale(ctx, stale)

	filtered := make([]Session, 0, len(sessions))
	for _, sn := range sessions {
		if q.UserID != "" && sn.UserID != q.UserID {
			continue
		}
		if q.AppVersion != "" && !strings.HasPrefix(sn.AppVersion, q.AppVersion) {
			continue
		}
		if q.Keyword != "" {
			kw := strings.ToLower(q.Keyword)
			hit := strings.Contains(strings.ToLower(sn.DeviceID), kw) ||
				strings.Contains(strings.ToLower(sn.UserID), kw)
			if !hit {
				continue
			}
		}
		filtered = append(filtered, sn)
	}

	sortSessionsByLastSeen(filtered)

	page, size := normalizePage(q.Page, q.PageSize)
	total := len(filtered)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}

	return ListResult{
		Items:       filtered[start:end],
		Total:       total,
		Page:        page,
		PageSize:    size,
		Truncated:   truncated,
		GeneratedAt: now,
	}, nil
}

// Count 在线数统计。platform 为空统计全部；version 非空时按前缀匹配。
func (s *RedisStore) Count(ctx context.Context, platform Platform, version string) (int, error) {
	now := s.now()
	if version == "" {
		idx := idxAllKey
		if platform != "" && platform.Valid() {
			idx = platformIdxKey(platform)
		}
		n, err := s.rdb.ZCount(ctx, idx, scoreStr(now), "+inf").Result()
		if err != nil {
			return 0, fmt.Errorf("presence: zcount: %w", err)
		}
		return int(n), nil
	}
	keys, _, err := s.onlineKeys(ctx, platform, now)
	if err != nil {
		return 0, err
	}
	sessions, _, err := s.hydrate(ctx, keys)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, sn := range sessions {
		if strings.HasPrefix(sn.AppVersion, version) {
			n++
		}
	}
	return n, nil
}

// Stats 平台分布 + 版本分布一次取回，给后台总览卡片用。
func (s *RedisStore) Stats(ctx context.Context) (Stats, error) {
	now := s.now()
	keys, truncated, err := s.onlineKeys(ctx, "", now)
	if err != nil {
		return Stats{}, err
	}
	sessions, stale, err := s.hydrate(ctx, keys)
	if err != nil {
		return Stats{}, err
	}
	s.dropStale(ctx, stale)

	byPlatform := make(map[string]int, len(AllPlatforms()))
	for _, p := range AllPlatforms() {
		byPlatform[string(p)] = 0
	}
	type vkey struct {
		p Platform
		v string
	}
	verMap := make(map[vkey]int)
	for _, sn := range sessions {
		byPlatform[string(sn.Platform)]++
		v := sn.AppVersion
		if v == "" {
			v = "unknown"
		}
		verMap[vkey{sn.Platform, v}]++
	}

	byVersion := make([]VersionCount, 0, len(verMap))
	for k, c := range verMap {
		byVersion = append(byVersion, VersionCount{Platform: k.p, Version: k.v, Count: c})
	}
	sortVersionCounts(byVersion)

	st := Stats{
		Total:       len(sessions),
		ByPlatform:  byPlatform,
		ByVersion:   byVersion,
		GeneratedAt: now,
	}
	if truncated {
		st.VersionsTruncated = true
		pipe := s.rdb.Pipeline()
		total := pipe.ZCount(ctx, idxAllKey, scoreStr(now), "+inf")
		platforms := map[string]*redis.IntCmd{}
		for _, p := range AllPlatforms() {
			platforms[string(p)] = pipe.ZCount(ctx, platformIdxKey(p), scoreStr(now), "+inf")
		}
		if _, err := pipe.Exec(ctx); err != nil {
			return Stats{}, err
		}
		st.Total = int(total.Val())
		for name, count := range platforms {
			st.ByPlatform[name] = int(count.Val())
		}
	}
	return st, nil
}

// Cleanup 清理索引里已过期的成员（key 已被 Redis 自动删除，索引需要手动瘦身）。
// 建议每 5 分钟跑一次。
func (s *RedisStore) Cleanup(ctx context.Context) (int, error) {
	now := scoreStr(s.now())
	removed, err := s.rdb.ZRemRangeByScore(ctx, idxAllKey, "-inf", now).Result()
	if err != nil {
		return 0, fmt.Errorf("presence: cleanup all: %w", err)
	}
	platKeys, err := s.scanKeys(ctx, "presence:idx:p:*", 100)
	if err != nil {
		return int(removed), err
	}
	pipe := s.rdb.Pipeline()
	for _, k := range platKeys {
		pipe.ZRemRangeByScore(ctx, k, "-inf", now)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return int(removed), fmt.Errorf("presence: cleanup platform: %w", err)
	}
	return int(removed), nil
}

// ---- 内部实现 ----

func (s *RedisStore) onlineKeys(ctx context.Context, platform Platform, now time.Time) ([]string, bool, error) {
	idx := idxAllKey
	if platform != "" && platform.Valid() {
		idx = platformIdxKey(platform)
	}
	keys, err := s.rdb.ZRangeByScore(ctx, idx, &redis.ZRangeBy{
		Min:    scoreStr(now),
		Max:    "+inf",
		Offset: 0,
		Count:  int64(s.maxScan + 1),
	}).Result()
	if err != nil {
		return nil, false, fmt.Errorf("presence: zrangebyscore: %w", err)
	}
	truncated := len(keys) > s.maxScan
	if truncated {
		keys = keys[:s.maxScan]
	}
	return keys, truncated, nil
}

func (s *RedisStore) hydrate(ctx context.Context, keys []string) ([]Session, []string, error) {
	if len(keys) == 0 {
		return nil, nil, nil
	}
	vals, err := s.rdb.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, nil, fmt.Errorf("presence: mget: %w", err)
	}
	now := s.now()
	sessions := make([]Session, 0, len(vals))
	stale := make([]string, 0, 8)
	for i, v := range vals {
		raw, ok := v.(string)
		if !ok || raw == "" { // key 已过期，但索引还留着
			stale = append(stale, keys[i])
			continue
		}
		var sn Session
		if err := jsonUnmarshal([]byte(raw), &sn); err != nil {
			stale = append(stale, keys[i])
			continue
		}
		if !sn.ExpireAt.After(now) {
			stale = append(stale, keys[i])
			continue
		}
		sessions = append(sessions, sn)
	}
	return sessions, stale, nil
}

func (s *RedisStore) dropStale(ctx context.Context, stale []string) {
	if len(stale) == 0 {
		return
	}
	pipe := s.rdb.Pipeline()
	pipe.ZRem(ctx, idxAllKey, toInterfaces(stale)...)
	for _, p := range AllPlatforms() {
		pipe.ZRem(ctx, platformIdxKey(p), toInterfaces(stale)...)
	}
	_, _ = pipe.Exec(ctx) // 自愈失败不影响主流程
}

func (s *RedisStore) scanKeys(ctx context.Context, pattern string, count int64) ([]string, error) {
	var cursor uint64
	out := make([]string, 0, 64)
	for {
		keys, next, err := s.rdb.Scan(ctx, cursor, pattern, count).Result()
		if err != nil {
			return out, fmt.Errorf("presence: scan: %w", err)
		}
		out = append(out, keys...)
		cursor = next
		if cursor == 0 {
			return out, nil
		}
		if int64(len(out)) >= int64(s.maxScan) {
			return out, nil
		}
	}
}

func normalizePage(page, size int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 200 {
		size = 200
	}
	return page, size
}

func toInterfaces(ss []string) []interface{} {
	out := make([]interface{}, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// AppendSnapshot 落一个历史采样点。写入同时裁掉窗口外的旧点，
// 不依赖后台任务，即使清理协程挂了 zset 也不会无限长。
func (s *RedisStore) AppendSnapshot(ctx context.Context, snap Snapshot) error {
	if snap.At.IsZero() {
		snap.At = s.now()
	}
	payload, err := jsonMarshal(snap)
	if err != nil {
		return fmt.Errorf("presence: marshal snapshot: %w", err)
	}

	pipe := s.rdb.TxPipeline()
	pipe.ZAdd(ctx, historyKey, redis.Z{Score: scoreOf(snap.At), Member: string(payload)})
	pipe.ZRemRangeByScore(ctx, historyKey, "-inf", scoreStr(snap.At.Add(-historyRetention)))
	pipe.Expire(ctx, historyKey, historyTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("presence: append snapshot: %w", err)
	}
	return nil
}

// History 返回 since 之后的采样点，按时间升序。损坏的单条会被跳过，
// 不影响整条曲线。
func (s *RedisStore) History(ctx context.Context, since time.Time) ([]Snapshot, error) {
	raw, err := s.rdb.ZRangeByScore(ctx, historyKey, &redis.ZRangeBy{
		Min: scoreStr(since),
		Max: "+inf",
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("presence: read history: %w", err)
	}

	points := make([]Snapshot, 0, len(raw))
	for _, item := range raw {
		var snap Snapshot
		if err := jsonUnmarshal([]byte(item), &snap); err != nil {
			continue
		}
		points = append(points, snap)
	}
	return points, nil
}
