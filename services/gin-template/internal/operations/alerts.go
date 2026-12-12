package operations

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"time"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

func (s *Service) watch(ctx context.Context) {
	defer close(s.watchDone)
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for ctx.Err() == nil {
		if err := s.check(ctx); err != nil && ctx.Err() == nil {
			slog.Error("告警检查失败", "error", err)
		}
		select {
		case <-ctx.Done():
		case <-tick.C:
		}
	}
}

func (s *Service) check(ctx context.Context) error {
	db := s.db.WithContext(ctx)
	var p model.AlertPolicy
	if err := db.First(&p, 1).Error; err != nil {
		// A database outage cannot be logged to that same database.
		if !s.dbDown && ctx.Err() == nil {
			s.downAt = time.Now()
			s.downDelivery = s.notify(s.lastPolicy, "无法读取数据库，请检查服务与数据库连接")
			s.dbDown = true
		}
		return err
	}
	if s.dbDown {
		// The outage notification already ran when the database was offline.
		event := model.AlertEvent{Key: "database", Detail: "数据库访问异常", CreatedAt: s.downAt, Delivery: s.downDelivery}
		if err := db.Create(&event).Error; err != nil {
			return err
		}
		s.dbDown = false
	}
	if err := s.event(ctx, p, "database", "", false); err != nil {
		return err
	}
	if p != s.lastPolicy {
		s.samples = map[string]int{}
		s.lastPolicy = p
	}
	if s.monitor != nil {
		o := s.monitor.Overview()
		if n := len(o.History); n > 0 && !o.History[n-1].At.Equal(s.lastSample) {
			point := o.History[n-1]
			s.lastSample = point.At
			var disk *float64
			if o.Disk != nil {
				disk = &o.Disk.Percent
			}
			for _, v := range []struct {
				key, name string
				value     *float64
				limit     int
			}{
				{"cpu", "CPU", point.CPUPercent, p.CPU}, {"memory", "内存", point.MemoryPercent, p.Memory}, {"disk", "根分区", disk, p.Disk},
			} {
				if v.value == nil {
					s.samples[v.key] = 0
					continue
				}
				if err := s.sample(ctx, p, v.key, v.name, *v.value, v.limit); err != nil {
					return err
				}
			}
		}
	}
	jobs, err := s.jobs(ctx)
	if err != nil {
		return err
	}
	for _, job := range jobs {
		if job.Status != "success" && job.Status != "failed" {
			continue
		}
		if err := s.event(ctx, p, "job."+job.Key, job.Name+"执行失败", job.Status == "failed"); err != nil {
			return err
		}
	}
	if err := s.event(ctx, p, "http", "5 分钟内至少 10 次服务端错误", s.errorBurst(time.Now())); err != nil {
		return err
	}
	var count int64
	if err := db.Model(&model.MessageDelivery{}).Where("verification = '' AND status IN ? AND updated_at > ?", []string{"failed", "unknown"}, time.Now().Add(-10*time.Minute)).Count(&count).Error; err != nil {
		return err
	}
	return s.event(ctx, p, "delivery", fmt.Sprintf("10 分钟内有 %d 条外部消息失败或待确认", count), count >= 3)
}

func (s *Service) sample(ctx context.Context, p model.AlertPolicy, key, name string, value float64, limit int) error {
	if value < float64(limit) {
		s.samples[key] = 0
		return s.event(ctx, p, key, "", false)
	}
	s.samples[key]++
	if s.samples[key] < p.Samples {
		return nil
	}
	return s.event(ctx, p, key, fmt.Sprintf("%s 使用率 %.1f%%，连续 %d 次达到 %d%%", name, value, p.Samples, limit), true)
}

// Single writer (watch). An incident remains open until the condition clears.
func (s *Service) event(ctx context.Context, p model.AlertPolicy, key, detail string, active bool) error {
	db := s.db.WithContext(ctx)
	var rows []model.AlertEvent
	if err := db.Where("key = ? AND resolved_at IS NULL", key).Limit(1).Find(&rows).Error; err != nil {
		return err
	}
	if !active {
		if len(rows) == 0 {
			return nil
		}
		event := &rows[0]
		if err := db.Model(event).Update("resolved_at", time.Now()).Error; err != nil {
			return err
		}
		if p.Recovery && p.Email != "" {
			result := s.send(p, "系统告警已恢复", "已恢复。原告警："+event.Detail)
			return db.Model(event).Update("recovery_delivery", result).Error
		}
		return nil
	}
	if len(rows) > 0 {
		return nil
	}
	e := model.AlertEvent{Key: key, Detail: detail, Delivery: "pending"}
	if err := db.Create(&e).Error; err != nil {
		return err
	}
	slog.Warn("系统告警", "detail", detail)
	return db.Model(&e).Update("delivery", s.notify(p, detail)).Error
}
func (s *Service) notify(p model.AlertPolicy, detail string) string {
	return s.send(p, "系统异常告警", detail)
}
func (s *Service) send(p model.AlertPolicy, subject, detail string) string {
	if p.Email == "" {
		return "local"
	}
	if s.mail == nil || !s.mail.Enabled() {
		return "disabled"
	}
	if err := s.mail.Send(p.Email, subject, "<p>"+html.EscapeString(detail)+"</p>"); err != nil {
		slog.Error("告警邮件发送失败", "error", err)
		return "failed"
	}
	return "submitted"
}
