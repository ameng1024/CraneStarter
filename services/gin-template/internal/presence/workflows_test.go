package presence

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/testhttp"
)

func presenceRoutes(t *testing.T, svc *Service) testhttp.API {
	t.Helper()
	h := NewHandler(svc, HandlerOptions{ClientIP: func(*gin.Context) string { return "127.0.0.1" }})
	r := gin.New()
	h.Register(r.Group("/me", func(c *gin.Context) { c.Set("uid", "reader") }), r.Group("/ops"))
	return testhttp.API{T: t, Handler: r}
}

func TestPresenceHeartbeatHistoryAndOffline(t *testing.T) {
	st, mr := newTestStore(t, 90*time.Second)
	svc := NewService(st, Config{MinHeartbeat: 10 * time.Second}, nil)
	api := presenceRoutes(t, svc)
	hb := Heartbeat{DeviceID: " phone ", Platform: " Android ", AppVersion: "1.2.3", OSVersion: " 15\n", Channel: strings.Repeat("字", 33)}
	var ack struct {
		Skipped bool
		TTL     int
	}
	api.JSON("POST", "/me/heartbeat", hb, &ack)
	require.False(t, ack.Skipped)
	require.Equal(t, 90, ack.TTL)
	api.JSON("POST", "/me/heartbeat", hb, &ack)
	require.True(t, ack.Skipped)
	mr.FastForward(11 * time.Second)
	api.JSON("POST", "/me/heartbeat", hb, &ack)
	require.False(t, ack.Skipped)
	api.JSON("POST", "/me/heartbeat", Heartbeat{DeviceID: "browser", Platform: PlatformWeb}, nil)
	var devices struct {
		Online  bool
		Devices []Session
		Total   int
	}
	api.JSON("GET", "/me/devices", nil, &devices)
	require.True(t, devices.Online)
	require.Len(t, devices.Devices, 2)
	var filtered ListResult
	api.JSON("GET", "/ops/online?platform=android&app_version=1.2&user_id=reader&keyword=phone&page=1&page_size=1", nil, &filtered)
	require.Equal(t, 1, filtered.Total)
	require.Len(t, filtered.Items, 1)
	require.Equal(t, "phone", filtered.Items[0].DeviceID)
	require.Equal(t, "15", filtered.Items[0].OSVersion)
	require.Equal(t, strings.Repeat("字", 32), filtered.Items[0].Channel)
	require.Equal(t, PlatformAndroid, filtered.Items[0].Platform)
	var stats Stats
	api.JSON("GET", "/ops/stats", nil, &stats)
	require.Equal(t, 2, stats.Total)
	require.Equal(t, 1, stats.ByPlatform["android"])
	var counts Stats
	api.JSON("GET", "/ops/count", nil, &counts)
	require.Equal(t, stats.Total, counts.Total)
	require.Equal(t, 1, counts.ByPlatform["web"])
	snap, err := svc.Sample(t.Context())
	require.NoError(t, err)
	require.Equal(t, 2, snap.Total)
	require.True(t, snap.At.Equal(snap.At.Truncate(SampleInterval)))
	var history struct {
		Points   []Snapshot
		Hours    int
		Interval int `json:"interval_seconds"`
	}
	api.JSON("GET", "/ops/history?hours=2", nil, &history)
	require.Equal(t, 2, history.Hours)
	require.Equal(t, int(SampleInterval.Seconds()), history.Interval)
	require.Len(t, history.Points, 1)
	require.Equal(t, snap.Total, history.Points[0].Total)
	api.JSON("POST", "/me/offline", gin.H{"device_id": "phone"}, nil)
	api.JSON("GET", "/ops/users/reader/online", nil, &devices)
	require.True(t, devices.Online)
	require.Len(t, devices.Devices, 1)
	require.Equal(t, "browser", devices.Devices[0].DeviceID)
	api.JSON("DELETE", "/ops/users/reader/devices/browser", nil, nil)
	online, err := svc.IsOnline(t.Context(), "reader")
	require.NoError(t, err)
	require.False(t, online)
	api.JSON("POST", "/ops/cleanup", nil, nil)
	count, err := svc.OnlineCount(t.Context(), PlatformWeb)
	require.NoError(t, err)
	require.Zero(t, count)
}

func TestPresenceBadInputsAndStoreOutage(t *testing.T) {
	st, _ := newTestStore(t, time.Minute)
	svc := NewService(st, Config{}, nil)
	api := presenceRoutes(t, svc)
	check := func(method, path, body string, status int) {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		api.Handler.ServeHTTP(rec, req)
		require.Equal(t, status, rec.Code, "%s %s", method, path)
		var failure struct {
			Code    int
			Message string
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &failure))
		require.Equal(t, status, failure.Code)
		require.NotEmpty(t, failure.Message)
	}
	check("POST", "/me/heartbeat", `{}`, http.StatusBadRequest)
	check("POST", "/me/heartbeat", `{"device_id":"x","platform":"unknown"}`, http.StatusBadRequest)
	check("POST", "/me/offline", `{}`, http.StatusBadRequest)
	check("GET", "/ops/online?platform=bad", "", http.StatusBadRequest)
	require.NoError(t, st.rdb.Close())
	for _, path := range []string{"/me/devices", "/ops/online", "/ops/stats", "/ops/count", "/ops/history", "/ops/users/reader/online"} {
		check("GET", path, "", http.StatusServiceUnavailable)
	}
	check("POST", "/ops/cleanup", "", http.StatusServiceUnavailable)
	check("POST", "/me/offline", `{"device_id":"phone"}`, http.StatusServiceUnavailable)
	check("DELETE", "/ops/users/reader/devices/phone", "", http.StatusServiceUnavailable)
	_, err := svc.Sample(t.Context())
	require.ErrorIs(t, err, ErrUnavailable)
}
