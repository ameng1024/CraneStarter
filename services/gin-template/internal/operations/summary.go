package operations

import (
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
	"context"
	"github.com/gin-gonic/gin"
	"time"
)

type runStats struct {
	Key         string `json:"-"`
	Completed   int64  `json:"finished_24h"`
	Failed      int64  `json:"failed_24h"`
	Interrupted int64  `json:"interrupted_24h"`
}
type jobView struct {
	model.ScheduledJob
	NextRun *time.Time `json:"next_run,omitempty"`
	runStats
}

func (s *Service) jobViews(ctx context.Context, jobs []model.ScheduledJob) ([]jobView, error) {
	var stats []runStats
	err := s.db.WithContext(ctx).Model(&model.JobRun{}).Select(`key, COUNT(*) AS completed,
 SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END) AS failed,
 SUM(CASE WHEN status='interrupted' THEN 1 ELSE 0 END) AS interrupted`).
		Where("started_at >= ? AND status IN ?", time.Now().Add(-24*time.Hour), []string{"success", "failed", "interrupted"}).Group("key").Scan(&stats).Error
	if err != nil {
		return nil, err
	}
	counts := map[string]runStats{}
	for _, row := range stats {
		counts[row.Key] = row
	}
	items := make([]jobView, 0, len(jobs))
	for _, job := range jobs {
		item := jobView{ScheduledJob: job, runStats: counts[job.Key]}
		if job.Enabled && job.LastRun != nil {
			next := job.LastRun.Add(time.Duration(job.Minutes) * time.Minute)
			item.NextRun = &next
		}
		items = append(items, item)
	}
	return items, nil
}

// Summary matches the settings menu. Message and refund counts use their own endpoints.
func (s *Service) summary(c *gin.Context) {
	ctx := c.Request.Context()
	db := s.db.WithContext(ctx)
	var staff, alerts, failed int64
	if err := db.Model(&model.Feedback{}).Where("status=? AND waiting_user=?", model.FeedbackStatusPending, false).Count(&staff).Error; err != nil {
		response.InternalError(c, err)
		return
	}
	if err := db.Model(&model.AlertEvent{}).Where("resolved_at IS NULL").Count(&alerts).Error; err != nil {
		response.InternalError(c, err)
		return
	}
	jobs, err := s.jobs(ctx)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	for _, job := range jobs {
		if job.Status == "failed" || job.Status == "interrupted" {
			failed++
		}
	}
	response.Success(c, gin.H{"waiting_staff": staff, "active_alerts": alerts, "failed_jobs": failed})
}
