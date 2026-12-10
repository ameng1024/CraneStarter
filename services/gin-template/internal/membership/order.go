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
	if !plan.AllowsChannel(channel) {
		return nil, ErrChannelNotAllowed
	}
	sku := strings.TrimSpace(plan.ChannelSkus[channel])
	if sku == "" {
		return nil, fmt.Errorf("%w: 套餐缺少该渠道商品 ID", ErrChannelNotAllowed)
	}
	if plan.Type == model.PlanTypeConsumable {
		return nil, fmt.Errorf("%w: 消耗型商品不走会员下单", ErrInvalidParam)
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

		var plan model.Plan
		if err := tx.Where("plan_key = ?", order.PlanKey).First(&plan).Error; err != nil {
			return err
		}

		now := time.Now()
		updates := map[string]any{
			"status":           model.OrderStatusPaid,
			"channel_trade_no": in.TradeNo,
			"paid_at":          &now,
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
			Plan:           &plan,
			Channel:        order.Channel,
			OrderID:        &orderID,
			Remark:         "订单支付成功：" + order.OrderNo,
			ExpireOverride: in.AppleExpireAt,
			Now:            now,
		}); err != nil {
			return err
		}

		newlyPaid = true
		return nil
	})
	return newlyPaid, err
}

// RefundOrder 订单退款：标记退款并按策略回收权益（从到期时间中扣除套餐时长）。
func (s *Service) RefundOrder(ctx context.Context, orderNo, channel, reason string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order model.MembershipOrder
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_no = ?", orderNo).First(&order).Error
		if err != nil {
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
		if order.Status != model.OrderStatusPaid {
			return ErrOrderNotPayable
		}

		var plan model.Plan
		if err := tx.Where("plan_key = ?", order.PlanKey).First(&plan).Error; err != nil {
			return err
		}

		now := time.Now()
		if err := tx.Model(&order).Updates(map[string]any{
			"status":    model.OrderStatusRefunded,
			"refund_at": &now,
		}).Error; err != nil {
			return err
		}

		// 退款回收：以这笔订单实际发放过的权益为准（叠加购买时也能扣对），
		// 且只在权益当前仍有效时扣减，避免误伤已过期或后来单独购买的部分。
		var grantedKeys []string
		if err := tx.Model(&model.EntitlementLog{}).
			Where("source_order_id = ? AND action IN ?", order.ID,
				[]string{model.EntitlementActionGrant, model.EntitlementActionExtend}).
			Distinct().Pluck("entitlement_key", &grantedKeys).Error; err != nil {
			return err
		}
		deduct := time.Duration(plan.DurationDays) * 24 * time.Hour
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
				// 永久权益不因单笔退款而整体失效，转交由人工处理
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
	})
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

	if err := db.Model(&model.MembershipOrder{}).Where("status = ?", model.OrderStatusPaid).
		Count(&stats.PaidOrders).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.MembershipOrder{}).Where("status = ?", model.OrderStatusPaid).
		Select("COALESCE(SUM(amount),0)").Scan(&stats.Revenue).Error; err != nil {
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
