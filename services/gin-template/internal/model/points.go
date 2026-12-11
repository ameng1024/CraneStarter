package model

import "time"

// 积分类别
const (
	PointsTypeEarn   = "earn"   // 消费返积分
	PointsTypeSpend  = "spend"  // 积分支付抵扣
	PointsTypeRefund = "refund" // 订单退款退回积分
	PointsTypeAdjust = "adjust" // 人工调整
)

// 积分业务来源
const (
	PointsRefOrder  = "order"
	PointsRefManual = "manual"
)

// PointsRule 积分规则，单行配置，id 恒为 1。
type PointsRule struct {
	ID uint64 `json:"id" gorm:"primaryKey"`

	Enabled bool `json:"enabled" gorm:"not null;default:true"`

	// EarnPerYuan 每消费 1 元赠送的积分，0 表示不返积分
	EarnPerYuan int64 `json:"earn_per_yuan" gorm:"not null;default:1"`
	// RedeemPerYuan 抵扣 1 元需要的积分，即积分与人民币的兑换比例
	RedeemPerYuan int64 `json:"redeem_per_yuan" gorm:"not null;default:100"`
	// MinRedeem 单笔订单最少使用的积分，0 表示不限制
	MinRedeem int64 `json:"min_redeem" gorm:"not null;default:0"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (PointsRule) TableName() string {
	return "points_rules"
}

// PointsAccount 积分账户，一个用户一条，余额只通过流水变更。
type PointsAccount struct {
	ID     uint64 `json:"id" gorm:"primaryKey"`
	UserID string `json:"user_id" gorm:"type:varchar(36);uniqueIndex;not null"`

	Balance     int64 `json:"balance" gorm:"not null;default:0"`
	TotalEarned int64 `json:"total_earned" gorm:"not null;default:0"`
	TotalSpent  int64 `json:"total_spent" gorm:"not null;default:0"`

	Version int64 `json:"version" gorm:"not null;default:1"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (PointsAccount) TableName() string {
	return "points_accounts"
}

// PointsTransaction 积分流水。type + ref_type + ref_id 唯一，保证同一笔订单只记一次。
type PointsTransaction struct {
	ID     uint64 `json:"id" gorm:"primaryKey"`
	UserID string `json:"user_id" gorm:"type:varchar(36);not null;uniqueIndex:uniq_points_tx_ref;index"`

	Type   string `json:"type" gorm:"type:varchar(16);not null;uniqueIndex:uniq_points_tx_ref"`
	Change int64  `json:"change" gorm:"not null"`

	BalanceAfter int64 `json:"balance_after" gorm:"not null;default:0"`

	RefType string `json:"ref_type" gorm:"type:varchar(32);not null;default:'';uniqueIndex:uniq_points_tx_ref"`
	RefID   string `json:"ref_id" gorm:"type:varchar(64);not null;default:'';uniqueIndex:uniq_points_tx_ref"`

	Remark     string `json:"remark" gorm:"type:varchar(255);not null;default:''"`
	OperatorID string `json:"operator_id" gorm:"type:varchar(36);not null;default:''"`

	CreatedAt time.Time `json:"created_at" gorm:"index"`
}

// TableName 指定表名
func (PointsTransaction) TableName() string {
	return "points_transactions"
}
