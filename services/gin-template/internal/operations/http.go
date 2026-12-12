package operations

import (
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

func (s *Service) Register(g *gin.RouterGroup) {
	g.GET("/summary", s.summary)
	g.POST("/alerts/test", func(c *gin.Context) {
		var p model.AlertPolicy
		if err := s.db.WithContext(c.Request.Context()).First(&p, 1).Error; err != nil {
			response.InternalError(c, err)
			return
		}
		if p.Email == "" || s.mail == nil || !s.mail.Enabled() {
			response.BadRequest(c, "请先配置 SMTP 并保存接收邮箱")
			return
		}
		if s.send(p, "系统告警测试", "测试邮件，当前没有触发新的告警。") != "submitted" {
			response.BadRequest(c, "测试邮件提交失败，请核对邮件配置")
			return
		}
		response.Success(c, gin.H{"delivery": "submitted"})
	})
	g.GET("/jobs", func(c *gin.Context) {
		jobs, err := s.jobs(c.Request.Context())
		if err != nil {
			response.InternalError(c, err)
			return
		}
		items, err := s.jobViews(c.Request.Context(), jobs)
		if err != nil {
			response.InternalError(c, err)
			return
		}
		response.Success(c, items)
	})
	g.PUT("/jobs/:key", func(c *gin.Context) {
		var req struct {
			Enabled *bool `json:"enabled" binding:"required"`
			Minutes int   `json:"minutes" binding:"min=1,max=1440"`
			Retries int   `json:"retries" binding:"min=0,max=3"`
		}
		key := c.Param("key")
		if s.tasks[key] == nil || c.ShouldBindJSON(&req) != nil {
			response.BadRequest(c, "任务或参数无效")
			return
		}
		result := s.db.WithContext(c.Request.Context()).Model(&model.ScheduledJob{}).Where("key = ?", key).Updates(map[string]any{"enabled": *req.Enabled, "minutes": req.Minutes, "retries": req.Retries})
		if result.Error != nil {
			response.InternalError(c, result.Error)
			return
		}
		response.Success(c, nil)
	})
	g.POST("/jobs/:key/run", func(c *gin.Context) {
		var job model.ScheduledJob
		if s.tasks[c.Param("key")] == nil {
			response.NotFound(c, "任务不存在")
			return
		}
		if err := s.db.WithContext(c.Request.Context()).Where("key = ?", c.Param("key")).Take(&job).Error; err != nil {
			response.InternalError(c, err)
			return
		}
		err := s.launch(job, "manual")
		if errors.Is(err, errBusy) {
			response.BadRequest(c, err.Error())
			return
		}
		if err != nil {
			response.InternalError(c, err)
			return
		}
		response.Success(c, nil)
	})
	g.GET("/runs", func(c *gin.Context) {
		q := s.db.WithContext(c.Request.Context())
		if key := c.Query("key"); key != "" {
			q = q.Where("key = ?", key)
		}
		if c.Query("failed") == "true" {
			q = q.Where("status IN ?", []string{"failed", "interrupted"})
		}
		var rows []model.JobRun
		if err := q.Order("id DESC").Limit(200).Find(&rows).Error; err != nil {
			response.InternalError(c, err)
			return
		}
		response.Success(c, rows)
	})
	g.GET("/alerts", func(c *gin.Context) {
		db := s.db.WithContext(c.Request.Context())
		var p model.AlertPolicy
		var events []model.AlertEvent
		if err := db.First(&p, 1).Error; err != nil {
			response.InternalError(c, err)
			return
		}
		if err := db.Order("CASE WHEN resolved_at IS NULL THEN 0 ELSE 1 END, id DESC").Limit(200).Find(&events).Error; err != nil {
			response.InternalError(c, err)
			return
		}
		response.Success(c, gin.H{"policy": p, "events": events, "mail_enabled": s.mail != nil && s.mail.Enabled()})
	})
	g.PUT("/alerts", func(c *gin.Context) {
		var p model.AlertPolicy
		if c.ShouldBindJSON(&p) != nil || strings.ContainsAny(p.Email, "\r\n") {
			response.BadRequest(c, "阈值或收件邮箱不正确")
			return
		}
		p.ID = 1
		if err := s.db.WithContext(c.Request.Context()).Save(&p).Error; err != nil {
			response.InternalError(c, err)
			return
		}
		response.Success(c, p)
	})
}

// ObserveHTTP counts only server failures, including errors in HTTP 200 envelopes.
// Keeping the ten latest timestamps bounds memory even in a sustained outage.
func (s *Service) ObserveHTTP(c *gin.Context) {
	c.Next()
	if c.Writer.Status() < 500 && c.GetInt(response.ResponseCodeKey) < 500 {
		return
	}
	s.errorMu.Lock()
	defer s.errorMu.Unlock()
	s.recentErrors = append(s.recentErrors, time.Now())
	if len(s.recentErrors) > 10 {
		s.recentErrors = s.recentErrors[1:]
	}
}
func (s *Service) errorBurst(now time.Time) bool {
	s.errorMu.Lock()
	defer s.errorMu.Unlock()
	return len(s.recentErrors) == 10 && now.Sub(s.recentErrors[0]) < 5*time.Minute
}
