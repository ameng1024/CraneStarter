package membership

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/points"
)

// CreateOrderInput 下单入参。金额永远由后端按套餐读取，前端不传价格。
type CreateOrderInput struct {
	PlanKey string
	Channel string
}

// CreateOrder 创建待支付订单并返回对应渠道的支付参数。
func (s *Service) CreateOrder(ctx context.Context, userID string, in CreateOrderInput) (*OrderView, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, fmt.Errorf("%w: 用户未登录", ErrInvalidParam)
	}
	channel := strings.TrimSpace(in.Channel)
	switch channel {
	case model.ChannelWechat, model.ChannelAlipay, model.ChannelApple:
	case model.ChannelPoints:
		// 积分支付在下面单独处理，不走渠道支付参数
	default:
		return nil, ErrChannelNotAllowed
	}

	var plan model.Plan
	if err := s.db.WithContext(ctx).
		Where("plan_key = ? AND is_active = true", in.PlanKey).First(&plan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlanNotFound
		}
		return nil, err
	}
	if plan.Type == model.PlanTypeConsumable {
		return nil, ErrChannelNotAllowed
	}
	if channel == model.ChannelPoints {
		return s.CreatePointsOrder(ctx, userID, &plan)
	}
	if !plan.AllowsChannel(channel) {
		return nil, ErrChannelNotAllowed
	}
	sku := strings.TrimSpace(plan.ChannelSkus[channel])
	if sku == "" {
		return nil, fmt.Errorf("%w: 套餐缺少该渠道商品 ID", ErrChannelNotAllowed)
	}

	// 基础防刷：同一用户短时间内不允许堆积过多待支付订单
	var pending int64
	if err := s.db.WithContext(ctx).Model(&model.MembershipOrder{}).
		Where("user_id = ? AND status = ? AND expire_at > ?", userID, model.OrderStatusPending, time.Now()).
		Count(&pending).Error; err != nil {
		return nil, err
	}
	if pending >= maxPendingPerUser {
		return nil, ErrTooManyPendingOrders
	}

	now := time.Now()
	order := &model.MembershipOrder{
		OrderNo:         newOrderNo(),
		UserID:          userID,
		PlanKey:         plan.PlanKey,
		PlanSnapshot:    &plan,
		Title:           plan.Name,
		Channel:         channel,
		Amount:          plan.SalePrice,
		Currency:        "CNY",
		Status:          model.OrderStatusPending,
		AppAccountToken: uuid.NewString(),
		ExpireAt:        now.Add(pendingOrderTTL),
	}
	if err := s.db.WithContext(ctx).Create(order).Error; err != nil {
		return nil, err
	}

	view := &OrderView{
		OrderNo:   order.OrderNo,
		PlanKey:   order.PlanKey,
		Title:     order.Title,
		Channel:   order.Channel,
		Amount:    order.Amount,
		Currency:  order.Currency,
		Status:    order.Status,
		ExpireAt:  order.ExpireAt,
		CreatedAt: order.CreatedAt,
	}

	pay, err := s.buildPayParams(ctx, &plan, order, sku)
	if err != nil {
		// 支付参数生成失败：订单标记取消，避免留下无主 pending 单
		_ = s.db.WithContext(ctx).Model(order).Updates(map[string]any{
			"status": model.OrderStatusCanceled,
		}).Error
		return nil, err
	}
	view.Pay = pay
	return view, nil
}

func (s *Service) buildPayParams(ctx context.Context, plan *model.Plan, order *model.MembershipOrder, sku string) (*PayParams, error) {
	switch order.Channel {
	case model.ChannelWechat:
		if s.wechat == nil {
			return nil, ErrPaymentNotConfigured
		}
		codeURL, err := s.wechat.createNative(ctx, order.OrderNo, order.Amount, order.Title)
		if err != nil {
			return nil, err
		}
		return &PayParams{Type: "wechat_native", CodeURL: codeURL}, nil
	case model.ChannelAlipay:
		if s.alipay == nil {
			return nil, ErrPaymentNotConfigured
		}
		payURL, err := s.alipay.createPagePay(ctx, order.OrderNo, order.Amount, order.Title)
		if err != nil {
			return nil, err
		}
		return &PayParams{Type: "alipay_page", PayURL: payURL}, nil
	case model.ChannelApple:
		if s.apple == nil {
			return nil, ErrAppleNotConfigured
		}
		return &PayParams{
			Type:            "apple_iap",
			ProductID:       sku,
			AppAccountToken: order.AppAccountToken,
		}, nil
	default:
		return nil, ErrChannelNotAllowed
	}
}

// paidInput 渠道支付成功回调的归一化入参。
type paidInput struct {
	OrderNo       string
	Channel       string
	TradeNo       string
	Amount        int64 // 0 表示该渠道不携带金额（苹果交易金额单独处理）
	Raw           model.JSONMap
	AppleExpireAt *time.Time
	AppleAmount   int64
	AppleCurrency string
}

// MarkPaidAndGrant 在同一事务内完成：锁订单 → 校验 → 标记已支付 → 发放权益。
// 重复回调会命中「已支付」直接返回 false，天然幂等。
func (s *Service) MarkPaidAndGrant(ctx context.Context, in paidInput) (bool, error) {
	newlyPaid := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order model.MembershipOrder
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_no = ?", in.OrderNo).First(&order).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrOrderNotFound
			}
			return err
		}
		if order.Channel != in.Channel {
			return fmt.Errorf("%w: 回调渠道与订单渠道不一致", ErrInvalidParam)
		}
		switch order.Status {
		case model.OrderStatusPaid:
			if in.TradeNo != order.ChannelTradeNo {
				return ErrOrderNotPayable
			}
			return nil // 重复回调
		case model.OrderStatusPending, model.OrderStatusExpired:
			// 超时后仍收到支付成功：钱已经收到，照常发放
		default:
			return ErrOrderNotPayable
		}
		// 苹果交易金额以交易信息为准（渠道不保证回传），微信 / 支付宝必须带金额并逐分比对
		if order.Channel == model.ChannelApple {
			if in.Amount > 0 && in.Amount != order.Amount {
				return fmt.Errorf("%w: 订单金额 %d，交易金额 %d", ErrAmountMismatch, order.Amount, in.Amount)
			}
		} else {
			if in.Amount <= 0 {
				return fmt.Errorf("%w: 回调缺少支付金额", ErrAmountMismatch)
			}
			if in.Amount != order.Amount {
				return fmt.Errorf("%w: 订单金额 %d，回调金额 %d", ErrAmountMismatch, order.Amount, in.Amount)
			}
		}

		plan := order.PlanSnapshot
		if plan == nil {
			// 升级时未结清的预单只在套餐仍是原版本时补快照。
			var legacy model.Plan
			if err := tx.Where("plan_key = ?", order.PlanKey).First(&legacy).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrPlanReview
				}
				return err
			}
			if legacy.UpdatedAt.After(order.CreatedAt) {
				return ErrPlanReview
			}
			plan = &legacy
			if err := tx.Model(&order).Select("PlanSnapshot").Updates(&model.MembershipOrder{PlanSnapshot: plan}).Error; err != nil {
				return err
			}
		}

		now := time.Now()
		updates := map[string]any{
			"status":           model.OrderStatusPaid,
			"channel_trade_no": in.TradeNo,
			"paid_at":          &now,
		}
		// 首购也使用 Apple 实际结算币种，避免把外币预单记为人民币。
		if order.Channel == model.ChannelApple && in.AppleAmount > 0 && in.AppleCurrency != "" {
			updates["amount"] = in.AppleAmount
			updates["currency"] = strings.ToUpper(in.AppleCurrency)
		}
		if in.Raw != nil {
			updates["raw_callback"] = in.Raw
		}
		if err := tx.Model(&order).Updates(updates).Error; err != nil {
			return err
		}

		orderID := order.ID
		if err := s.grantInTx(tx, grantRequest{
			UserID:         order.UserID,
			Plan:           plan,
			Channel:        order.Channel,
			OrderID:        &orderID,
			Remark:         "订单支付成功：" + order.OrderNo,
			ExpireOverride: in.AppleExpireAt,
			Now:            now,
		}); err != nil {
			return err
		}

		// 现金渠道支付成功返积分（积分支付的单子不返积分，避免空转）
		if s.points != nil && order.Channel != model.ChannelPoints && order.Currency == "CNY" && order.Amount > 0 {
			if _, err := s.points.EarnForOrder(ctx, tx, order.UserID, order.OrderNo, order.Amount); err != nil {
				return err
			}
		}

		newlyPaid = true
		return nil
	})
	if errors.Is(err, ErrPlanReview) {
		if e := s.db.WithContext(ctx).Model(&model.MembershipOrder{}).Where("order_no = ?", in.OrderNo).Update("review_reason", err.Error()).Error; e != nil {
			return false, e
		}
	}
	return newlyPaid && err == nil, err
}

// RefundOrder 渠道侧确认的整单退款（Apple 撤销、回调通知等）。会落退款流水并回收权益。
func (s *Service) RefundOrder(ctx context.Context, orderNo, channel, reason string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order model.MembershipOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_no = ?", orderNo).First(&order).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrOrderNotFound
			}
			return err
		}
		if channel != "" && order.Channel != channel {
			return fmt.Errorf("%w: 渠道不一致", ErrInvalidParam)
		}
		if order.Status == model.OrderStatusRefunded {
			return nil
		}
		if order.Status != model.OrderStatusPaid && order.Status != model.OrderStatusPartiallyRefunded {
			return ErrOrderNotPayable
		}
		// 整单渠道回执已确认，关闭未结清的人工工单，避免重复计入。
		if err := tx.Model(&model.RefundRecord{}).Where("order_id = ? AND status = ?", order.ID, model.RefundStatusPending).
			Updates(map[string]any{"status": model.RefundStatusCanceled, "finished_at": time.Now(), "remark": "已由渠道整单退款回执结清"}).Error; err != nil {
			return err
		}
		remaining := order.Amount - order.RefundedAmount
		if order.Channel == model.ChannelPoints {
			remaining = 0
		}
		now := time.Now()
		record := &model.RefundRecord{
			RefundNo: newRefundNo(),
			OrderID:  order.ID,
			OrderNo:  order.OrderNo,
			UserID:   order.UserID,
			Channel:  order.Channel,
			Amount:   remaining,
			PointsRefund: func() int64 {
				if order.Channel == model.ChannelPoints {
					return order.PointsCost
				}
				return 0
			}(),
			Reason:     reason,
			Status:     model.RefundStatusSuccess,
			FinishedAt: &now,
			Remark:     "渠道侧退款自动落账",
		}
		if err := tx.Create(record).Error; err != nil {
			return err
		}
		return s.applyRefund(tx, &order, record)
	})
}

// CreatePointsOrder 积分支付下单：扣积分、立即完成、发放权益。
func (s *Service) CreatePointsOrder(ctx context.Context, userID string, plan *model.Plan) (*OrderView, error) {
	if s.points == nil {
		return nil, ErrPaymentNotConfigured
	}
	if plan.PointsPrice <= 0 {
		return nil, fmt.Errorf("%w: 该套餐未开通积分购买", ErrChannelNotAllowed)
	}
	rule, err := s.points.Rule(ctx)
	if err != nil {
		return nil, err
	}
	if !rule.Enabled {
		return nil, fmt.Errorf("%w: 积分支付未启用", ErrChannelNotAllowed)
	}

	now := time.Now()
	order := &model.MembershipOrder{
		OrderNo:      newOrderNo(),
		UserID:       userID,
		PlanKey:      plan.PlanKey,
		PlanSnapshot: plan,
		Title:        plan.Name,
		Channel:      model.ChannelPoints,
		Amount:       0,
		PointsCost:   plan.PointsPrice,
		Currency:     "CNY",
		Status:       model.OrderStatusPending,
		ExpireAt:     now.Add(pendingOrderTTL),
	}

	view := &OrderView{
		OrderNo:   order.OrderNo,
		PlanKey:   order.PlanKey,
		Title:     order.Title,
		Channel:   order.Channel,
		Amount:    0,
		Points:    plan.PointsPrice,
		Currency:  order.Currency,
		Status:    order.Status,
		ExpireAt:  order.ExpireAt,
		CreatedAt: now,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		if _, err := s.points.Spend(ctx, tx, userID, plan.PointsPrice, model.PointsRefOrder, order.OrderNo,
			"积分购买："+plan.Name); err != nil {
			return err
		}
		orderID := order.ID
		if err := s.grantInTx(tx, grantRequest{
			UserID:  userID,
			Plan:    plan,
			Channel: model.ChannelPoints,
			OrderID: &orderID,
			Remark:  "积分兑换：" + order.OrderNo,
			Now:     now,
		}); err != nil {
			return err
		}
		return tx.Model(order).Updates(map[string]any{
			"status":           model.OrderStatusPaid,
			"paid_at":          &now,
			"channel_trade_no": "points:" + order.OrderNo,
		}).Error
	})
	if err != nil {
		if errors.Is(err, points.ErrInsufficient) {
			return nil, points.ErrInsufficient
		}
		return nil, err
	}
	order.Status = model.OrderStatusPaid
	order.PaidAt = &now
	view.Status = model.OrderStatusPaid
	return view, nil
}

// ---------------------------------------------------------------- 订单查询

// OrderFilter 订单筛选条件
type OrderFilter struct {
	UserID  string
	Status  string
	Channel string
	OrderNo string
}

// ListOrders 订单列表（用户端自动带 user_id，管理端可跨用户查询）
func (s *Service) ListOrders(ctx context.Context, filter OrderFilter, offset, limit int) ([]model.MembershipOrder, int64, error) {
	query := s.db.WithContext(ctx).Model(&model.MembershipOrder{})
	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Channel != "" {
		query = query.Where("channel = ?", filter.Channel)
	}
	if filter.OrderNo != "" {
		query = query.Where("order_no = ?", filter.OrderNo)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var orders []model.MembershipOrder
	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&orders).Error
	return orders, total, err
}

// GetOrder 单个订单，带用户归属校验
func (s *Service) GetOrder(ctx context.Context, userID, orderNo string) (*model.MembershipOrder, error) {
	var order model.MembershipOrder
	err := s.db.WithContext(ctx).Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if userID != "" && order.UserID != userID {
		return nil, ErrOrderNotFound
	}
	return &order, nil
}

// Stats 管理端概览
type Stats struct {
	PaidOrders    int64 `json:"paid_orders"`
	Revenue       int64 `json:"revenue"` // 分
	Refunded      int64 `json:"refunded"`
	ActiveMembers int64 `json:"active_members"`
	PlanCount     int64 `json:"plan_count"`
	UnusedCards   int64 `json:"unused_cards"`
}

// Overview 运营概览
func (s *Service) Overview(ctx context.Context) (*Stats, error) {
	stats := &Stats{}
	db := s.db.WithContext(ctx)

	if err := db.Model(&model.MembershipOrder{}).Where(model.NetCashCondition).
		Count(&stats.PaidOrders).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.MembershipOrder{}).Where(model.NetCashCondition).
		Select("COALESCE(SUM(amount - refunded_amount),0)").Scan(&stats.Revenue).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.MembershipOrder{}).Where("status = ?", model.OrderStatusRefunded).
		Count(&stats.Refunded).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.UserEntitlement{}).
		Where("is_active = true AND (expire_at IS NULL OR expire_at > ?)", time.Now()).
		Distinct("user_id").Count(&stats.ActiveMembers).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.Plan{}).Where("is_active = true").Count(&stats.PlanCount).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.VoucherCard{}).Where("status = ?", model.VoucherStatusUnused).
		Count(&stats.UnusedCards).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

func newOrderNo() string {
	return fmt.Sprintf("M%s%06d", time.Now().Format("20060102150405"), rand.Intn(1000000))
}

func randomDigits(n int) string {
	max := 1
	for i := 0; i < n; i++ {
		max *= 10
	}
	return fmt.Sprintf("%0*d", n, rand.Intn(max))
}
