package model

import "time"

// 角色编码约束（与 users.role 字段长度保持一致）
const (
	RoleCodeMaxLen = 20
)

// Role 后台角色。users.role 存的就是角色 code，
// 内置角色（IsSystem=true）不允许删除或改 code，避免把后台锁死。
type Role struct {
	ID          string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Code        string    `json:"code" gorm:"uniqueIndex;type:varchar(32);not null"`
	Name        string    `json:"name" gorm:"type:varchar(50);not null"`
	Description string    `json:"description" gorm:"type:varchar(255);not null;default:''"`
	IsSystem    bool      `json:"is_system" gorm:"not null;default:false"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Role) TableName() string {
	return "roles"
}

// RolePermission 角色与权限点的绑定。权限点用字符串编码，代码里维护catalog。
type RolePermission struct {
	RoleCode   string    `json:"role_code" gorm:"primaryKey;type:varchar(32)"`
	Permission string    `json:"permission" gorm:"primaryKey;type:varchar(64)"`
	CreatedAt  time.Time `json:"created_at"`
}

// TableName 指定表名
func (RolePermission) TableName() string {
	return "role_permissions"
}
