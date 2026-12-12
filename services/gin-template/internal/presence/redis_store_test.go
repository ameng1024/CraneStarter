package presence

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestStore(t *testing.T, ttl time.Duration) (*RedisStore, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	return NewRedisStore(rdb, ttl, 100), mr
}

func TestTouchAndGet(t *testing.T) {
	st, _ := newTestStore(t, 90*time.Second)
	ctx := context.Background()
	now := time.Now().UTC()

	sn := Session{UserID: "u1", DeviceID: "d1", Platform: PlatformIOS, AppVersion: "1.0.0", LastSeenAt: now, ExpireAt: now.Add(90 * time.Second)}
	if err := st.Touch(ctx, sn); err != nil {
		t.Fatalf("touch: %v", err)
	}
	got, err := st.Get(ctx, "u1", "d1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.AppVersion != "1.0.0" || got.Platform != PlatformIOS {
		t.Fatalf("unexpected session: %+v", got)
	}

	if _, err := st.Get(ctx, "u1", "missing"); err != ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestTouchRefreshesTTL(t *testing.T) {
	st, mr := newTestStore(t, 30*time.Second)
	ctx := context.Background()

	for i := 0; i < 4; i++ {
		sn := Session{UserID: "u2", DeviceID: "d2", Platform: PlatformAndroid, AppVersion: "2.1.0"}
		if err := st.Touch(ctx, sn); err != nil {
			t.Fatalf("touch #%d: %v", i, err)
		}
		mr.FastForward(20 * time.Second)
	}
	// 累计 80s，远超单次 TTL，但每次心跳都续期，应当仍在线
	if _, err := st.Get(ctx, "u2", "d2"); err != nil {
		t.Fatalf("expected session alive after heartbeats, got %v", err)
	}
}

func TestExpiryMakesOffline(t *testing.T) {
	st, mr := newTestStore(t, 30*time.Second)
	ctx := context.Background()

	sn := Session{UserID: "u3", DeviceID: "d3", Platform: PlatformWeb, ExpireAt: time.Now().UTC().Add(30 * time.Second)}
	if err := st.Touch(ctx, sn); err != nil {
		t.Fatalf("touch: %v", err)
	}
	mr.FastForward(31 * time.Second)

	if _, err := st.Get(ctx, "u3", "d3"); err != ErrNotFound {
		t.Fatalf("want offline, got %v", err)
	}
	res, err := st.ListOnline(ctx, ListQuery{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if res.Total != 0 {
		t.Fatalf("want 0 online, got %d", res.Total)
	}
}

func TestListFiltersAndPagination(t *testing.T) {
	st, _ := newTestStore(t, 90*time.Second)
	ctx := context.Background()
	base := time.Now().UTC()

	seed := []Session{
		{UserID: "u10", DeviceID: "a", Platform: PlatformIOS, AppVersion: "1.2.0", LastSeenAt: base, ExpireAt: base.Add(90 * time.Second)},
		{UserID: "u11", DeviceID: "b", Platform: PlatformAndroid, AppVersion: "2.0.0", LastSeenAt: base.Add(time.Second), ExpireAt: base.Add(90 * time.Second)},
		{UserID: "u12", DeviceID: "c", Platform: PlatformIOS, AppVersion: "1.3.0", LastSeenAt: base.Add(2 * time.Second), ExpireAt: base.Add(90 * time.Second)},
	}
	for _, sn := range seed {
		if err := st.Touch(ctx, sn); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	all, err := st.ListOnline(ctx, ListQuery{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if all.Total != 3 || len(all.Items) != 2 {
		t.Fatalf("want total=3 page=2, got total=%d len=%d", all.Total, len(all.Items))
	}
	// 按最后活跃倒序
	if all.Items[0].UserID != "u12" {
		t.Fatalf("want newest first, got %s", all.Items[0].UserID)
	}

	ios, err := st.ListOnline(ctx, ListQuery{Platform: PlatformIOS})
	if err != nil {
		t.Fatalf("list ios: %v", err)
	}
	if ios.Total != 2 {
		t.Fatalf("want 2 ios, got %d", ios.Total)
	}

	ver, err := st.ListOnline(ctx, ListQuery{AppVersion: "1."})
	if err != nil {
		t.Fatalf("list version: %v", err)
	}
	if ver.Total != 2 {
		t.Fatalf("want 2 on 1.x, got %d", ver.Total)
	}

	byUser, err := st.ListOnline(ctx, ListQuery{UserID: "u11"})
	if err != nil {
		t.Fatalf("list user: %v", err)
	}
	if byUser.Total != 1 || byUser.Items[0].DeviceID != "b" {
		t.Fatalf("unexpected user filter result: %+v", byUser)
	}
}

func TestStatsAndRemove(t *testing.T) {
	st, _ := newTestStore(t, 90*time.Second)
	ctx := context.Background()

	sessions := []Session{
		{UserID: "u20", DeviceID: "x1", Platform: PlatformIOS, AppVersion: "1.0.0"},
		{UserID: "u20", DeviceID: "x2", Platform: PlatformWeb, AppVersion: "1.0.0"},
		{UserID: "u21", DeviceID: "y1", Platform: PlatformAndroid, AppVersion: "2.0.0"},
	}
	for _, sn := range sessions {
		if err := st.Touch(ctx, sn); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	st2, err := st.Stats(ctx)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if st2.Total != 3 {
		t.Fatalf("want 3, got %d", st2.Total)
	}
	if st2.ByPlatform["ios"] != 1 || st2.ByPlatform["web"] != 1 || st2.ByPlatform["android"] != 1 {
		t.Fatalf("unexpected platform stats: %+v", st2.ByPlatform)
	}

	devices, err := st.ListByUser(ctx, "u20")
	if err != nil || len(devices) != 2 {
		t.Fatalf("want 2 devices for user u20, got %v err=%v", len(devices), err)
	}

	if err := st.Remove(ctx, "u20", "x1"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if n, _ := st.Count(ctx, PlatformIOS, ""); n != 0 {
		t.Fatalf("want 0 ios after remove, got %d", n)
	}
	n, err := st.Count(ctx, "", "")
	if err != nil || n != 2 {
		t.Fatalf("want 2 total after remove, got %d err=%v", n, err)
	}
}

func TestCleanupRemovesStaleIndex(t *testing.T) {
	st, mr := newTestStore(t, 10*time.Second)
	ctx := context.Background()

	// 注入可控时钟，让 Redis 的 key 过期与业务时间基准保持一致
	clock := time.Now().UTC()
	st.SetClock(func() time.Time { return clock })

	sn := Session{UserID: "u30", DeviceID: "z", Platform: PlatformIOS, ExpireAt: clock.Add(10 * time.Second)}
	if err := st.Touch(ctx, sn); err != nil {
		t.Fatalf("touch: %v", err)
	}
	clock = clock.Add(11 * time.Second)
	mr.FastForward(11 * time.Second)

	if _, err := st.Cleanup(ctx); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	// 索引清完后，按平台统计不会再有残留
	if n, _ := st.Count(ctx, PlatformIOS, ""); n != 0 {
		t.Fatalf("want 0 after cleanup, got %d", n)
	}
}

func TestServiceRejectsBadPayload(t *testing.T) {
	st, _ := newTestStore(t, 90*time.Second)
	svc := NewService(st, Config{}, nil)
	ctx := context.Background()

	if _, err := svc.Heartbeat(ctx, "u1", Heartbeat{DeviceID: "d", Platform: "symbian"}, ""); err != ErrInvalidHeartbeat {
		t.Fatalf("want ErrInvalidHeartbeat for bad platform, got %v", err)
	}
	if _, err := svc.Heartbeat(ctx, "", Heartbeat{DeviceID: "d", Platform: PlatformIOS}, ""); err != ErrInvalidHeartbeat {
		t.Fatalf("want ErrInvalidHeartbeat for bad uid, got %v", err)
	}
	sn, err := svc.Heartbeat(ctx, "u1", Heartbeat{DeviceID: "d", Platform: PlatformIOS, AppVersion: "1.0.0"}, "1.1.1.1")
	if err != nil || sn == nil {
		t.Fatalf("valid heartbeat failed: %v", err)
	}
	if sn.IP != "1.1.1.1" || sn.AppVersion != "1.0.0" {
		t.Fatalf("unexpected session: %+v", sn)
	}
}

func TestServiceRateLimitSkipsWrite(t *testing.T) {
	st, _ := newTestStore(t, 90*time.Second)
	svc := NewService(st, Config{MinHeartbeat: 10 * time.Second}, nil)
	ctx := context.Background()

	first, err := svc.Heartbeat(ctx, "u5", Heartbeat{DeviceID: "d5", Platform: PlatformIOS}, "")
	if err != nil || first == nil {
		t.Fatalf("first heartbeat failed: %v", err)
	}
	second, err := svc.Heartbeat(ctx, "u5", Heartbeat{DeviceID: "d5", Platform: PlatformIOS}, "")
	if err != nil {
		t.Fatalf("second heartbeat error: %v", err)
	}
	if second != nil {
		t.Fatalf("expected second heartbeat to be rate-limited (nil session)")
	}
}

func TestServiceOnlineSummary(t *testing.T) {
	st, _ := newTestStore(t, 90*time.Second)
	svc := NewService(st, Config{}, nil)
	ctx := context.Background()

	for i, p := range []Platform{PlatformIOS, PlatformIOS, PlatformWeb} {
		uid := "sum-" + strconv.Itoa(i)
		if _, err := svc.Heartbeat(ctx, uid, Heartbeat{DeviceID: "d", Platform: p}, ""); err != nil {
			t.Fatalf("heartbeat: %v", err)
		}
	}

	byPlatform, total, err := svc.OnlineSummary(ctx)
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if total != 3 {
		t.Fatalf("want total 3, got %d", total)
	}
	if byPlatform["ios"] != 2 || byPlatform["web"] != 1 {
		t.Fatalf("unexpected summary: %+v", byPlatform)
	}
}

func TestSnapshotHistoryTrimsOldPoints(t *testing.T) {
	st, _ := newTestStore(t, 90*time.Second)
	ctx := context.Background()
	base := time.Now().UTC()
	st.SetClock(func() time.Time { return base })

	// 窗口外的点先写入，随后被新点的裁剪顺带清掉
	if err := st.AppendSnapshot(ctx, Snapshot{At: base.Add(-48 * time.Hour), Total: 99}); err != nil {
		t.Fatalf("append old: %v", err)
	}
	if err := st.AppendSnapshot(ctx, Snapshot{
		At:         base.Add(-time.Hour),
		Total:      3,
		ByPlatform: map[string]int{"ios": 3},
	}); err != nil {
		t.Fatalf("append: %v", err)
	}

	points, err := st.History(ctx, base.Add(-24*time.Hour))
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(points) != 1 {
		t.Fatalf("want 1 point in window, got %d", len(points))
	}
	if points[0].Total != 3 || points[0].ByPlatform["ios"] != 3 {
		t.Fatalf("unexpected point: %+v", points[0])
	}

	// 24 小时窗口外的查询能看到被保留的旧点，用来验证裁剪时机
	all, err := st.History(ctx, base.Add(-72*time.Hour))
	if err != nil {
		t.Fatalf("history all: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("want 1 point after trim, got %d", len(all))
	}
}

func TestServiceSampleAndHistory(t *testing.T) {
	st, _ := newTestStore(t, 90*time.Second)
	svc := NewService(st, Config{}, nil)
	ctx := context.Background()

	if _, err := svc.Heartbeat(ctx, "u1", Heartbeat{DeviceID: "d1", Platform: PlatformIOS}, ""); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}

	snap, err := svc.Sample(ctx)
	if err != nil {
		t.Fatalf("sample: %v", err)
	}
	if snap.Total != 1 || snap.ByPlatform["ios"] != 1 {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}

	points, err := svc.History(ctx, 24)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(points) != 1 || points[0].Total != 1 {
		t.Fatalf("unexpected history: %+v", points)
	}

	// 超出上限的 hours 会被钳到 7 天，不应报错
	if _, err := svc.History(ctx, 10000); err != nil {
		t.Fatalf("history clamped: %v", err)
	}
}

func TestNextSampleAtAlignsToHalfHour(t *testing.T) {
	cases := []struct{ now, want string }{
		{"2026-12-10T02:38:16Z", "2026-12-10T03:00:00Z"},
		{"2026-12-10T03:00:00Z", "2026-12-10T03:30:00Z"},
		{"2026-12-10T03:29:59Z", "2026-12-10T03:30:00Z"},
		{"2026-12-10T23:45:00+08:00", "2026-12-10T16:00:00Z"},
	}
	for _, tc := range cases {
		now, err := time.Parse(time.RFC3339, tc.now)
		if err != nil {
			t.Fatalf("parse %s: %v", tc.now, err)
		}
		got := nextSampleAt(now, SampleInterval).UTC().Format(time.RFC3339)
		if got != tc.want {
			t.Errorf("nextSampleAt(%s) = %s, want %s", tc.now, got, tc.want)
		}
	}
}

func TestSampleSnapsToHalfHourBoundary(t *testing.T) {
	st, _ := newTestStore(t, 90*time.Second)
	svc := NewService(st, Config{}, nil)

	snap, err := svc.Sample(context.Background())
	if err != nil {
		t.Fatalf("sample: %v", err)
	}
	if snap.At.Second() != 0 || snap.At.Nanosecond() != 0 || snap.At.Minute()%30 != 0 {
		t.Fatalf("snapshot not aligned to half hour: %s", snap.At)
	}
}

func TestPlatformCountsBeyondSample(t *testing.T) {
	st, _ := newTestStore(t, time.Minute)
	st.maxScan = 2
	ctx := t.Context()
	for i := 0; i < 3; i++ {
		sn := Session{UserID: "u", DeviceID: strconv.Itoa(i), Platform: PlatformIOS, AppVersion: "1.0", ExpireAt: time.Now().Add(time.Minute)}
		if err := st.Touch(ctx, sn); err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			stats, err := st.Stats(ctx)
			if err != nil || stats.VersionsTruncated || stats.Total != 2 {
				t.Fatalf("at limit: %+v %v", stats, err)
			}
		}
		if i == 2 {
			sn.Platform = PlatformAndroid
			if err := st.Touch(ctx, sn); err != nil {
				t.Fatal(err)
			}
		}
	}
	stats, err := st.Stats(ctx)
	if err != nil || !stats.VersionsTruncated || stats.Total != 3 || stats.ByPlatform[string(PlatformIOS)] != 2 || stats.ByPlatform[string(PlatformAndroid)] != 1 {
		t.Fatalf("over limit: %+v %v", stats, err)
	}
}
