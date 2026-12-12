package membership

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

		var pending int64
		if err := tx.Model(&model.RefundRecord{}).Where("order_id = ? AND status = ?", order.ID, model.RefundStatusPending).
			Select("COALESCE(SUM(amount),0)").Scan(&pending).Error; err != nil {
			return err
		}
		remaining := order.Amount - order.RefundedAmount - pending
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
		// 各路径都先锁订单，再锁工单。
		if err := tx.Select("order_id").Where("refund_no = ?", refundNo).First(&record).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrRefundNotFound
			}
			return err
		}
		var order model.MembershipOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, record.OrderID).Error; err != nil {
			return err
		}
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
		channelRefundNo = strings.TrimSpace(channelRefundNo)
		if success && channelRefundNo != "" {
			var count int64
			if err := tx.Model(&model.RefundRecord{}).
				Where("order_id = ? AND status = ? AND channel_refund_no = ?", order.ID, model.RefundStatusSuccess, channelRefundNo).
				Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				return fmt.Errorf("%w: 渠道退款号已确认", ErrRefundStatus)
			}
		}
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
	if order.Status != model.OrderStatusPaid && order.Status != model.OrderStatusPartiallyRefunded {
		return ErrOrderNotRefundable
	}
	if record.Amount < 0 || record.Amount > order.Amount-order.RefundedAmount {
		return ErrRefundAmount
	}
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
	if err := revokeOrderEntitlements(tx, order, record.Reason); err != nil {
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

// revokeOrderEntitlements 在权益行锁内排除已退订单，按发放顺序重算，保留升级前的起始值。
func revokeOrderEntitlements(tx *gorm.DB, order *model.MembershipOrder, reason string) error {
	var grants []model.EntitlementLog
	if err := tx.Where("source_order_id = ? AND action IN ?", order.ID, []string{model.EntitlementActionGrant, model.EntitlementActionExtend}).
		Order("entitlement_key, id").Find(&grants).Error; err != nil {
		return err
	}
	review := func() error {
		return tx.Model(order).Update("review_reason", "退款权益缺少可重算的发放记录，待人工复核").Error
	}
	if len(grants) == 0 {
		return review()
	}
	now := time.Now()
	for _, grant := range grants {
		if grant.GrantStrategy == "" {
			if err := review(); err != nil {
				return err
			}
			continue
		}
		var item model.UserEntitlement
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ? AND entitlement_key = ?", order.UserID, grant.EntitlementKey).First(&item).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := review(); err != nil {
					return err
				}
				continue
			}
			return err
		}
		if err := tx.Model(&grant).Update("reversed_at", now).Error; err != nil {
			return err
		}
		var events []model.EntitlementLog
		if err := tx.Where("user_id = ? AND entitlement_key = ?", order.UserID, grant.EntitlementKey).Order("id").Find(&events).Error; err != nil {
			return err
		}
		var expiry *time.Time
		var source *uint64
		var channel string
		var started, found bool
		for _, e := range events {
			if e.GrantStrategy == "" {
				if started && e.Action == model.EntitlementActionRevoke && e.SourceChannel == model.ChannelAdmin && e.SourceOrderID == nil {
					expiry, found, source, channel = e.NewExpireAt, true, nil, e.SourceChannel
				}
				continue
			}
			if !started {
				expiry, found = e.OldExpireAt, e.HadPrevious
				started = true
			}
			if e.ReversedAt != nil {
				continue
			}
			plan := model.Plan{DurationDays: e.GrantDays, StackStrategy: e.GrantStrategy}
			next := resolveNewExpire(expiry, found, grantRequest{Plan: &plan, ExpireOverride: e.GrantUntil}, e.CreatedAt)
			if !found || next != expiry {
				source, channel = e.SourceOrderID, e.SourceChannel
			}
			expiry, found = next, true
		}
		if !found {
			expiry = &now
		}
		old := item.ExpireAt
		item.ExpireAt, item.SourceOrderID, item.SourceChannel = expiry, source, channel
		if expiry != nil && !expiry.After(now) {
			item.IsActive = false
		}
		item.Version++
		if err := tx.Save(&item).Error; err != nil {
			return err
		}
		if err := tx.Create(&model.EntitlementLog{
			UserID:         item.UserID,
			EntitlementKey: item.EntitlementKey,
			Action:         model.EntitlementActionRevoke,
			OldExpireAt:    old,
			NewExpireAt:    expiry,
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

// RefundView 只用于管理端读取，币种随原订单，不改变退款工单的存储与执行逻辑。
type RefundView struct {
	model.RefundRecord
	Currency string `json:"currency"`
}

func (s *Service) refundRows(ctx context.Context) *gorm.DB {
	return s.db.WithContext(ctx).Table("membership_refunds AS r").
		Joins("LEFT JOIN membership_orders AS o ON o.id = r.order_id")
}

const refundColumns = "r.*, COALESCE(UPPER(TRIM(o.currency)), '') AS currency"

// ListRefunds 查询退款工单，关联不到原订单的历史记录也要保留。
func (s *Service) ListRefunds(ctx context.Context, filter RefundFilter, offset, limit int) ([]RefundView, int64, error) {
	query := s.refundRows(ctx)
	if filter.Status != "" {
		query = query.Where("r.status = ?", filter.Status)
	}
	if filter.Channel != "" {
		query = query.Where("r.channel = ?", filter.Channel)
	}
	if filter.OrderNo != "" {
		query = query.Where("r.order_no = ?", filter.OrderNo)
	}
	if filter.UserID != "" {
		query = query.Where("r.user_id = ?", filter.UserID)
	}
	if filter.Keyword != "" {
		like := "%" + filter.Keyword + "%"
		query = query.Where("r.order_no ILIKE ? OR r.refund_no ILIKE ? OR r.channel_refund_no ILIKE ?", like, like, like)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []RefundView
	err := query.Select(refundColumns).Order("r.id DESC").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// GetRefund 退款单详情
func (s *Service) GetRefund(ctx context.Context, refundNo string) (*RefundView, error) {
	var record RefundView
	if err := s.refundRows(ctx).Select(refundColumns).Where("r.refund_no = ?", refundNo).Take(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRefundNotFound
		}
		return nil, err
	}
	return &record, nil
}

// RefundSummary 的旧金额字段供旧版后台按人民币展示。外币单列，积分退款仅计笔数。
func (s *Service) RefundSummary(ctx context.Context) (map[string]any, error) {
	var rows []struct {
		CurrencyCode string
		Pending      int64
		Amount       int64
		Completed    int64
	}
	const currency = "COALESCE(UPPER(TRIM(o.currency)), '')"
	err := s.refundRows(ctx).Select(currency+` AS currency_code,
		SUM(CASE WHEN r.status = ? THEN 1 ELSE 0 END) AS pending,
		SUM(CASE WHEN r.status = ? AND r.points_refund = 0 THEN r.amount ELSE 0 END) AS amount,
		SUM(CASE WHEN r.status = ? THEN 1 ELSE 0 END) AS completed`,
		model.RefundStatusPending, model.RefundStatusSuccess, model.RefundStatusSuccess).
		Where("r.status IN ?", []string{model.RefundStatusPending, model.RefundStatusSuccess}).
		Group("currency_code").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	var pending, completed int64
	byCurrency := make(map[string]int64)
	for _, row := range rows {
		pending += row.Pending
		completed += row.Completed
		if row.Amount > 0 {
			byCurrency[row.CurrencyCode] = row.Amount
		}
	}
	return map[string]any{
		"pending_count":        pending,
		"refunded_amount":      byCurrency["CNY"],
		"refunded_count":       completed,
		"refunded_by_currency": byCurrency,
	}, nil
}

func newRefundNo() string {
	return "RF" + time.Now().Format("20060102150405") + randomDigits(6)
}
