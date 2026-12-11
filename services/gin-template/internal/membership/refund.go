package membership

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// 退款相关错误
var (
	ErrRefundNotFound     = errors.New("退款单不存在")
	ErrRefundAmount       = errors.New("退款金额不合法")
	ErrRefundStatus       = errors.New("退款单状态不允许该操作")
	ErrOrderNotRefundable = errors.New("订单当前状态不可退款")
)

// CreateRefundInput 发起退款入参。Amount 为空（0）时按剩余可退金额全额退。
type CreateRefundInput struct {
	OrderNo    string
	Amount     int64
	Reason     string
	Remark     string
	OperatorID string
}

// 各渠道退款处理方式：积分/后台/卡密直接本地完成，微信支付宝需要去商户后台操作后回填。
func (s *Service) refundNeedsChannel(channel string) bool {
	return channel == model.ChannelWechat || channel == model.ChannelAlipay || channel == model.ChannelApple
}

// CreateRefund 创建退款工单。现金渠道只落单不做资金操作，避免在没配证书时假装退款成功。
func (s *Service) CreateRefund(ctx context.Context, in CreateRefundInput) (*model.RefundRecord, error) {
	if in.Reason == "" {
		return nil, fmt.Errorf("%w: 请填写退款原因", ErrInvalidParam)
	}
	var out *model.RefundRecord
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order model.MembershipOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_no = ?", in.OrderNo).First(&order).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrOrderNotFound
			}
			return err
		}
		if order.Status != model.OrderStatusPaid && order.Status != model.OrderStatusPartiallyRefunded {
			return ErrOrderNotRefundable
		}

		remaining := order.Amount - order.RefundedAmount
		amount := in.Amount
		// 积分订单没有现金金额，按整单退积分的口径处理
		if order.Channel == model.ChannelPoints {
			if in.Amount != 0 {
				return fmt.Errorf("%w: 积分订单只能整单退款", ErrRefundAmount)
			}
			amount = 0
		} else {
			if amount == 0 {
				amount = remaining
			}
			if amount <= 0 || amount > remaining {
				return fmt.Errorf("%w: 可退金额 %d 分", ErrRefundAmount, remaining)
			}
		}

		record := &model.RefundRecord{
			RefundNo:   newRefundNo(),
			OrderID:    order.ID,
			OrderNo:    order.OrderNo,
			UserID:     order.UserID,
			Channel:    order.Channel,
			Amount:     amount,
			Reason:     in.Reason,
			Remark:     in.Remark,
			OperatorID: in.OperatorID,
			Status:     model.RefundStatusPending,
		}
		if order.Channel == model.ChannelPoints {
			record.PointsRefund = order.PointsCost
			record.Amount = 0
		}
		if !s.refundNeedsChannel(order.Channel) {
			// 积分 / 后台赠送 / 卡密：没有真实资金通道，直接完成
			record.Status = model.RefundStatusSuccess
			now := time.Now()
			record.FinishedAt = &now
			if err := tx.Create(record).Error; err != nil {
				return err
			}
			if err := s.applyRefund(tx, &order, record); err != nil {
				return err
			}
			out = record
			return nil
		}
		if err := tx.Create(record).Error; err != nil {
			return err
		}
		out = record
		return nil
	})
	return out, err
}

// FinishRefund 回填渠道退款结果（成功 / 失败）。
func (s *Service) FinishRefund(ctx context.Context, refundNo string, success bool, channelRefundNo, remark, operatorID string) (*model.RefundRecord, error) {
	var out model.RefundRecord
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var record model.RefundRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("refund_no = ?", refundNo).First(&record).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrRefundNotFound
			}
			return err
		}
		if record.Status != model.RefundStatusPending {
			return ErrRefundStatus
		}
		now := time.Now()
		record.ChannelRefundNo = channelRefundNo
		record.OperatorID = operatorID
		record.FinishedAt = &now
		if remark != "" {
			record.Remark = remark
		}
		if !success {
			record.Status = model.RefundStatusFailed
			if err := tx.Save(&record).Error; err != nil {
				return err
			}
			out = record
			return nil
		}

		var order model.MembershipOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", record.OrderID).First(&order).Error; err != nil {
			return err
		}
		record.Status = model.RefundStatusSuccess
		if err := tx.Save(&record).Error; err != nil {
			return err
		}
		if err := s.applyRefund(tx, &order, &record); err != nil {
			return err
		}
		out = record
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CancelRefund 撤销未执行的退款单。
func (s *Service) CancelRefund(ctx context.Context, refundNo, operatorID string) (*model.RefundRecord, error) {
	var out model.RefundRecord
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("refund_no = ?", refundNo).First(&out).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrRefundNotFound
			}
			return err
		}
		if out.Status != model.RefundStatusPending {
			return ErrRefundStatus
		}
		out.Status = model.RefundStatusCanceled
		out.OperatorID = operatorID
		return tx.Save(&out).Error
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// applyRefund 退款成功后的账务处理：累计已退金额、更新订单状态、按需回收权益与积分。
func (s *Service) applyRefund(tx *gorm.DB, order *model.MembershipOrder, record *model.RefundRecord) error {
	order.RefundedAmount += record.Amount
	fullyRefunded := order.RefundedAmount >= order.Amount

	updates := map[string]any{"refunded_amount": order.RefundedAmount}
	if fullyRefunded {
		now := time.Now()
		updates["status"] = model.OrderStatusRefunded
		updates["refund_at"] = &now
	} else {
		updates["status"] = model.OrderStatusPartiallyRefunded
	}
	if err := tx.Model(order).Updates(updates).Error; err != nil {
		return err
	}

	// 积分订单：把消耗的积分退回
	if order.Channel == model.ChannelPoints && record.PointsRefund > 0 && s.points != nil {
		if _, err := s.points.Refund(tx.Statement.Context, tx, order.UserID, record.PointsRefund,
			model.PointsRefOrder, order.OrderNo, "订单退款退回积分："+record.RefundNo); err != nil {
			return err
		}
	}

	if !fullyRefunded {
		return nil
	}

	// 全额退款才回收权益，部分退款由人工判断
	var plan model.Plan
	if err := tx.Where("plan_key = ?", order.PlanKey).First(&plan).Error; err != nil {
		return err
	}
	if err := revokeOrderEntitlements(tx, order, &plan, record.Reason); err != nil {
		return err
	}
	// 回收该单返过的积分
	if s.points != nil && order.Channel != model.ChannelPoints {
		if _, err := s.points.ClawbackForOrder(tx.Statement.Context, tx, order.UserID, order.OrderNo); err != nil {
			return err
		}
	}
	return nil
}

// revokeOrderEntitlements 按订单实际发放过的权益回收（从到期时间扣回套餐时长）。
func revokeOrderEntitlements(tx *gorm.DB, order *model.MembershipOrder, plan *model.Plan, reason string) error {
	var grantedKeys []string
	if err := tx.Model(&model.EntitlementLog{}).
		Where("source_order_id = ? AND action IN ?", order.ID,
			[]string{model.EntitlementActionGrant, model.EntitlementActionExtend}).
		Distinct().Pluck("entitlement_key", &grantedKeys).Error; err != nil {
		return err
	}
	deduct := time.Duration(plan.DurationDays) * 24 * time.Hour
	now := time.Now()
	for _, key := range grantedKeys {
		var item model.UserEntitlement
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND entitlement_key = ?", order.UserID, key).
			First(&item).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return err
		}
		if item.ExpireAt == nil {
			// 永久权益不因单笔退款整体失效，转交人工
			continue
		}
		old := *item.ExpireAt
		next := old.Add(-deduct)
		if next.Before(now) {
			next = now
		}
		item.ExpireAt = &next
		item.Version++
		if err := tx.Save(&item).Error; err != nil {
			return err
		}
		if err := tx.Create(&model.EntitlementLog{
			UserID:         item.UserID,
			EntitlementKey: item.EntitlementKey,
			Action:         model.EntitlementActionRevoke,
			OldExpireAt:    &old,
			NewExpireAt:    &next,
			SourceChannel:  order.Channel,
			SourceOrderID:  &order.ID,
			Remark:         "订单退款回收：" + reason,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

// RefundFilter 退款单筛选
type RefundFilter struct {
	Status  string
	Channel string
	OrderNo string
	UserID  string
	Keyword string
}

// ListRefunds 退款单列表
func (s *Service) ListRefunds(ctx context.Context, filter RefundFilter, offset, limit int) ([]model.RefundRecord, int64, error) {
	query := s.db.WithContext(ctx).Model(&model.RefundRecord{})
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Channel != "" {
		query = query.Where("channel = ?", filter.Channel)
	}
	if filter.OrderNo != "" {
		query = query.Where("order_no = ?", filter.OrderNo)
	}
	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.Keyword != "" {
		like := "%" + filter.Keyword + "%"
		query = query.Where("order_no ILIKE ? OR refund_no ILIKE ? OR channel_refund_no ILIKE ?", like, like, like)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.RefundRecord
	err := query.Order("id DESC").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// GetRefund 退款单详情
func (s *Service) GetRefund(ctx context.Context, refundNo string) (*model.RefundRecord, error) {
	var record model.RefundRecord
	if err := s.db.WithContext(ctx).Where("refund_no = ?", refundNo).First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRefundNotFound
		}
		return nil, err
	}
	return &record, nil
}

// RefundSummary 退款统计：待处理与已退金额
func (s *Service) RefundSummary(ctx context.Context) (map[string]any, error) {
	var pending int64
	if err := s.db.WithContext(ctx).Model(&model.RefundRecord{}).
		Where("status = ?", model.RefundStatusPending).Count(&pending).Error; err != nil {
		return nil, err
	}
	var row struct {
		Amount int64
		Count  int64
	}
	if err := s.db.WithContext(ctx).Model(&model.RefundRecord{}).
		Select("COALESCE(SUM(amount),0) AS amount, COUNT(*) AS count").
		Where("status = ?", model.RefundStatusSuccess).Scan(&row).Error; err != nil {
		return nil, err
	}
	return map[string]any{
		"pending_count":   pending,
		"refunded_amount": row.Amount,
		"refunded_count":  row.Count,
	}, nil
}

func newRefundNo() string {
	return "RF" + time.Now().Format("20060102150405") + randomDigits(6)
}
