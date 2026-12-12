package operations

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
	"aurvis.cn/crane-starter/gin-template/internal/testhttp"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

type recorder struct{ sent int }

func (*recorder) Enabled() bool               { return true }
func (r *recorder) Send(_, _, _ string) error { r.sent++; return nil }

func fixture(t *testing.T) (*Service, testhttp.API) {
	db := testdb.Open(t, &model.ScheduledJob{}, &model.JobRun{}, &model.AlertPolicy{}, &model.AlertEvent{}, &model.MessageDelivery{})
	s := New(db, nil, &recorder{})
	g := gin.New()
	s.Register(g.Group("/ops"))
	return s, testhttp.API{T: t, Handler: g}
}

func TestSchedulerRetryAndManualRun(t *testing.T) {
	s, api := fixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	var calls atomic.Int32
	s.Add("demo", "示例", 10, func(ctx context.Context) error {
		if calls.Add(1) == 1 {
			return errors.New("temporary")
		}
		return nil
	})
	require.NoError(t, s.Start(ctx))
	defer func() { cancel(); s.Wait() }()
	require.Eventually(t, func() bool { return calls.Load() == 1 }, 2*time.Second, 10*time.Millisecond)
	api.Reject("POST", "/ops/jobs/demo/run", nil, 400)
	api.Reject("POST", "/ops/jobs/missing/run", nil, 404)
	api.Reject("PUT", "/ops/jobs/demo", gin.H{"minutes": 0, "enabled": true}, 400)
	api.JSON("PUT", "/ops/jobs/demo", gin.H{"minutes": 20, "enabled": false, "retries": 0}, nil)
	var runs []model.JobRun
	require.Eventually(t, func() bool {
		api.JSON("GET", "/ops/runs?key=demo", nil, &runs)
		return len(runs) == 1 && runs[0].Status == "success"
	}, 8*time.Second, 40*time.Millisecond)
	require.Equal(t, 2, runs[0].Attempts)
	var jobs []model.ScheduledJob
	api.JSON("GET", "/ops/jobs", nil, &jobs)
	require.False(t, jobs[0].Enabled)
	require.Equal(t, 20, jobs[0].Minutes)
	require.ErrorIs(t, s.launch(jobs[0], "timer"), errBusy)
	api.JSON("POST", "/ops/jobs/demo/run", nil, nil)
	require.Eventually(t, func() bool { return calls.Load() == 3 }, 2*time.Second, 10*time.Millisecond)
}

func TestAlertsOnlyNotifyOnceUntilRecovery(t *testing.T) {
	s, api := fixture(t)
	p := model.AlertPolicy{CPU: 90, Memory: 85, Disk: 85, Samples: 2, Email: "ops@example.test"}
	api.JSON("PUT", "/ops/alerts", p, nil)
	api.Reject("PUT", "/ops/alerts", gin.H{"cpu": 120}, 400)
	for _, v := range []float64{91, 80, 91, 92, 99, 50, 95, 94} {
		require.NoError(t, s.sample(t.Context(), p, "cpu", "CPU", v, p.CPU))
	}
	var res struct {
		Events []model.AlertEvent
		Policy model.AlertPolicy
	}
	api.JSON("GET", "/ops/alerts", nil, &res)
	require.Len(t, res.Events, 2)
	require.Nil(t, res.Events[0].ResolvedAt)
	require.NotNil(t, res.Events[1].ResolvedAt)
	require.Equal(t, 2, s.mail.(*recorder).sent)
	require.Equal(t, p.Email, res.Policy.Email)
	require.Equal(t, "submitted", res.Events[0].Delivery)
}

func TestJobFailureAndDeliveryAlerts(t *testing.T) {
	s, _ := fixture(t)
	db := s.db
	require.NoError(t, db.Create(&model.AlertPolicy{ID: 1, CPU: 90, Memory: 90, Disk: 90, Samples: 2}).Error)
	require.NoError(t, db.Create(&model.ScheduledJob{Key: "retention", Name: "清理", Status: "failed"}).Error)
	for _, id := range []string{"a", "b", "c"} {
		require.NoError(t, db.Create(&model.MessageDelivery{MessageID: id, UserID: "u", Channel: "email", Status: "failed"}).Error)
	}
	require.NoError(t, s.check(t.Context()))
	require.NoError(t, s.check(t.Context()))
	var events []model.AlertEvent
	require.NoError(t, db.Find(&events).Error)
	require.Len(t, events, 2)
	require.NoError(t, db.Model(&model.ScheduledJob{}).Where("key = ?", "retention").Update("status", "success").Error)
	require.NoError(t, db.Where("status = ?", "failed").Delete(&model.MessageDelivery{}).Error)
	require.NoError(t, s.check(t.Context()))
	var count int64
	require.NoError(t, db.Model(&model.AlertEvent{}).Where("resolved_at IS NULL").Count(&count).Error)
	require.Zero(t, count)
}

func TestObserveHTTP(t *testing.T) {
	s, _ := fixture(t)
	g := gin.New()
	g.Use(s.ObserveHTTP)
	g.GET("/error", func(c *gin.Context) { response.InternalError(c, nil) })
	g.GET("/invalid", func(c *gin.Context) { response.BadRequest(c, "invalid") })
	api := testhttp.API{T: t, Handler: g}
	for i := 0; i < 9; i++ {
		api.Reject("GET", "/error", nil, 500)
	}
	api.Reject("GET", "/invalid", nil, 400)
	require.False(t, s.errorBurst(time.Now()))
	api.Reject("GET", "/error", nil, 500)
	require.True(t, s.errorBurst(time.Now()))
	require.False(t, s.errorBurst(time.Now().Add(6*time.Minute)))
}

func TestAlertTestAndRecovery(t *testing.T) {
	s, api := fixture(t)
	p := model.AlertPolicy{ID: 1, CPU: 90, Disk: 90, Memory: 90, Samples: 1, Recovery: true}
	require.NoError(t, s.db.Create(&p).Error)
	api.Reject("POST", "/ops/alerts/test", nil, 400)
	p.Email = "demo@example.test"
	api.JSON("PUT", "/ops/alerts", p, nil)
	api.JSON("POST", "/ops/alerts/test", nil, nil)
	for _, active := range []bool{true, true, false, false} {
		require.NoError(t, s.event(t.Context(), p, "cpu", "CPU 过高", active))
	}
	require.Equal(t, 3, s.mail.(*recorder).sent)
	var events []model.AlertEvent
	require.NoError(t, s.db.Find(&events).Error)
	require.Len(t, events, 1)
	require.Equal(t, "submitted", events[0].RecoveryDelivery)
	require.NotNil(t, events[0].ResolvedAt)
}

func TestOpsQueueAndDailyRuns(t *testing.T) {
	s, api := fixture(t)
	db := s.db
	require.NoError(t, db.AutoMigrate(&model.Feedback{}))
	for _, f := range []model.Feedback{{ID: "a", Status: "pending"}, {ID: "b", Status: "pending", WaitingUser: true}, {ID: "c", Status: "done"}} {
		require.NoError(t, db.Create(&f).Error)
	}
	now := time.Now().UTC().Truncate(time.Second)
	job := model.ScheduledJob{Key: "retention", Name: "清理", Status: "failed", Enabled: true, Minutes: 30, LastRun: &now}
	require.NoError(t, db.Create(&job).Error)
	require.NoError(t, db.Create(&model.AlertEvent{Key: "cpu"}).Error)
	for i, status := range []string{"success", "failed", "interrupted", "running", "failed"} {
		at := now
		if i == 4 {
			at = at.Add(-25 * time.Hour)
		}
		require.NoError(t, db.Create(&model.JobRun{Key: job.Key, StartedAt: at, Status: status}).Error)
	}
	var counts map[string]int
	api.JSON("GET", "/ops/summary", nil, &counts)
	require.Equal(t, map[string]int{"waiting_staff": 1, "active_alerts": 1, "failed_jobs": 1}, counts)
	var items []jobView
	api.JSON("GET", "/ops/jobs", nil, &items)
	require.Len(t, items, 1)
	require.EqualValues(t, 3, items[0].Completed)
	require.EqualValues(t, 1, items[0].Interrupted)
	require.EqualValues(t, 1, items[0].Failed)
	require.True(t, items[0].NextRun.Equal(now.Add(30*time.Minute)))
	api.JSON("PUT", "/ops/jobs/retention", gin.H{"enabled": false, "minutes": 20}, nil)
	items = nil
	api.JSON("GET", "/ops/jobs", nil, &items)
	require.Nil(t, items[0].NextRun)
	require.Contains(t, failureReason(context.DeadlineExceeded, "apple"), "超时")
	require.Contains(t, failureReason(errors.New("internal"), "presence"), "Redis")
}

func TestDatabaseRecoveryDoesNotResendFailure(t *testing.T) {
	s, _ := fixture(t)
	p := model.AlertPolicy{ID: 1, CPU: 90, Memory: 90, Disk: 90, Samples: 1, Email: "ops@example.test", Recovery: true}
	require.NoError(t, s.db.Create(&p).Error)
	s.dbDown = true
	s.downAt = time.Now().UTC().Add(-time.Minute).Truncate(time.Second)
	s.downDelivery = "submitted"
	require.NoError(t, s.check(t.Context()))
	require.NoError(t, s.check(t.Context()))
	var event model.AlertEvent
	require.NoError(t, s.db.Where("key=?", "database").First(&event).Error)
	require.NotNil(t, event.ResolvedAt)
	require.True(t, event.CreatedAt.Equal(s.downAt))
	require.Equal(t, "submitted", event.Delivery)
	require.Equal(t, "submitted", event.RecoveryDelivery)
	require.Equal(t, 1, s.mail.(*recorder).sent)
}
