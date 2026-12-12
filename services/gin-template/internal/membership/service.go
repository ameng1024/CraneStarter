package membership

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/points"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

// 会员模块对外错误。handler 只根据这些错误返回友好提示，内部错误统一 500。
var (
	ErrPlanReview           = errors.New("历史订单套餐已变更，待人工复核")
	ErrPlanNotFound         = errors.New("套餐不存在或已下架")
	ErrChannelNotAllowed    = errors.New("该渠道不支持购买此套餐")
	ErrOrderNotFound        = errors.New("订单不存在")
	ErrOrderNotPayable      = errors.New("订单状态不允许支付")
	ErrAmountMismatch       = errors.New("支付金额与订单不一致")
	ErrTooManyPendingOrders = errors.New("存在过多待支付订单，请稍后再试")
	ErrEntitlementNotFound  = errors.New("权益不存在")
	ErrVoucherInvalid       = errors.New("卡密无效或已被使用")
	ErrPaymentNotConfigured = errors.New("支付渠道未配置")
	ErrAppleNotConfigured   = errors.New("Apple 内购未配置")
	ErrInvalidSignature     = errors.New("签名校验失败")
	ErrInvalidParam         = errors.New("参数不合法")
)

var planKeyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)

// 待支付订单的存活时间与用户维度并发下单上限。
const (
	pendingOrderTTL     = 15 * time.Minute
	maxPendingPerUser   = 3
	orderNoLockInterval = 10 * time.Second
)

// Service 会员权益服务：套餐、下单、权益发放、渠道回调、卡密、管理端操作。
type Service struct {
	db     *gorm.DB
	cfg    *config.Config
	logger *slog.Logger

	wechat *wechatPay
	alipay *alipayPay
	apple  *appleService

	// points 积分系统，未启用时为 nil，积分相关能力自动降级
	points *points.Service

	// Apple 通知用内存队列消费，DB 里保留 pending 状态保证重启后可恢复
	reconcileMu sync.Mutex
	jobOnce     sync.Once
	jobs        chan uint64
	wg          sync.WaitGroup
}

// New 创建会员服务。任何渠道未配置都只降级该渠道，不影响服务启动。
func New(db *gorm.DB, cfg *config.Config, pointsService *points.Service) *Service {
	logger := slog.Default()
	s := &Service{
		db:     db,
		cfg:    cfg,
		logger: logger.With("module", "membership"),
		jobs:   make(chan uint64, 256),
		points: pointsService,
	}

	if cfg != nil {
		w, err := newWechatPay(cfg.Payment.Wechat)
		if err != nil {
			s.logger.Warn("微信支付未启用", "error", err)
		}
		s.wechat = w

		a, err := newAlipayPay(cfg.Payment.Alipay)
		if err != nil {
			s.logger.Warn("支付宝未启用", "error", err)
		}
		s.alipay = a

		ap, err := newAppleService(db, cfg.Apple, s.logger, s)
		if err != nil {
			s.logger.Warn("Apple 内购未启用", "error", err)
		}
		s.apple = ap
	}

	return s
}

// ---------------------------------------------------------------- 套餐

// PlanInput 套餐创建 / 更新入参
type PlanInput struct {
	PlanKey           string
	Name              string
	Description       string
	OriginalPrice     int64
	SalePrice         int64
	PointsPrice       int64
	Type              string
	DurationDays      int
	StackStrategy     string
	AvailableChannels []string
	EntitlementKeys   []string
	ChannelSkus       map[string]string
	Sort              int
	IsActive          *bool
}

func (s *Service) validatePlanInput(ctx context.Context, in *PlanInput) error {
	in.PlanKey = strings.TrimSpace(in.PlanKey)
	in.Name = strings.TrimSpace(in.Name)
	if in.PlanKey != "" && !planKeyPattern.MatchString(in.PlanKey) {
		return fmt.Errorf("%w: plan_key 只能是小写字母、数字、下划线或中划线", ErrInvalidParam)
	}
	if in.Name == "" {
		return fmt.Errorf("%w: 套餐名称不能为空", ErrInvalidParam)
	}
	switch in.Type {
	case model.PlanTypeSubscription, model.PlanTypeOneTime, model.PlanTypeConsumable:
	default:
		return fmt.Errorf("%w: 套餐类型不合法", ErrInvalidParam)
	}
	switch in.StackStrategy {
	case "", model.StackAppend, model.StackReplace:
	default:
		return fmt.Errorf("%w: 叠加策略不合法", ErrInvalidParam)
	}
	if in.SalePrice < 0 || in.OriginalPrice < 0 || in.PointsPrice < 0 {
		return fmt.Errorf("%w: 金额不能为负", ErrInvalidParam)
	}
	if in.Type != model.PlanTypeConsumable {
		if in.DurationDays <= 0 {
			return fmt.Errorf("%w: 有效天数必须大于 0", ErrInvalidParam)
		}
		if len(in.EntitlementKeys) == 0 {
			return fmt.Errorf("%w: 至少绑定一个权益", ErrInvalidParam)
		}
	}

	// 渠道白名单：只允许真实支付渠道，且每个渠道必须配置商品 ID，避免下单时才发现对不上
	in.AvailableChannels = dedupe(in.AvailableChannels)
	for _, ch := range in.AvailableChannels {
		switch ch {
		case model.ChannelWechat, model.ChannelAlipay, model.ChannelApple:
		default:
			return fmt.Errorf("%w: 售卖渠道 %q 不合法", ErrInvalidParam, ch)
		}
		if strings.TrimSpace(in.ChannelSkus[ch]) == "" {
			return fmt.Errorf("%w: 渠道 %q 缺少商品 ID", ErrInvalidParam, ch)
		}
	}

	// 权益 key 必须存在且启用
	in.EntitlementKeys = dedupe(in.EntitlementKeys)
	if len(in.EntitlementKeys) > 0 {
		var count int64
		if err := s.db.WithContext(ctx).Model(&model.Entitlement{}).
			Where("key IN ? AND is_active = true", in.EntitlementKeys).
			Count(&count).Error; err != nil {
			return err
		}
		if int(count) != len(in.EntitlementKeys) {
			return fmt.Errorf("%w: 存在不可用的权益标识", ErrInvalidParam)
		}
	}

	if in.ChannelSkus == nil {
		in.ChannelSkus = map[string]string{}
	}
	return nil
}

// CreatePlan 新建套餐
func (s *Service) CreatePlan(ctx context.Context, in PlanInput) (*model.Plan, error) {
	if err := s.validatePlanInput(ctx, &in); err != nil {
		return nil, err
	}
	plan := &model.Plan{
		PlanKey:           in.PlanKey,
		Name:              in.Name,
		Description:       in.Description,
		OriginalPrice:     in.OriginalPrice,
		SalePrice:         in.SalePrice,
		PointsPrice:       in.PointsPrice,
		Type:              in.Type,
		DurationDays:      in.DurationDays,
		StackStrategy:     defaultString(in.StackStrategy, model.StackAppend),
		AvailableChannels: model.StringList(in.AvailableChannels),
		EntitlementKeys:   model.StringList(in.EntitlementKeys),
		ChannelSkus:       model.StringMap(in.ChannelSkus),
		Sort:              in.Sort,
		IsActive:          true,
	}
	if in.IsActive != nil {
		plan.IsActive = *in.IsActive
	}
	if err := s.db.WithContext(ctx).Create(plan).Error; err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("%w: plan_key 已存在", ErrInvalidParam)
		}
		return nil, err
	}
	return plan, nil
}

// UpdatePlan 更新套餐（plan_key 不允许改，渠道商品 ID 可改）
func (s *Service) UpdatePlan(ctx context.Context, id uint64, in PlanInput) (*model.Plan, error) {
	var plan model.Plan
	if err := s.db.WithContext(ctx).First(&plan, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlanNotFound
		}
		return nil, err
	}
	in.PlanKey = plan.PlanKey
	if err := s.validatePlanInput(ctx, &in); err != nil {
		return nil, err
	}
	plan.Name = in.Name
	plan.Description = in.Description
	plan.OriginalPrice = in.OriginalPrice
	plan.SalePrice = in.SalePrice
	plan.PointsPrice = in.PointsPrice
	plan.Type = in.Type
	plan.DurationDays = in.DurationDays
	plan.StackStrategy = defaultString(in.StackStrategy, model.StackAppend)
	plan.AvailableChannels = model.StringList(in.AvailableChannels)
	plan.EntitlementKeys = model.StringList(in.EntitlementKeys)
	plan.ChannelSkus = model.StringMap(in.ChannelSkus)
	plan.Sort = in.Sort
	if in.IsActive != nil {
		plan.IsActive = *in.IsActive
	}
	if err := s.db.WithContext(ctx).Save(&plan).Error; err != nil {
		return nil, err
	}
	return &plan, nil
}

// DeletePlan 下架套餐（软下架，保留历史订单可追溯）
func (s *Service) DeletePlan(ctx context.Context, id uint64) error {
	result := s.db.WithContext(ctx).Model(&model.Plan{}).Where("id = ?", id).Update("is_active", false)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrPlanNotFound
	}
	return nil
}

// ListPlans 管理端套餐列表（含下架）
func (s *Service) ListPlans(ctx context.Context) ([]model.Plan, error) {
	var plans []model.Plan
	err := s.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&plans).Error
	return plans, err
}

// ListSellablePlans 客户端付费墙列表：按渠道过滤，不下发其他渠道的商品 ID
func (s *Service) ListSellablePlans(ctx context.Context, channel string) ([]PlanView, error) {
	var plans []model.Plan
	if err := s.db.WithContext(ctx).
		Where("is_active = true").
		Order("sort ASC, id ASC").
		Find(&plans).Error; err != nil {
		return nil, err
	}
	views := make([]PlanView, 0, len(plans))
	for i := range plans {
		plan := &plans[i]
		if channel != "" && !plan.AllowsChannel(channel) {
			continue
		}
		views = append(views, PlanView{
			PlanKey:         plan.PlanKey,
			Name:            plan.Name,
			Description:     plan.Description,
			OriginalPrice:   plan.OriginalPrice,
			SalePrice:       plan.SalePrice,
			PointsPrice:     plan.PointsPrice,
			Type:            plan.Type,
			DurationDays:    plan.DurationDays,
			EntitlementKeys: []string(plan.EntitlementKeys),
			ChannelSku:      plan.ChannelSkus[channel],
		})
	}
	return views, nil
}

// ---------------------------------------------------------------- 权益定义

// EntitlementInput 权益定义入参
type EntitlementInput struct {
	Key         string
	Name        string
	Description string
	IsActive    *bool
}

// CreateEntitlement 新建权益定义
func (s *Service) CreateEntitlement(ctx context.Context, in EntitlementInput) (*model.Entitlement, error) {
	in.Key = strings.TrimSpace(in.Key)
	in.Name = strings.TrimSpace(in.Name)
	if !planKeyPattern.MatchString(in.Key) {
		return nil, fmt.Errorf("%w: 权益标识只能是小写字母、数字、下划线或中划线", ErrInvalidParam)
	}
	if in.Name == "" {
		return nil, fmt.Errorf("%w: 权益名称不能为空", ErrInvalidParam)
	}
	item := &model.Entitlement{
		Key:         in.Key,
		Name:        in.Name,
		Description: in.Description,
		IsActive:    true,
	}
	if in.IsActive != nil {
		item.IsActive = *in.IsActive
	}
	if err := s.db.WithContext(ctx).Create(item).Error; err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("%w: 权益标识已存在", ErrInvalidParam)
		}
		return nil, err
	}
	return item, nil
}

// UpdateEntitlement 更新权益定义
func (s *Service) UpdateEntitlement(ctx context.Context, id uint64, in EntitlementInput) (*model.Entitlement, error) {
	var item model.Entitlement
	if err := s.db.WithContext(ctx).First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrEntitlementNotFound
		}
		return nil, err
	}
	if name := strings.TrimSpace(in.Name); name != "" {
		item.Name = name
	}
	item.Description = in.Description
	if in.IsActive != nil {
		item.IsActive = *in.IsActive
	}
	if err := s.db.WithContext(ctx).Save(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// DeleteEntitlement 停用权益定义
func (s *Service) DeleteEntitlement(ctx context.Context, id uint64) error {
	result := s.db.WithContext(ctx).Model(&model.Entitlement{}).Where("id = ?", id).Update("is_active", false)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrEntitlementNotFound
	}
	return nil
}

// ListEntitlements 权益定义列表
func (s *Service) ListEntitlements(ctx context.Context) ([]model.Entitlement, error) {
	var items []model.Entitlement
	err := s.db.WithContext(ctx).Order("id ASC").Find(&items).Error
	return items, err
}

// ---------------------------------------------------------------- 工具

func dedupe(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "SQLSTATE 23505") || strings.Contains(err.Error(), "duplicate key")
}

func strPtr(s string) *string {
	return &s
}
