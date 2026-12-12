package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// 会员渠道
const (
	ChannelWechat = "wechat"
	ChannelAlipay = "alipay"
	ChannelApple  = "apple"
	ChannelAdmin  = "admin"
	ChannelCard   = "card"
	ChannelPoints = "points" // 积分抵扣
)

// 套餐类型
const (
	PlanTypeSubscription = "subscription" // 自动续费订阅
	PlanTypeOneTime      = "one_time"     // 一次性购买，到期失效
	PlanTypeConsumable   = "consumable"   // 消耗型（不进入权益表）
)

// 权益叠加策略
const (
	StackAppend  = "append"  // 在剩余有效期上累加
	StackReplace = "replace" // 直接覆盖为新的有效期
)

// 订单状态
const (
	OrderStatusPending           = "pending"
	OrderStatusPaid              = "paid"
	OrderStatusPartiallyRefunded = "partially_refunded"
	OrderStatusRefunded          = "refunded"
	OrderStatusCanceled          = "canceled"
	OrderStatusExpired           = "expired"
)

// 权益变更动作
const (
	EntitlementActionGrant  = "grant"
	EntitlementActionExtend = "extend"
	EntitlementActionRevoke = "revoke"
	EntitlementActionFreeze = "freeze"
	EntitlementActionExpire = "expire"
)

// 卡密状态
const (
	VoucherStatusUnused  = "unused"
	VoucherStatusUsed    = "used"
	VoucherStatusExpired = "expired"
)

// Apple 通知处理状态
const (
	AppleNotificationPending = "pending"
	AppleNotificationDone    = "done"
	AppleNotificationFailed  = "failed"
)

// StringList 以 JSON 数组存储的字符串列表（PG jsonb）
type StringList []string

// Value 实现 driver.Valuer
func (s StringList) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	b, err := json.Marshal([]string(s))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan 实现 sql.Scanner
func (s *StringList) Scan(value any) error {
	raw, err := toRawJSON(value)
	if err != nil {
		return fmt.Errorf("model.StringList: %w", err)
	}
	if raw == nil {
		*s = nil
		return nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return err
	}
	*s = out
	return nil
}

// StringMap 以 JSON 对象存储的字符串映射（PG jsonb），例如各渠道商品 ID
type StringMap map[string]string

// Value 实现 driver.Valuer
func (m StringMap) Value() (driver.Value, error) {
	if m == nil {
		return "{}", nil
	}
	b, err := json.Marshal(map[string]string(m))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan 实现 sql.Scanner
func (m *StringMap) Scan(value any) error {
	raw, err := toRawJSON(value)
	if err != nil {
		return fmt.Errorf("model.StringMap: %w", err)
	}
	if raw == nil {
		*m = nil
		return nil
	}
	var out map[string]string
	if err := json.Unmarshal(raw, &out); err != nil {
		return err
	}
	*m = out
	return nil
}

// JSONMap 以 JSON 对象存储的任意报文（回调原文等）
type JSONMap map[string]any

// Value 实现 driver.Valuer
func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return "{}", nil
	}
	b, err := json.Marshal(map[string]any(m))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan 实现 sql.Scanner
func (m *JSONMap) Scan(value any) error {
	raw, err := toRawJSON(value)
	if err != nil {
		return fmt.Errorf("model.JSONMap: %w", err)
	}
	if raw == nil {
		*m = nil
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return err
	}
	*m = out
	return nil
}

func toRawJSON(value any) ([]byte, error) {
	if value == nil {
		return nil, nil
	}
	switch v := value.(type) {
	case []byte:
		if len(v) == 0 {
			return nil, nil
		}
		return v, nil
	case string:
		if v == "" {
			return nil, nil
		}
		return []byte(v), nil
	default:
		return nil, fmt.Errorf("unsupported type %T", value)
	}
}

// Entitlement 权益定义。客户端按 Key 判断功能开关，不复用商店商品 ID。
type Entitlement struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	Key         string    `json:"key" gorm:"type:varchar(64);uniqueIndex;not null"`
	Name        string    `json:"name" gorm:"type:varchar(128);not null"`
	Description string    `json:"description" gorm:"type:text;not null;default:''"`
	IsActive    bool      `json:"is_active" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Entitlement) TableName() string {
	return "membership_entitlements"
}

// Plan 售卖套餐，绑定权益与各渠道商品 ID。
type Plan struct {
	ID          uint64 `json:"id" gorm:"primaryKey"`
	PlanKey     string `json:"plan_key" gorm:"type:varchar(64);uniqueIndex;not null"`
	Name        string `json:"name" gorm:"type:varchar(128);not null"`
	Description string `json:"description" gorm:"type:text;not null;default:''"`

	// 金额统一用分，避免浮点误差；实际支付金额只从后端读取
	OriginalPrice int64 `json:"original_price" gorm:"not null;default:0"`
	SalePrice     int64 `json:"sale_price" gorm:"not null;default:0"`

	// PointsPrice 积分价（0 表示不支持积分购买）
	PointsPrice int64 `json:"points_price" gorm:"not null;default:0"`

	Type          string `json:"type" gorm:"type:varchar(32);not null;default:'one_time'"`
	DurationDays  int    `json:"duration_days" gorm:"not null;default:0"` // >=9999 视为永久
	StackStrategy string `json:"stack_strategy" gorm:"type:varchar(32);not null;default:'append'"`

	AvailableChannels StringList `json:"available_channels" gorm:"type:jsonb;not null;default:'[]'"`
	EntitlementKeys   StringList `json:"entitlement_keys" gorm:"type:jsonb;not null;default:'[]'"`
	ChannelSkus       StringMap  `json:"channel_skus" gorm:"type:jsonb;not null;default:'{}'"`

	Sort      int       `json:"sort" gorm:"not null;default:0;index"`
	IsActive  bool      `json:"is_active" gorm:"not null;index"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Plan) TableName() string {
	return "membership_plans"
}

// IsLifetime 是否为永久套餐
func (p *Plan) IsLifetime() bool {
	return p.DurationDays >= 9999
}

// AllowsChannel 套餐是否允许在指定渠道售卖
func (p *Plan) AllowsChannel(channel string) bool {
	for _, item := range p.AvailableChannels {
		if item == channel {
			return true
		}
	}
	return false
}

// UserEntitlement 用户当前生效权益（user_id + entitlement_key 唯一）。
// 历史发放流水统一落在 membership_entitlement_logs。
type UserEntitlement struct {
	ID             uint64 `json:"id" gorm:"primaryKey"`
	UserID         string `json:"user_id" gorm:"type:varchar(36);not null;uniqueIndex:idx_membership_user_entitlement"`
	EntitlementKey string `json:"entitlement_key" gorm:"type:varchar(64);not null;uniqueIndex:idx_membership_user_entitlement"`

	StartAt  time.Time  `json:"start_at" gorm:"not null"`
	ExpireAt *time.Time `json:"expire_at"` // nil 表示永久

	SourceChannel string  `json:"source_channel" gorm:"type:varchar(32);not null;default:''"`
	SourceOrderID *uint64 `json:"source_order_id"`
	IsActive      bool    `json:"is_active" gorm:"not null;default:true;index"`
	Version       int64   `json:"version" gorm:"not null;default:1"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (UserEntitlement) TableName() string {
	return "membership_user_entitlements"
}

// NetCashCondition 人民币净收入按原支付日归属，排除积分兑换和已全退订单。
const NetCashCondition = "currency = 'CNY' AND channel <> 'points' AND status IN ('paid','partially_refunded') AND amount > refunded_amount"

// MembershipOrder 统一下单与渠道订单。order_no 唯一，回调幂等的锚点。
type MembershipOrder struct {
	// 保存成交时的履约约定，防止套餐编辑改变历史交易。
	PlanSnapshot *Plan  `json:"-" gorm:"type:jsonb;serializer:json"`
	ReviewReason string `json:"review_reason,omitempty" gorm:"type:text;not null;default:''"`
	ID           uint64 `json:"id" gorm:"primaryKey"`
	OrderNo      string `json:"order_no" gorm:"type:varchar(64);uniqueIndex;not null"`
	UserID       string `json:"user_id" gorm:"type:varchar(36);not null;index"`

	PlanKey string `json:"plan_key" gorm:"type:varchar(64);not null"`
	Title   string `json:"title" gorm:"type:varchar(200);not null;default:''"`

	Channel        string `json:"channel" gorm:"type:varchar(32);not null;index"`
	ChannelTradeNo string `json:"channel_trade_no" gorm:"type:varchar(128);index"`

	Amount   int64  `json:"amount" gorm:"not null;default:0"`
	Currency string `json:"currency" gorm:"type:varchar(8);not null;default:'CNY'"`

	// PointsCost 本单消耗的积分（积分支付订单），RefundedAmount 已退款金额（分）
	PointsCost     int64 `json:"points_cost" gorm:"not null;default:0"`
	RefundedAmount int64 `json:"refunded_amount" gorm:"not null;default:0"`

	Status string `json:"status" gorm:"type:varchar(32);not null;index"`

	// AppAccountToken 绑定 App Store 交易与本地订单，StoreKit 端下单时透传
	AppAccountToken string  `json:"-" gorm:"type:varchar(64);index"`
	RawCallback     JSONMap `json:"-" gorm:"type:jsonb"`

	PaidAt    *time.Time `json:"paid_at"`
	RefundAt  *time.Time `json:"refund_at"`
	ExpireAt  time.Time  `json:"expire_at"` // 待支付超时时间
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// TableName 指定表名
func (MembershipOrder) TableName() string {
	return "membership_orders"
}

// EntitlementLog 权益变更流水，任何发放 / 延长 / 回收都必须落一条。
type EntitlementLog struct {
	// 发放流水的不可变参数。空策略表示升级前只记录汇总值的历史流水。
	GrantStrategy  string     `json:"-" gorm:"type:varchar(16);not null;default:''"`
	GrantDays      int        `json:"-"`
	GrantUntil     *time.Time `json:"-"`
	HadPrevious    bool       `json:"-"`
	ReversedAt     *time.Time `json:"-"`
	ID             uint64     `json:"id" gorm:"primaryKey"`
	UserID         string     `json:"user_id" gorm:"type:varchar(36);not null;index"`
	EntitlementKey string     `json:"entitlement_key" gorm:"type:varchar(64);not null;index"`

	Action      string     `json:"action" gorm:"type:varchar(32);not null"`
	OldExpireAt *time.Time `json:"old_expire_at"`
	NewExpireAt *time.Time `json:"new_expire_at"`

	SourceChannel string  `json:"source_channel" gorm:"type:varchar(32);not null;default:''"`
	SourceOrderID *uint64 `json:"source_order_id"`
	OperatorID    string  `json:"operator_id" gorm:"type:varchar(36);not null;default:''"`
	Remark        string  `json:"remark" gorm:"type:text;not null;default:''"`

	CreatedAt time.Time `json:"created_at" gorm:"index"`
}

// TableName 指定表名
func (EntitlementLog) TableName() string {
	return "membership_entitlement_logs"
}

// VoucherCard 卡密，用于线下 / 社群发放。
type VoucherCard struct {
	ID       uint64 `json:"id" gorm:"primaryKey"`
	CardCode string `json:"card_code" gorm:"type:varchar(64);uniqueIndex;not null"`
	PlanKey  string `json:"plan_key" gorm:"type:varchar(64);not null;index"`
	BatchNo  string `json:"batch_no" gorm:"type:varchar(64);not null;default:'';index"`
	Status   string `json:"status" gorm:"type:varchar(16);not null;default:'unused';index"`

	UsedUserID string     `json:"used_user_id" gorm:"type:varchar(36);not null;default:''"`
	UsedAt     *time.Time `json:"used_at"`
	ExpireAt   *time.Time `json:"expire_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (VoucherCard) TableName() string {
	return "membership_voucher_cards"
}

// AppleNotification 苹果服务端通知落库，保证通知不丢、可重试、可去重。
type AppleNotification struct {
	ID             uint64 `json:"id" gorm:"primaryKey"`
	NotificationID string `json:"notification_id" gorm:"type:varchar(64);uniqueIndex;not null"`
	Type           string `json:"type" gorm:"type:varchar(64);not null;default:''"`
	Subtype        string `json:"subtype" gorm:"type:varchar(64);not null;default:''"`
	TransactionID  string `json:"transaction_id" gorm:"type:varchar(64);not null;default:'';index"`
	Environment    string `json:"environment" gorm:"type:varchar(16);not null;default:''"`

	Status    string `json:"status" gorm:"type:varchar(16);not null;default:'pending';index"`
	Attempts  int    `json:"attempts" gorm:"not null;default:0"`
	LastError string `json:"last_error" gorm:"type:text;not null;default:''"`

	SignedPayload string    `json:"-" gorm:"type:text;not null"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName 指定表名
func (AppleNotification) TableName() string {
	return "membership_apple_notifications"
}
