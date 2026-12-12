package model

import "time"

// 对账差异类型
const (
	ReconcileMatched        = "matched"         // 账单与本地一致
	ReconcileAmountMismatch = "amount_mismatch" // 金额不一致
	ReconcileStatusMismatch = "status_mismatch" // 状态不一致（如账单已退款、本地仍支付中）
	ReconcileMissingLocal   = "missing_local"   // 账单有、本地无（漏单，钱到账但没发权益）
	ReconcileMissingBill    = "missing_bill"    // 本地有、账单无（多为测试单或渠道未结算）
)

// ReconcileBatch 一次对账导入。同一渠道、日期只保留一份生效账单，重导保留历史批次。
type ReconcileBatch struct {
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
	ID         uint64     `json:"id" gorm:"primaryKey"`
	BatchNo    string     `json:"batch_no" gorm:"type:varchar(64);uniqueIndex;not null"`

	Channel  string `json:"channel" gorm:"type:varchar(32);not null;index"`
	BillDate string `json:"bill_date" gorm:"type:varchar(10);not null;index"`
	FileName string `json:"file_name" gorm:"type:varchar(255);not null;default:''"`

	TotalCount    int    `json:"total_count" gorm:"not null;default:0"`
	TotalAmount   int64  `json:"total_amount" gorm:"not null;default:0"`
	MatchedAmount *int64 `json:"matched_amount"` // 历史批次未统计时为 nil
	MatchedCount  int    `json:"matched_count" gorm:"not null;default:0"`
	DiffCount     int    `json:"diff_count" gorm:"not null;default:0"`

	CreatedBy string    `json:"created_by" gorm:"type:varchar(36);not null;default:''"`
	CreatedAt time.Time `json:"created_at" gorm:"index"`
}

// TableName 指定表名
func (ReconcileBatch) TableName() string {
	return "reconcile_batches"
}

// ReconcileItem 对账明细，只落差异行与关键匹配行。
type ReconcileItem struct {
	ID      uint64 `json:"id" gorm:"primaryKey"`
	BatchID uint64 `json:"batch_id" gorm:"not null;index"`

	DiffType string `json:"diff_type" gorm:"type:varchar(24);not null;index"`

	BillOrderNo string `json:"bill_order_no" gorm:"type:varchar(64);not null;default:'';index"`
	BillTradeNo string `json:"bill_trade_no" gorm:"type:varchar(128);not null;default:''"`
	BillAmount  int64  `json:"bill_amount" gorm:"not null;default:0"`
	BillStatus  string `json:"bill_status" gorm:"type:varchar(32);not null;default:''"`

	OrderID     *uint64 `json:"order_id"`
	OrderNo     string  `json:"order_no" gorm:"type:varchar(64);not null;default:'';index"`
	LocalAmount int64   `json:"local_amount" gorm:"not null;default:0"`
	LocalStatus string  `json:"local_status" gorm:"type:varchar(32);not null;default:''"`

	Note      string    `json:"note" gorm:"type:varchar(255);not null;default:''"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName 指定表名
func (ReconcileItem) TableName() string {
	return "reconcile_items"
}
