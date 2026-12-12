package messagecenter

import (
	"context"
	"errors"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

const (
	deliveryPending   = "pending"
	deliverySending   = "sending"
	deliverySubmitted = "submitted"
	deliverySkipped   = "skipped"
	deliveryFailed    = "failed"
	deliveryUnknown   = "unknown"
)

// Run processes persistent delivery jobs. A stalled job is marked unknown so it
// can't silently send the same notification twice after an interrupted request.
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if err := s.processDeliveries(ctx); err != nil && ctx.Err() == nil {
			slog.Error("message delivery worker", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) processDeliveries(ctx context.Context) error {
	db := s.db.WithContext(ctx)
	if err := db.Model(&model.MessageDelivery{}).Where("status = ? AND updated_at < ?", deliverySending, time.Now().Add(-5*time.Minute)).
		Updates(map[string]any{"status": deliveryUnknown, "reason": "发送中断或超时，请核对渠道结果"}).Error; err != nil {
		return err
	}
	var jobs []model.MessageDelivery
	if err := db.Where("status = ?", deliveryPending).Order("created_at, message_id, user_id, channel").Limit(20).Find(&jobs).Error; err != nil {
		return err
	}
	for _, job := range jobs {
		if err := ctx.Err(); err != nil {
			return err
		}
		jobQuery := func(db *gorm.DB) *gorm.DB {
			return db.Model(&model.MessageDelivery{}).Where("message_id = ? AND user_id = ? AND channel = ?", job.MessageID, job.UserID, job.Channel)
		}
		claim := jobQuery(db).Where("status = ?", deliveryPending).Update("status", deliverySending)
		if claim.Error != nil {
			return claim.Error
		}
		if claim.RowsAffected == 0 {
			continue
		}
		// Stop claiming on cancellation but allow the current send and receipt to finish.
		sendCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 18*time.Second)
		status := s.deliver(sendCtx, &job)
		stop()
		finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		err := jobQuery(s.db.WithContext(finishCtx)).Where("status = ?", deliverySending).
			Updates(map[string]any{"status": status, "provider_id": job.ProviderID, "reason": job.Reason}).Error
		cancel()
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) deliver(ctx context.Context, job *model.MessageDelivery) string {
	job.Reason = ""
	result := func(status, reason string) string { job.Reason = reason; return status }
	db := s.db.WithContext(ctx)
	var msg model.Message
	if err := db.Select("kind").Where("id = ?", job.MessageID).Take(&msg).Error; err != nil {
		return result(deliveryFailed, "无法读取消息")
	}
	var user model.User
	if err := db.Select("id", "email").Where("id = ? AND disabled = ?", job.UserID, false).Take(&user).Error; err != nil {
		return result(missingTarget(err), "未能读取可用的用户账号")
	}
	key := "user-message"
	if msg.Kind == kindAnnouncement {
		key = "system-message"
	}
	var optOut int64
	if err := db.Model(&model.UserNotificationSetting{}).Where("user_id = ? AND key = ? AND enabled = ?", user.ID, key, false).
		Count(&optOut).Error; err != nil {
		return result(deliveryFailed, "无法读取通知偏好")
	}
	if optOut > 0 {
		return result(deliverySkipped, "用户已关闭此类提醒")
	}
	if job.Channel == channelEmail {
		address, err := mail.ParseAddress(user.Email)
		if err != nil || address.Address != user.Email || strings.ContainsAny(user.Email, "\r\n") {
			return result(deliverySkipped, "没有可用的邮箱")
		}
		if s.mail == nil || !s.mail.Enabled() {
			return result(deliveryFailed, "邮件渠道未启用")
		}
		const subject, body = "您有一条新的站内消息", "<p>请登录查看消息中心。</p>"
		if sender, ok := s.mail.(interface {
			SendWithReceipt(string, string, string) (string, error)
		}); ok {
			job.ProviderID, err = sender.SendWithReceipt(address.Address, subject, body)
		} else {
			err = s.mail.Send(address.Address, subject, body)
		}
		if err != nil {
			return result(deliveryFailed, "邮件渠道提交未成功，请核对回执")
		}
		return deliverySubmitted
	}
	if job.Channel != channelSMS || s.sms == nil || !s.sms.Enabled() {
		return result(deliveryFailed, "短信渠道未启用")
	}
	var binding model.UserBinding
	if err := db.Where("user_id = ? AND provider = ?", user.ID, model.BindingProviderPhone).Take(&binding).Error; err != nil {
		return result(missingTarget(err), "未能读取绑定手机号")
	}
	// Template seed bindings and accounts without a recorded phone verification
	// must never become SMS recipients.
	var verified int64
	if err := db.Model(&model.VerifyCode{}).Where("phone = ? AND scene = ? AND used = ? AND created_at <= ? AND expires_at >= ?",
		binding.Account, "bind_phone", true, binding.BoundAt, binding.BoundAt).Count(&verified).Error; err != nil {
		return result(deliveryFailed, "无法核对手机绑定状态")
	}
	if verified == 0 {
		return result(deliverySkipped, "绑定手机号尚未完成验证")
	}
	var err error
	if sender, ok := s.sms.(interface{ SendWithReceipt(string) (string, error) }); ok {
		job.ProviderID, err = sender.SendWithReceipt(binding.Account)
	} else {
		err = s.sms.Send(binding.Account)
	}
	if err != nil {
		return result(deliveryFailed, "短信渠道提交未成功，请核对回执")
	}
	return deliverySubmitted
}

func missingTarget(err error) string {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return deliverySkipped
	}
	return deliveryFailed
}
