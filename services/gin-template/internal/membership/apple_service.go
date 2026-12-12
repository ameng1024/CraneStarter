package membership

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

// appleService 苹果内购业务：交易同步、服务端通知、对账兜底。
type appleService struct {
	client         *appleClient
	lookup         func(context.Context, string) (*appleTransaction, error)
	db             *gorm.DB
	logger         *slog.Logger
	revokeOnRefund bool
	svc            *Service
}

func newAppleService(db *gorm.DB, cfg config.AppleConfig, logger *slog.Logger, svc *Service) (*appleService, error) {
	client, err := newAppleClient(cfg)
	if err != nil {
		return nil, err
	}
	return &appleService{
		client:         client,
		lookup:         client.lookupTransaction,
		db:             db,
		logger:         logger,
		revokeOnRefund: cfg.RevokeOnRefund,
		svc:            svc,
	}, nil
}

// findPlanByProductID 通过苹果商品 ID 匹配套餐
func (s *appleService) findPlanByProductID(ctx context.Context, db *gorm.DB, productID string) (*model.Plan, error) {
	var plans []model.Plan
	if err := db.WithContext(ctx).Where("is_active = true").Find(&plans).Error; err != nil {
		return nil, err
	}
	for i := range plans {
		if plans[i].ChannelSkus[model.ChannelApple] == productID {
			return &plans[i], nil
		}
	}
	return nil, fmt.Errorf("%w: 未找到对应的苹果商品配置 %s", ErrPlanNotFound, productID)
}

// resolveOrder 根据交易找到本地订单。
// 优先按交易号精确匹配，其次按 appAccountToken / 原始交易号定位归属用户，用于续费交易补建订单。
func (s *appleService) resolveOrder(ctx context.Context, db *gorm.DB, tx *appleTransaction) (*model.MembershipOrder, error) {
	var order model.MembershipOrder
	err := db.WithContext(ctx).
		Where("channel = ? AND channel_trade_no = ?", model.ChannelApple, tx.TransactionID).
		First(&order).Error
	if err == nil {
		return &order, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if tx.AppAccountToken != "" {
		var byToken model.MembershipOrder
		if err := db.WithContext(ctx).
			Where("channel = ? AND app_account_token = ?", model.ChannelApple, tx.AppAccountToken).
			Order("created_at ASC").First(&byToken).Error; err == nil {
			return &byToken, nil
		}
	}
	if tx.OriginalTransactionID != "" {
		var byOriginal model.MembershipOrder
		if err := db.WithContext(ctx).
			Where("channel = ? AND channel_trade_no IN ?", model.ChannelApple,
				[]string{tx.OriginalTransactionID, tx.TransactionID}).
			Order("created_at ASC").First(&byOriginal).Error; err == nil {
			return &byOriginal, nil
		}
	}
	return nil, ErrOrderNotFound
}

// ensureRenewalOrder 续费交易没有本地订单时补建一条，保证每笔交易都可对账。
func (s *appleService) ensureRenewalOrder(ctx context.Context, db *gorm.DB, parent *model.MembershipOrder, tx *appleTransaction, plan *model.Plan) (*model.MembershipOrder, error) {
	if parent != nil && parent.ChannelTradeNo == "" && (parent.Status == model.OrderStatusPending || parent.Status == model.OrderStatusExpired) &&
		parent.PlanKey == plan.PlanKey && tx.AppAccountToken != "" && tx.AppAccountToken == parent.AppAccountToken &&
		(tx.OriginalTransactionID == "" || tx.TransactionID == tx.OriginalTransactionID) {
		// 首购复用预单，写交易号与发权益都由 MarkPaidAndGrant 的订单锁保护。
		return parent, nil
	}
	if parent != nil && parent.ChannelTradeNo == tx.TransactionID {
		return parent, nil
	}

	var existing model.MembershipOrder
	err := db.WithContext(ctx).
		Where("channel = ? AND channel_trade_no = ?", model.ChannelApple, tx.TransactionID).
		First(&existing).Error
	if err == nil {
		return &existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	userID := ""
	token := tx.AppAccountToken
	if parent != nil {
		userID = parent.UserID
		if token == "" {
			token = parent.AppAccountToken
		}
	}
	if userID == "" {
		return nil, ErrOrderNotFound
	}

	amount := tx.Price / 10 // 苹果 price 为千分之一货币单位，转为分
	currency := tx.Currency
	if currency == "" {
		currency = "CNY"
	}
	order := &model.MembershipOrder{
		OrderNo:         newOrderNo(),
		UserID:          userID,
		PlanKey:         plan.PlanKey,
		PlanSnapshot:    plan,
		Title:           plan.Name + "（续订）",
		Channel:         model.ChannelApple,
		ChannelTradeNo:  tx.TransactionID,
		Amount:          amount,
		Currency:        currency,
		Status:          model.OrderStatusPending,
		AppAccountToken: token,
		ExpireAt:        time.Now().Add(pendingOrderTTL),
	}
	if err := db.WithContext(ctx).Create(order).Error; err != nil {
		if isUniqueViolation(err) {
			var fallback model.MembershipOrder
			if e := db.WithContext(ctx).
				Where("channel = ? AND channel_trade_no = ?", model.ChannelApple, tx.TransactionID).
				First(&fallback).Error; e == nil {
				return &fallback, nil
			}
		}
		return nil, err
	}
	return order, nil
}

// syncTransaction 同步单笔苹果交易：退款 → 收回；正常 → 发放 / 续期。
func (s *appleService) syncTransaction(ctx context.Context, tx *appleTransaction) error {
	if tx.BundleID != "" && s.client != nil && tx.BundleID != s.client.bundleID {
		return fmt.Errorf("%w: 交易 bundleId 与配置不一致", ErrInvalidParam)
	}

	if tx.TransactionID == "" {
		return ErrOrderNotFound
	}
	parent, err := s.resolveOrder(ctx, s.db, tx)
	if err != nil {
		return err
	}
	if tx.RevocationDate > 0 {
		return s.refundByTransaction(ctx, tx)
	}
	plan := parent.PlanSnapshot
	if plan == nil || plan.ChannelSkus[model.ChannelApple] != tx.ProductID || (parent.ChannelTradeNo != "" && parent.ChannelTradeNo != tx.TransactionID) {
		plan, err = s.findPlanByProductID(ctx, s.db, tx.ProductID)
		if err != nil {
			return err
		}
	}

	order, err := s.ensureRenewalOrder(ctx, s.db, parent, tx, plan)
	if err != nil {
		return err
	}

	var expireOverride *time.Time
	if tx.ExpiresDate > 0 {
		t := time.UnixMilli(tx.ExpiresDate)
		expireOverride = &t
	}

	_, err = s.svc.MarkPaidAndGrant(ctx, paidInput{
		OrderNo:       order.OrderNo,
		Channel:       model.ChannelApple,
		TradeNo:       tx.TransactionID,
		AppleAmount:   tx.Price / 10,
		AppleCurrency: tx.Currency,
		AppleExpireAt: expireOverride,
		Raw: model.JSONMap{
			"transaction_id":          tx.TransactionID,
			"original_transaction_id": tx.OriginalTransactionID,
			"product_id":              tx.ProductID,
			"expires_date":            tx.ExpiresDate,
			"environment":             tx.Environment,
		},
	})
	return err
}

// refundByTransaction 退款 / 撤销：按通知类型直接退款，不依赖交易里是否带 revocationDate。
func (s *appleService) refundByTransaction(ctx context.Context, tx *appleTransaction) error {
	if tx.TransactionID == "" {
		return ErrOrderNotFound
	}
	var parent model.MembershipOrder
	if err := s.db.WithContext(ctx).Where("channel = ? AND channel_trade_no = ?", model.ChannelApple, tx.TransactionID).First(&parent).Error; err != nil {
		return err
	}
	if !s.revokeOnRefund {
		s.logger.Info("苹果退款但策略为不回收权益", "order_no", parent.OrderNo)
		return nil
	}
	return s.svc.RefundOrder(ctx, parent.OrderNo, model.ChannelApple, "apple_refund_notification")
}

// Apple 通知不能覆盖其他来源的有效期。只有本单贡献、且汇总也已到期时才提前执行到期扫描。
func (s *appleService) expireByTransaction(ctx context.Context, event *appleTransaction) error {
	now := time.Now()
	if event.TransactionID == "" || event.ExpiresDate <= 0 || time.UnixMilli(event.ExpiresDate).After(now) {
		return nil
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order model.MembershipOrder
		err := tx.Where("channel = ? AND channel_trade_no = ?", model.ChannelApple, event.TransactionID).First(&order).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		var expired []model.UserEntitlement
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND source_order_id = ? AND source_channel = ?", order.UserID, order.ID, model.ChannelApple).
			Where("is_active AND expire_at <= ?", now).
			Order("entitlement_key").Find(&expired).Error; err != nil {
			return err
		}
		for _, item := range expired {
			if err := expireOne(tx, &item, now); err != nil {
				return err
			}
		}
		return nil
	})
}

// VerifyClientTransaction 客户端购买成功后上报 transactionId，服务端向苹果核验并发放权益。
func (s *Service) VerifyClientTransaction(ctx context.Context, userID, transactionID string) (*CustomerInfoResponse, error) {
	if s.apple == nil {
		return nil, ErrAppleNotConfigured
	}
	transactionID = strings.TrimSpace(transactionID)
	if transactionID == "" {
		return nil, fmt.Errorf("%w: transaction_id 不能为空", ErrInvalidParam)
	}

	tx, err := s.apple.lookup(ctx, transactionID)
	if err != nil {
		return nil, err
	}
	if tx.RevocationDate > 0 {
		return nil, fmt.Errorf("%w: 该交易已退款或撤销", ErrInvalidParam)
	}

	// 归属校验：已有本地订单必须属于当前账号
	existing, resolveErr := s.apple.resolveOrder(ctx, s.db, tx)
	if resolveErr == nil && existing.UserID != userID {
		return nil, fmt.Errorf("%w: 该交易已绑定其他账号", ErrInvalidParam)
	}
	if resolveErr != nil && !errors.Is(resolveErr, ErrOrderNotFound) {
		return nil, resolveErr
	}
	// 没有本地订单、交易又没带 appAccountToken：无法证明归属，拒绝。
	// 否则任何人拿到别人的交易号都能把权益记到自己账下。
	if resolveErr != nil && tx.AppAccountToken == "" {
		return nil, fmt.Errorf("%w: 该交易无法归属到当前账号，请在 App 内重新购买", ErrInvalidParam)
	}

	// 没有本地订单时补建，并绑定当前用户
	if resolveErr != nil {
		if !errors.Is(resolveErr, ErrOrderNotFound) {
			return nil, resolveErr
		}
		plan, planErr := s.apple.findPlanByProductID(ctx, s.db, tx.ProductID)
		if planErr != nil {
			return nil, planErr
		}
		token := tx.AppAccountToken
		if token == "" {
			token = newUUID()
		}
		order := &model.MembershipOrder{
			OrderNo:         newOrderNo(),
			UserID:          userID,
			PlanKey:         plan.PlanKey,
			PlanSnapshot:    plan,
			Title:           plan.Name,
			Channel:         model.ChannelApple,
			ChannelTradeNo:  tx.TransactionID,
			Amount:          tx.Price / 10,
			Currency:        defaultString(tx.Currency, "CNY"),
			Status:          model.OrderStatusPending,
			AppAccountToken: token,
			ExpireAt:        time.Now().Add(pendingOrderTTL),
		}
		if err := s.db.WithContext(ctx).Create(order).Error; err != nil && !isUniqueViolation(err) {
			return nil, err
		}
	}

	if err := s.apple.syncTransaction(ctx, tx); err != nil {
		return nil, err
	}
	return s.CustomerInfo(ctx, userID)
}

// HandleAppleNotification 接收苹果服务端通知：先验签落库，再交给后台队列处理。
func (s *Service) HandleAppleNotification(ctx context.Context, body []byte) error {
	if s.apple == nil {
		return ErrAppleNotConfigured
	}
	var req struct {
		SignedPayload string `json:"signedPayload"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return fmt.Errorf("%w: 通知报文不合法", ErrInvalidParam)
	}
	if req.SignedPayload == "" {
		return fmt.Errorf("%w: 缺少 signedPayload", ErrInvalidParam)
	}

	payload, err := s.apple.client.verifyJWS(req.SignedPayload)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidSignature, err)
	}
	var notification appleNotificationPayload
	if err := json.Unmarshal(payload, &notification); err != nil {
		return fmt.Errorf("%w: 通知内容解析失败", ErrInvalidParam)
	}
	if notification.NotificationUUID == "" {
		return fmt.Errorf("%w: 通知缺少唯一标识", ErrInvalidParam)
	}
	if notification.Data.BundleID != "" && notification.Data.BundleID != s.apple.client.bundleID {
		return fmt.Errorf("%w: 通知 bundleId 与配置不一致", ErrInvalidSignature)
	}

	row := &model.AppleNotification{
		NotificationID: notification.NotificationUUID,
		Type:           notification.NotificationType,
		Subtype:        notification.Subtype,
		Environment:    notification.Data.Environment,
		Status:         model.AppleNotificationPending,
		SignedPayload:  req.SignedPayload,
	}
	if err := s.db.WithContext(ctx).Create(row).Error; err != nil {
		if isUniqueViolation(err) {
			return nil // 重复通知，直接确认
		}
		return err
	}

	s.enqueueAppleNotification(row.ID)
	return nil
}

// handleAppleNotificationRow 处理一条已落库的通知。
func (s *Service) handleAppleNotificationRow(ctx context.Context, notificationID uint64) error {
	var row model.AppleNotification
	if err := s.db.WithContext(ctx).First(&row, notificationID).Error; err != nil {
		return err
	}
	if row.Status == model.AppleNotificationDone {
		return nil
	}

	payload, err := s.apple.client.verifyJWS(row.SignedPayload)
	if err != nil {
		return err
	}
	var notification appleNotificationPayload
	if err := json.Unmarshal(payload, &notification); err != nil {
		return err
	}

	var tx *appleTransaction
	if notification.Data.SignedTransactionInfo != "" {
		raw, err := s.apple.client.verifyJWS(notification.Data.SignedTransactionInfo)
		if err != nil {
			return err
		}
		var parsed appleTransaction
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return err
		}
		tx = &parsed
	}

	s.logger.Info("处理苹果通知",
		"type", notification.NotificationType,
		"subtype", notification.Subtype,
		"notification_id", notification.NotificationUUID,
	)

	switch notification.NotificationType {
	case "SUBSCRIBED", "DID_RENEW", "OFFER_REDEEMED", "ONE_TIME_PURCHASE":
		if tx == nil {
			return errors.New("通知缺少交易信息")
		}
		return s.apple.syncTransaction(ctx, tx)
	case "REFUND", "REVOKE":
		if tx == nil {
			return errors.New("通知缺少交易信息")
		}
		return s.apple.refundByTransaction(ctx, tx)
	case "EXPIRED", "GRACE_PERIOD_EXPIRED":
		if tx == nil {
			return errors.New("通知缺少交易信息")
		}
		return s.apple.expireByTransaction(ctx, tx)
	case "DID_FAIL_TO_RENEW":
		if tx == nil {
			return errors.New("通知缺少交易信息")
		}
		// GRACE_PERIOD：苹果宽限期内用户仍可使用，等 EXPIRED 再处理
		if notification.Subtype == "GRACE_PERIOD" {
			return nil
		}
		return s.apple.expireByTransaction(ctx, tx)
	default:
		// DID_CHANGE_RENEWAL_STATUS / DID_CHANGE_RENEWAL_PREF / CONSUMPTION_REQUEST 等只记录
		return nil
	}
}

// ReconcileApple 分页扫描全量窗口，逐单记错，避免部分失败被报告为成功。
func (s *Service) ReconcileApple(ctx context.Context) error {
	if s.apple == nil {
		return ErrAppleNotConfigured
	}
	if !s.reconcileMu.TryLock() {
		return fmt.Errorf("%w: 苹果对账进行中", ErrInvalidParam)
	}
	defer s.reconcileMu.Unlock()
	until := time.Now()
	since := until.AddDate(0, 0, -120)
	var cursor uint64
	scanned, failed := 0, 0
	for {
		var orders []model.MembershipOrder
		if err := s.db.WithContext(ctx).
			Where("channel = ? AND status IN ?", model.ChannelApple, []string{model.OrderStatusPaid, model.OrderStatusPartiallyRefunded}).
			Where("created_at >= ? AND created_at <= ? AND id > ?", since, until, cursor).
			Order("id ASC").Limit(200).Find(&orders).Error; err != nil {
			return err
		}
		for _, order := range orders {
			if err := ctx.Err(); err != nil {
				return err
			}
			cursor = order.ID
			scanned++
			event, err := s.apple.lookup(ctx, order.ChannelTradeNo)
			if err == nil {
				switch {
				case event == nil || event.TransactionID != order.ChannelTradeNo:
					err = ErrOrderNotFound
				case event.RevocationDate > 0:
					if s.apple.revokeOnRefund {
						err = s.RefundOrder(ctx, order.OrderNo, model.ChannelApple, "reconcile_revoked")
					}
				case event.ExpiresDate > 0:
					err = s.apple.expireByTransaction(ctx, event)
				}
			}
			if err != nil {
				failed++
				s.logger.Warn("苹果对账单笔失败", "order_no", order.OrderNo, "error", err)
			}
		}
		if len(orders) < 200 {
			break
		}
	}
	s.logger.Info("苹果对账完成", "since", since, "until", until, "scanned", scanned, "success", scanned-failed, "failed", failed)
	if failed > 0 {
		return fmt.Errorf("苹果对账共 %d 笔，%d 笔待补查", scanned, failed)
	}
	return ctx.Err()
}
