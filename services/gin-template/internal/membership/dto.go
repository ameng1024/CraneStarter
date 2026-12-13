package membership

import "time"

// PlanView 客户端付费墙套餐。不含其他渠道的商品 ID。
type PlanView struct {
	PlanKey         string        `json:"plan_key"`
	Name            string        `json:"name"`
	Description     string        `json:"description"`
	OriginalPrice   int64         `json:"original_price"`
	SalePrice       int64         `json:"sale_price"`
	PointsPrice     int64         `json:"points_price"`
	Type            string        `json:"type"`
	DurationDays    int           `json:"duration_days"`
	EntitlementKeys []string      `json:"entitlement_keys"`
	Benefits        []BenefitView `json:"benefits"`
	ChannelSku      string        `json:"channel_sku,omitempty"`
}

// BenefitView 是付费墙展示用的权益文案。Key 仍用于客户端判断功能，名称和说明用于用户展示。
type BenefitView struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// EntitlementView 客户端权益状态
type EntitlementView struct {
	Key      string     `json:"key"`
	IsActive bool       `json:"is_active"`
	StartAt  time.Time  `json:"start_at"`
	ExpireAt *time.Time `json:"expire_at"`
}

// CustomerInfoResponse 客户端权益快照（对齐 RevenueCat CustomerInfo 的最小集合）
type CustomerInfoResponse struct {
	UserID       string            `json:"user_id"`
	ActiveKeys   []string          `json:"active_keys"`
	Entitlements []EntitlementView `json:"entitlements"`
}

// PayParams 各渠道支付参数
type PayParams struct {
	Type            string `json:"type"`
	CodeURL         string `json:"code_url,omitempty"`
	PayURL          string `json:"pay_url,omitempty"`
	ProductID       string `json:"product_id,omitempty"`
	AppAccountToken string `json:"app_account_token,omitempty"`
}

// OrderView 下单结果
type OrderView struct {
	OrderNo   string     `json:"order_no"`
	PlanKey   string     `json:"plan_key"`
	Title     string     `json:"title"`
	Channel   string     `json:"channel"`
	Amount    int64      `json:"amount"`
	Points    int64      `json:"points"`
	Currency  string     `json:"currency"`
	Status    string     `json:"status"`
	ExpireAt  time.Time  `json:"expire_at"`
	CreatedAt time.Time  `json:"created_at"`
	Pay       *PayParams `json:"pay,omitempty"`
}

// PageResult 通用分页结果
type PageResult[T any] struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
	List     []T   `json:"list"`
}
