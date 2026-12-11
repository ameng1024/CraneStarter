package model

import "time"

// 退款状态
const (
	RefundStatusPending  = "pending"  // 待渠道退款（需要去微信/支付宝后台操作后回填）
	RefundStatusSuccess  = "success"  // 已退款
	RefundStatusFailed   = "failed"   // 渠道退款失败 / 用户放弃
	RefundStatusCanceled = "canceled" // 撤销（未发生资金变动）
)

// RefundRecord 退款工单。一笔订单可以多次部分退款，累计金额不超过订单金额。
type RefundRecord struct {
	ID       uint64 `json:"id" gorm:"primaryKey"`
	RefundNo string `json:"refund_no" gorm:"type:varchar(64);uniqueIndex;not null"`

	OrderID uint64 `json:"order_id" gorm:"not null;index"`
	OrderNo string `json:"order_no" gorm:"type:varchar(64);not null;index"`
	UserID  string `json:"user_id" gorm:"type:varchar(36);not null;index"`
	Channel string `json:"channel" gorm:"type:varchar(32);not null;index"`

	// Amount 退款金额（分）。积分订单的 Amount 为 0，PointsRefund 记录退回积分数。
	Amount       int64 `json:"amount" gorm:"not null;default:0"`
	PointsRefund int64 `json:"points_refund" gorm:"not null;default:0"`

	Reason string `json:"reason" gorm:"type:varchar(255);not null;default:''"`
	Status string `json:"status" gorm:"type:varchar(16);not null;default:'pending';index"`

	ChannelRefundNo string `json:"channel_refund_no" gorm:"type:varchar(128);not null;default:''"`
	OperatorID      string `json:"operator_id" gorm:"type:varchar(36);not null;default:''"`
	Remark          string `json:"remark" gorm:"type:text;not null;default:''"`

	FinishedAt *time.Time `json:"finished_at"`
	CreatedAt  time.Time  `json:"created_at" gorm:"index"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// TableName 指定表名
func (RefundRecord) TableName() string {
	return "membership_refunds"
}
