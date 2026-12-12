package membership

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// grantRequest 权益发放请求。所有发放都必须经过 grantInTx，保证事务、行锁、流水一致。
type grantRequest struct {
	UserID         string
	Plan           *model.Plan
	Channel        string
	OrderID        *uint64
	OperatorID     string
	Remark         string
	ExpireOverride *time.Time // 苹果交易以苹果返回的到期时间为准
	Now            time.Time
}

// grantInTx 在事务内发放 / 叠加权益。调用方负责开启并提交事务。
func (s *Service) grantInTx(tx *gorm.DB, req grantRequest) error {
	now := req.Now
	if now.IsZero() {
		now = time.Now()
	}

	keys := append([]string(nil), req.Plan.EntitlementKeys...)
	sort.Strings(keys)
	for _, key := range keys {
		var current model.UserEntitlement
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND entitlement_key = ?", req.UserID, key).
			First(&current).Error

		var (
			oldExpire *time.Time
			newExpire *time.Time
			action    = model.EntitlementActionGrant
			found     = true
		)

		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			found = false
			newExpire = resolveNewExpire(nil, false, req, now)
			current = model.UserEntitlement{
				UserID:         req.UserID,
				EntitlementKey: key,
				StartAt:        now,
				ExpireAt:       newExpire,
				SourceChannel:  req.Channel,
				SourceOrderID:  req.OrderID,
				IsActive:       true,
				Version:        1,
			}
			if err := tx.Create(&current).Error; err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			oldExpire = current.ExpireAt
			newExpire = resolveNewExpire(current.ExpireAt, true, req, now)
			if newExpire != oldExpire {
				current.IsActive = newExpire == nil || newExpire.After(now)
				current.ExpireAt = newExpire
				current.SourceChannel = req.Channel
				current.SourceOrderID = req.OrderID
			}
			current.Version++
			if oldExpire != nil && newExpire != nil && newExpire.After(*oldExpire) {
				action = model.EntitlementActionExtend
			}
			if err := tx.Save(&current).Error; err != nil {
				return err
			}
		}

		entry := &model.EntitlementLog{
			GrantStrategy:  defaultString(req.Plan.StackStrategy, model.StackAppend),
			GrantDays:      req.Plan.DurationDays,
			GrantUntil:     req.ExpireOverride,
			HadPrevious:    found,
			CreatedAt:      now,
			UserID:         req.UserID,
			EntitlementKey: key,
			Action:         action,
			OldExpireAt:    oldExpire,
			NewExpireAt:    newExpire,
			SourceChannel:  req.Channel,
			SourceOrderID:  req.OrderID,
			OperatorID:     req.OperatorID,
			Remark:         req.Remark,
		}
		if !found {
			entry.Remark = strings.TrimSpace(req.Remark + "（首次发放）")
		}
		if err := tx.Create(entry).Error; err != nil {
			return err
		}
	}
	return nil
}

// resolveNewExpire 计算新的到期时间。
// 只延长 Apple 周期，普通套餐按叠加策略处理。
func resolveNewExpire(old *time.Time, found bool, req grantRequest, now time.Time) *time.Time {
	if found && old == nil {
		return nil
	}
	if req.ExpireOverride != nil {
		// Apple 的周期到期时间是该来源的上限，其他来源和更晚的周期继续有效。
		if old != nil && !req.ExpireOverride.After(*old) {
			return old
		}
		expire := *req.ExpireOverride
		return &expire
	}
	if req.Plan.IsLifetime() {
		return nil
	}
	duration := time.Duration(req.Plan.DurationDays) * 24 * time.Hour
	switch req.Plan.StackStrategy {
	case model.StackReplace:
		expire := now.Add(duration)
		return &expire
	default: // append
		base := now
		if found && old != nil && old.After(now) {
			base = *old
		}
		expire := base.Add(duration)
		return &expire
	}
}

// ---------------------------------------------------------------- 客户端查询

// CustomerInfo 客户端权益快照：只返回必要的权益状态，不暴露订单与渠道流水。
func (s *Service) CustomerInfo(ctx context.Context, userID string) (*CustomerInfoResponse, error) {
	var items []model.UserEntitlement
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND is_active = true AND (expire_at IS NULL OR expire_at > ?)", userID, time.Now()).
		Order("entitlement_key ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	resp := &CustomerInfoResponse{
		UserID:       userID,
		Entitlements: make([]EntitlementView, 0, len(items)),
		ActiveKeys:   make([]string, 0, len(items)),
	}
	for i := range items {
		item := &items[i]
		resp.Entitlements = append(resp.Entitlements, EntitlementView{
			Key:      item.EntitlementKey,
			IsActive: item.IsActive,
			StartAt:  item.StartAt,
			ExpireAt: item.ExpireAt,
		})
		resp.ActiveKeys = append(resp.ActiveKeys, item.EntitlementKey)
	}
	return resp, nil
}

// HasEntitlement 判断用户当前是否拥有某个权益，供其他业务模块调用。
func (s *Service) HasEntitlement(ctx context.Context, userID, key string) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&model.UserEntitlement{}).
		Where("user_id = ? AND entitlement_key = ? AND is_active = true AND (expire_at IS NULL OR expire_at > ?)",
			userID, key, time.Now()).
		Count(&count).Error
	return count > 0, err
}

// ---------------------------------------------------------------- 管理端权益操作

// GrantInput 手动发放权益入参：plan_key 与 entitlement_key 二选一
type GrantInput struct {
	PlanKey        string
	EntitlementKey string
	Days           int
	Remark         string
}

// AdminGrant 管理员手动发放权益，必须落操作人与变更流水。
func (s *Service) AdminGrant(ctx context.Context, userID string, in GrantInput, operatorID string) error {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return fmt.Errorf("%w: 用户 ID 不能为空", ErrInvalidParam)
	}
	var userCount int64
	if err := s.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", userID).Count(&userCount).Error; err != nil {
		return err
	}
	if userCount == 0 {
		return fmt.Errorf("%w: 用户不存在", ErrInvalidParam)
	}

	var plan *model.Plan
	if in.PlanKey != "" {
		var item model.Plan
		err := s.db.WithContext(ctx).Where("plan_key = ?", in.PlanKey).First(&item).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPlanNotFound
			}
			return err
		}
		plan = &item
	} else {
		key := strings.TrimSpace(in.EntitlementKey)
		if key == "" || in.Days <= 0 {
			return fmt.Errorf("%w: 需要指定套餐或权益与天数", ErrInvalidParam)
		}
		var ent model.Entitlement
		if err := s.db.WithContext(ctx).Where("key = ?", key).First(&ent).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrEntitlementNotFound
			}
			return err
		}
		plan = &model.Plan{
			PlanKey:         "manual-" + key,
			Name:            "手动发放",
			Type:            model.PlanTypeOneTime,
			DurationDays:    in.Days,
			StackStrategy:   model.StackAppend,
			EntitlementKeys: model.StringList{key},
		}
	}

	remark := strings.TrimSpace(in.Remark)
	if remark == "" {
		remark = "管理员手动发放"
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.grantInTx(tx, grantRequest{
			UserID:     userID,
			Plan:       plan,
			Channel:    model.ChannelAdmin,
			OperatorID: operatorID,
			Remark:     remark,
			Now:        time.Now(),
		})
	})
}

// AdminRevoke 管理员收回权益：立即失效并保留流水。
func (s *Service) AdminRevoke(ctx context.Context, userID, key, remark, operatorID string) error {
	if remark == "" {
		remark = "管理员收回权益"
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current model.UserEntitlement
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND entitlement_key = ?", userID, key).
			First(&current).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrEntitlementNotFound
			}
			return err
		}

		now := time.Now()
		old := current.ExpireAt
		current.ExpireAt = &now
		current.IsActive = false
		current.Version++
		if err := tx.Save(&current).Error; err != nil {
			return err
		}
		return tx.Create(&model.EntitlementLog{
			UserID:         userID,
			EntitlementKey: key,
			Action:         model.EntitlementActionRevoke,
			OldExpireAt:    old,
			NewExpireAt:    &now,
			SourceChannel:  model.ChannelAdmin,
			OperatorID:     operatorID,
			Remark:         remark,
		}).Error
	})
}

// AdminSetActive 冻结 / 解冻权益（不改变到期时间）。
func (s *Service) AdminSetActive(ctx context.Context, userID, key string, active bool, operatorID string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current model.UserEntitlement
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND entitlement_key = ?", userID, key).
			First(&current).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrEntitlementNotFound
			}
			return err
		}
		current.IsActive = active
		current.Version++
		if err := tx.Save(&current).Error; err != nil {
			return err
		}
		action := model.EntitlementActionFreeze
		remark := "管理员冻结权益"
		if active {
			remark = "管理员解冻权益"
		}
		return tx.Create(&model.EntitlementLog{
			UserID:         userID,
			EntitlementKey: key,
			Action:         action,
			OldExpireAt:    current.ExpireAt,
			NewExpireAt:    current.ExpireAt,
			SourceChannel:  model.ChannelAdmin,
			OperatorID:     operatorID,
			Remark:         remark,
		}).Error
	})
}

// ListUserEntitlements 管理端查看某个用户的全部权益（含已过期）
func (s *Service) ListUserEntitlements(ctx context.Context, userID string) ([]model.UserEntitlement, error) {
	var items []model.UserEntitlement
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Order("entitlement_key ASC").Find(&items).Error
	return items, err
}

// ListEntitlementLogs 权益变更流水
func (s *Service) ListEntitlementLogs(ctx context.Context, userID string, offset, limit int) ([]model.EntitlementLog, int64, error) {
	query := s.db.WithContext(ctx).Model(&model.EntitlementLog{})
	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var logs []model.EntitlementLog
	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&logs).Error
	return logs, total, err
}

// ---------------------------------------------------------------- 卡密

// CreateVoucherInput 生成卡密入参
type CreateVoucherInput struct {
	PlanKey    string
	Count      int
	ExpireDays int // 卡密本身的有效期，0 表示不过期
	BatchNo    string
}

// CreateVoucherBatch 批量生成卡密
func (s *Service) CreateVoucherBatch(ctx context.Context, in CreateVoucherInput) ([]model.VoucherCard, error) {
	if in.Count <= 0 || in.Count > 500 {
		return nil, fmt.Errorf("%w: 单次生成数量需在 1-500 之间", ErrInvalidParam)
	}
	var plan model.Plan
	if err := s.db.WithContext(ctx).Where("plan_key = ? AND is_active = true", in.PlanKey).First(&plan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlanNotFound
		}
		return nil, err
	}

	batchNo := strings.TrimSpace(in.BatchNo)
	if batchNo == "" {
		batchNo = "B" + time.Now().Format("20060102150405")
	}
	var expireAt *time.Time
	if in.ExpireDays > 0 {
		t := time.Now().AddDate(0, 0, in.ExpireDays)
		expireAt = &t
	}

	cards := make([]model.VoucherCard, 0, in.Count)
	for i := 0; i < in.Count; i++ {
		code, err := newVoucherCode()
		if err != nil {
			return nil, err
		}
		cards = append(cards, model.VoucherCard{
			CardCode: code,
			PlanKey:  in.PlanKey,
			BatchNo:  batchNo,
			Status:   model.VoucherStatusUnused,
			ExpireAt: expireAt,
		})
	}
	if err := s.db.WithContext(ctx).Create(&cards).Error; err != nil {
		return nil, err
	}
	return cards, nil
}

// RedeemVoucher 用户核销卡密，发放对应套餐权益。
func (s *Service) RedeemVoucher(ctx context.Context, userID, code string) (*model.UserEntitlement, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return nil, ErrVoucherInvalid
	}

	var first *model.UserEntitlement
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var card model.VoucherCard
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("card_code = ?", code).First(&card).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrVoucherInvalid
			}
			return err
		}
		if card.Status != model.VoucherStatusUnused {
			return ErrVoucherInvalid
		}
		now := time.Now()
		if card.ExpireAt != nil && card.ExpireAt.Before(now) {
			card.Status = model.VoucherStatusExpired
			if err := tx.Save(&card).Error; err != nil {
				return err
			}
			return ErrVoucherInvalid
		}

		var plan model.Plan
		if err := tx.Where("plan_key = ? AND is_active = true", card.PlanKey).First(&plan).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPlanNotFound
			}
			return err
		}

		if err := s.grantInTx(tx, grantRequest{
			UserID:  userID,
			Plan:    &plan,
			Channel: model.ChannelCard,
			Remark:  "卡密核销：" + card.BatchNo,
			Now:     now,
		}); err != nil {
			return err
		}

		card.Status = model.VoucherStatusUsed
		card.UsedUserID = userID
		card.UsedAt = &now
		if err := tx.Save(&card).Error; err != nil {
			return err
		}

		if len(plan.EntitlementKeys) > 0 {
			var ent model.UserEntitlement
			if err := tx.Where("user_id = ? AND entitlement_key = ?", userID, plan.EntitlementKeys[0]).
				First(&ent).Error; err == nil {
				first = &ent
			}
		}
		return nil
	})
	return first, err
}

// ListVouchers 卡密列表
func (s *Service) ListVouchers(ctx context.Context, batchNo, status string, offset, limit int) ([]model.VoucherCard, int64, error) {
	query := s.db.WithContext(ctx).Model(&model.VoucherCard{})
	if batchNo != "" {
		query = query.Where("batch_no = ?", batchNo)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var cards []model.VoucherCard
	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&cards).Error
	return cards, total, err
}

func newVoucherCode() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	raw := strings.ToUpper(hex.EncodeToString(buf))
	return "CS-" + raw[0:4] + "-" + raw[4:8] + "-" + raw[8:12], nil
}
