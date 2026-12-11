package model

import "time"

// 审计动作分类
const (
	AuditActionCreate = "create"
	AuditActionUpdate = "update"
	AuditActionDelete = "delete"
	AuditActionLogin  = "login"
	AuditActionOther  = "other"
)

// AuditLog 后台操作审计。只记录写操作与登录，读请求不进表。
type AuditLog struct {
	ID         uint64    `json:"id" gorm:"primaryKey"`
	ActorID    string    `json:"actor_id" gorm:"type:varchar(36);index"`
	ActorName  string    `json:"actor_name" gorm:"type:varchar(50);index"`
	Module     string    `json:"module" gorm:"type:varchar(32);index"`
	Action     string    `json:"action" gorm:"type:varchar(16);index"`
	Method     string    `json:"method" gorm:"type:varchar(10);not null"`
	Path       string    `json:"path" gorm:"type:varchar(255);index"`
	StatusCode int       `json:"status_code" gorm:"not null;default:0"`
	IP         string    `json:"ip" gorm:"type:varchar(64);not null;default:''"`
	UserAgent  string    `json:"user_agent" gorm:"type:varchar(255);not null;default:''"`
	Body       string    `json:"body" gorm:"type:text;not null;default:''"`
	DurationMS int64     `json:"duration_ms" gorm:"not null;default:0"`
	CreatedAt  time.Time `json:"created_at" gorm:"index"`
}

// TableName 指定表名
func (AuditLog) TableName() string {
	return "audit_logs"
}
