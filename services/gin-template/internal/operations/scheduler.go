// Package operations runs a fixed registry of maintenance jobs in a single server process.
package operations

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/hostmonitor"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/mail"
)

type Task func(context.Context) error
type Service struct {
	db              *gorm.DB
	monitor         *hostmonitor.Monitor
	mail            mail.Sender
	tasks           map[string]Task
	defaults        []model.ScheduledJob
	ctx             context.Context
	mu              sync.Mutex
	running         map[string]bool
	wg              sync.WaitGroup
	done, watchDone chan struct{}
	samples         map[string]int
	lastSample      time.Time
	dbDown          bool
	downAt          time.Time
	downDelivery    string
	lastPolicy      model.AlertPolicy
	errorMu         sync.Mutex
	recentErrors    []time.Time
}

func New(db *gorm.DB, monitor *hostmonitor.Monitor, sender mail.Sender) *Service {
	s := &Service{db: db, monitor: monitor, mail: sender, tasks: map[string]Task{}, running: map[string]bool{}, done: make(chan struct{}), watchDone: make(chan struct{}), samples: map[string]int{}}
	s.Add("retention", "清理 30 天前的执行记录和已恢复告警", 1440, func(ctx context.Context) error {
		cutoff := time.Now().AddDate(0, 0, -30)
		if err := db.WithContext(ctx).Where("resolved_at < ?", cutoff).Delete(&model.AlertEvent{}).Error; err != nil {
			return err
		}
		return db.WithContext(ctx).Where("started_at < ? AND status <> ?", cutoff, "running").Delete(&model.JobRun{}).Error
	})
	return s
}

// Add registers a trusted handler before Start. Never accept executable code via HTTP.
func (s *Service) Add(key, name string, minutes int, task Task) {
	s.defaults = append(s.defaults, model.ScheduledJob{Key: key, Name: name, Minutes: minutes, Enabled: true, Retries: 1})
	s.tasks[key] = task
}
func (s *Service) Start(ctx context.Context) error {
	s.ctx = ctx
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "key"}}, DoUpdates: clause.AssignmentColumns([]string{"name"})}).Create(&s.defaults).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.AlertPolicy{ID: 1, CPU: 90, Memory: 90, Disk: 90, Samples: 3}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.ScheduledJob{}).Where("status = ?", "interrupted").Update("last_run", nil).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.JobRun{}).Where("status = ?", "running").Updates(map[string]any{"status": "interrupted", "detail": "服务重启"}).Error; err != nil {
			return err
		}
		return tx.Model(&model.ScheduledJob{}).Where("status = ?", "running").Updates(map[string]any{"status": "interrupted", "last_run": nil}).Error
	}); err != nil {
		return err
	}
	go func() {
		defer close(s.done)
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for ctx.Err() == nil {
			jobs, err := s.jobs(ctx)
			if err != nil {
				slog.Error("读取定时任务失败", "error", err)
			}
			for _, job := range jobs {
				if job.Enabled && (job.LastRun == nil || time.Since(*job.LastRun) >= time.Duration(job.Minutes)*time.Minute) {
					if err := s.launch(job, "timer"); err != nil && !errors.Is(err, errBusy) {
						slog.Error("启动任务失败", "error", err)
					}
				}
			}
			select {
			case <-ctx.Done():
			case <-ticker.C:
			}
		}
		// launch checks ctx under the same mutex before adding workers.
		s.mu.Lock()
		s.mu.Unlock()
		s.wg.Wait()
	}()
	go s.watch(ctx)
	return nil
}

func (s *Service) Wait() { <-s.done; <-s.watchDone }

func (s *Service) jobs(ctx context.Context) ([]model.ScheduledJob, error) {
	keys := make([]string, 0, len(s.tasks))
	for k := range s.tasks {
		keys = append(keys, k)
	}
	var rows []model.ScheduledJob
	err := s.db.WithContext(ctx).Where("key IN ?", keys).Order("key").Find(&rows).Error
	return rows, err
}

var errBusy = errors.New("任务正在运行")

func (s *Service) launch(job model.ScheduledJob, trigger string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx.Err() != nil {
		return s.ctx.Err()
	}
	if s.running[job.Key] {
		return errBusy
	}
	task, ok := s.tasks[job.Key]
	if !ok {
		return gorm.ErrRecordNotFound
	}
	run := model.JobRun{Key: job.Key, StartedAt: time.Now(), Trigger: trigger, Status: "running"}
	err := s.db.WithContext(s.ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.Model(&model.ScheduledJob{}).Where("key = ?", job.Key)
		if trigger == "timer" {
			q = q.Where("enabled = ? AND minutes = ? AND (last_run IS NULL OR last_run <= ?)", true, job.Minutes, run.StartedAt.Add(-time.Duration(job.Minutes)*time.Minute))
		}
		result := q.Updates(map[string]any{"status": "running", "last_run": run.StartedAt})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errBusy
		}
		return tx.Create(&run).Error
	})
	if err != nil {
		return err
	}
	s.running[job.Key] = true
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer func() { s.mu.Lock(); delete(s.running, job.Key); s.mu.Unlock() }()
		for run.Attempts <= job.Retries && s.ctx.Err() == nil {
			run.Attempts++
			err = invoke(s.ctx, task)
			if err == nil || run.Attempts > job.Retries {
				break
			}
			select {
			case <-s.ctx.Done():
			case <-time.After(3 * time.Second):
			}
		}
		run.DurationMS = time.Since(run.StartedAt).Milliseconds()
		run.Status = "success"
		if s.ctx.Err() != nil {
			run.Status = "interrupted"
			run.Detail = "服务关闭"
		} else if err != nil {
			slog.Error("任务失败", "key", job.Key, "run", run.ID, "error", err)
			run.Status = "failed"
			run.Detail = failureReason(err, job.Key)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Save(&run).Error; err != nil {
				return err
			}
			return tx.Model(&model.ScheduledJob{}).Where("key = ?", job.Key).Update("status", run.Status).Error
		}); err != nil {
			slog.Error("任务结果写入失败", "error", err)
		}
	}()
	return nil
}

func invoke(ctx context.Context, task Task) (err error) {
	defer func() {
		if v := recover(); v != nil {
			slog.Error("任务异常", "panic", v)
			err = errors.New("task panic")
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	return task(ctx)
}

// Show the failed operation and a useful next step, never raw driver errors.
func failureReason(err error, key string) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "执行超时，请检查服务负载及依赖响应"
	}
	if errors.Is(err, context.Canceled) {
		return "执行已取消"
	}
	reasons := map[string]string{
		"orders":       "关闭超时订单未完成，请检查订单库及锁等待",
		"entitlements": "到期权益处理未完成，请检查权益变更流水",
		"apple":        "苹果通知入队失败，请检查通知积压与消费状态",
		"presence":     "在线索引清理失败，请检查 Redis 连接",
		"retention":    "历史记录清理失败，请检查数据库负载",
	}
	if msg := reasons[key]; msg != "" {
		return msg
	}
	return "执行失败，请按任务名和记录编号查看服务日志"
}
