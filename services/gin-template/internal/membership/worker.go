package membership

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

const (
	appleWorkers     = 2
	appleMaxAttempts = 6
	expireBatchSize  = 200
)

func newUUID() string { return uuid.NewString() }

// Start 启动后台任务：苹果通知消费、超时关单、权益到期扫描、每日对账。
// 重复调用是安全的。
func (s *Service) Start(ctx context.Context) {
	s.jobOnce.Do(func() {
		// 先把未处理完的苹果通知重新入队，避免重启丢事件
		var pending []uint64
		if err := s.db.WithContext(ctx).Model(&model.AppleNotification{}).
			Where("status = ?", model.AppleNotificationPending).
			Order("id ASC").Limit(500).Pluck("id", &pending).Error; err == nil {
			for _, id := range pending {
				s.enqueueAppleNotification(id)
			}
		}

		for i := 0; i < appleWorkers; i++ {
			s.wg.Add(1)
			go s.notificationWorker(ctx)
		}
		s.wg.Add(1)
		go s.cronLoop(ctx)
	})
}

// Stop 等待后台任务退出
func (s *Service) Stop() {
	s.wg.Wait()
}

func (s *Service) enqueueAppleNotification(id uint64) {
	select {
	case s.jobs <- id:
	default:
		// 队列满时不阻塞回调请求，下次扫描会补上
		s.logger.Warn("苹果通知队列已满，等待兜底扫描", "notification_id", id)
	}
}

func (s *Service) notificationWorker(ctx context.Context) {
	defer s.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case id := <-s.jobs:
			s.processNotificationWithRetry(ctx, id)
		}
	}
}

func (s *Service) processNotificationWithRetry(ctx context.Context, id uint64) {
	backoff := time.Second
	for attempt := 1; attempt <= appleMaxAttempts; attempt++ {
		err := s.handleAppleNotificationRowSafely(ctx, id)
		if err == nil {
			s.markNotification(id, model.AppleNotificationDone, attempt, "")
			return
		}
		s.markNotification(id, model.AppleNotificationFailed, attempt, err.Error())
		s.logger.Warn("苹果通知处理失败", "notification_id", id, "attempt", attempt, "error", err)

		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff < 5*time.Minute {
			backoff *= 2
		}
	}
}

func (s *Service) handleAppleNotificationRowSafely(ctx context.Context, id uint64) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("处理苹果通知时发生异常")
		}
	}()
	if s.apple == nil {
		return ErrAppleNotConfigured
	}
	return s.handleAppleNotificationRow(ctx, id)
}

func (s *Service) markNotification(id uint64, status string, attempts int, lastError string) {
	updates := map[string]any{
		"status":     status,
		"attempts":   attempts,
		"last_error": lastError,
	}
	if err := s.db.Model(&model.AppleNotification{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		s.logger.Warn("更新苹果通知状态失败", "notification_id", id, "error", err)
	}
}

// cronLoop 定时任务：超时关单、权益到期扫描、每日对账。
func (s *Service) cronLoop(ctx context.Context) {
	defer s.wg.Done()

	pendingTicker := time.NewTicker(time.Minute)
	expireTicker := time.NewTicker(10 * time.Minute)
	reconcileTicker := time.NewTicker(24 * time.Hour)
	defer pendingTicker.Stop()
	defer expireTicker.Stop()
	defer reconcileTicker.Stop()

	// 启动后先各跑一次
	s.expirePendingOrders(ctx)
	s.expireEntitlements(ctx)

	reconcileEnabled := s.cfg == nil || s.cfg.Apple.ReconcileEnabled
	if reconcileEnabled {
		// 延迟 1 分钟，避开启动高峰期
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Minute):
		}
		if err := s.ReconcileApple(ctx); err != nil {
			s.logger.Warn("苹果对账失败", "error", err)
		}
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-pendingTicker.C:
			s.expirePendingOrders(ctx)
		case <-expireTicker.C:
			s.expireEntitlements(ctx)
		case <-reconcileTicker.C:
			if reconcileEnabled {
				if err := s.ReconcileApple(ctx); err != nil {
					s.logger.Warn("苹果对账失败", "error", err)
				}
			}
		}
	}
}

// expirePendingOrders 关闭超时未支付订单
func (s *Service) expirePendingOrders(ctx context.Context) {
	result := s.db.WithContext(ctx).Model(&model.MembershipOrder{}).
		Where("status = ? AND expire_at < ?", model.OrderStatusPending, time.Now()).
		Update("status", model.OrderStatusExpired)
	if result.Error != nil {
		s.logger.Warn("关闭超时订单失败", "error", result.Error)
		return
	}
	if result.RowsAffected > 0 {
		s.logger.Info("已关闭超时订单", "count", result.RowsAffected)
	}
}

// expireEntitlements 扫描已到期但未标记的权益，落失效流水
func (s *Service) expireEntitlements(ctx context.Context) {
	for {
		var batch []model.UserEntitlement
		err := s.db.WithContext(ctx).
			Where("is_active = true AND expire_at IS NOT NULL AND expire_at <= ?", time.Now()).
			Order("id ASC").Limit(expireBatchSize).Find(&batch).Error
		if err != nil {
			s.logger.Warn("扫描到期权益失败", "error", err)
			return
		}
		if len(batch) == 0 {
			return
		}
		for i := range batch {
			item := &batch[i]
			if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				if err := tx.Model(&model.UserEntitlement{}).
					Where("id = ? AND is_active = true", item.ID).
					Update("is_active", false).Error; err != nil {
					return err
				}
				return tx.Create(&model.EntitlementLog{
					UserID:         item.UserID,
					EntitlementKey: item.EntitlementKey,
					Action:         model.EntitlementActionExpire,
					OldExpireAt:    item.ExpireAt,
					NewExpireAt:    item.ExpireAt,
					SourceChannel:  item.SourceChannel,
					SourceOrderID:  item.SourceOrderID,
					Remark:         "权益到期自动失效",
				}).Error
			}); err != nil {
				s.logger.Warn("标记权益到期失败", "id", item.ID, "error", err)
			}
		}
		if len(batch) < expireBatchSize {
			return
		}
	}
}
