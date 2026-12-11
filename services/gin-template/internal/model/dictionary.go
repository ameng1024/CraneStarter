package model

import "time"

// 字典项状态
const (
	DictStatusEnabled  = "enabled"
	DictStatusDisabled = "disabled"
)

// DictType 数据字典类型，例如 order_status / feedback_type
type DictType struct {
	ID        string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Code      string    `json:"code" gorm:"uniqueIndex;type:varchar(64);not null"`
	Name      string    `json:"name" gorm:"type:varchar(100);not null"`
	Remark    string    `json:"remark" gorm:"type:varchar(255);not null;default:''"`
	IsSystem  bool      `json:"is_system" gorm:"not null;default:false"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (DictType) TableName() string {
	return "dict_types"
}

// DictItem 字典项
type DictItem struct {
	ID        string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	DictCode  string    `json:"dict_code" gorm:"type:varchar(64);not null;index"`
	Label     string    `json:"label" gorm:"type:varchar(100);not null"`
	Value     string    `json:"value" gorm:"type:varchar(100);not null"`
	Sort      int       `json:"sort" gorm:"not null;default:0"`
	Status    string    `json:"status" gorm:"type:varchar(16);not null;default:'enabled';index"`
	Color     string    `json:"color" gorm:"type:varchar(16);not null;default:''"`
	Remark    string    `json:"remark" gorm:"type:varchar(255);not null;default:''"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (DictItem) TableName() string {
	return "dict_items"
}
