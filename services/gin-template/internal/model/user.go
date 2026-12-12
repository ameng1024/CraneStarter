package model

import (
	"time"

	"gorm.io/gorm"
)

// 账号角色。后台只允许系统账号（RoleSystem）登录。
const (
	RoleSystem = "admin" // 系统管理员账号
	RoleUser   = "user"  // 普通用户账号
)

// User 用户模型
type User struct {
	ID       string `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Username string `json:"username" gorm:"uniqueIndex;type:varchar(50);not null"`
	Email    string `json:"email" gorm:"type:varchar(100);not null;default:'';index"`
	// Phone 手机号，手机号注册的用户用它登录；邮箱注册的用户在绑定手机号后也会写入。
	// 唯一性用部分索引保证（空手机号不参与），见 database.InitDB。
	Phone    string `json:"phone" gorm:"type:varchar(20);not null;default:'';index"`
	Password string `json:"-" gorm:"type:varchar(255);not null"`
	Age      int    `json:"age" gorm:"type:int"`
	Role     string `json:"role" gorm:"type:varchar(20);not null;default:'user';index"`

	// 个人资料
	Nickname  string `json:"nickname" gorm:"type:varchar(50);not null;default:''"`
	Avatar    string `json:"avatar" gorm:"type:varchar(500);not null;default:''"`
	Signature string `json:"signature" gorm:"type:varchar(255);not null;default:''"`
	Title     string `json:"title" gorm:"type:varchar(50);not null;default:''"`
	Team      string `json:"team" gorm:"type:varchar(50);not null;default:''"`
	Province  string `json:"province" gorm:"type:varchar(50);not null;default:''"`
	City      string `json:"city" gorm:"type:varchar(50);not null;default:''"`
	Address   string `json:"address" gorm:"type:varchar(255);not null;default:''"`
	Tags      string `json:"-" gorm:"type:text;not null;default:''"` // 英文逗号分隔

	// 安全相关
	// Disabled 为 true 时禁止登录，且已签发的 token 立即失效（middleware 会校验）
	Disabled bool `json:"disabled" gorm:"not null;default:false"`
	// TokenVersion 用于吊销已签发的 JWT：改密、重置、注销、禁用、强制下线时 +1
	TokenVersion     int        `json:"-" gorm:"not null;default:0"`
	PasswordStrength string     `json:"-" gorm:"type:varchar(10);not null;default:'strong'"`
	LastLoginAt      *time.Time `json:"last_login_at"`
	LastLoginIP      string     `json:"last_login_ip" gorm:"type:varchar(64);not null;default:''"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// 账号绑定渠道
const (
	BindingProviderPhone  = "phone"
	BindingProviderWeChat = "wechat"
	BindingProviderQQ     = "qq"
	BindingProviderHuawei = "huawei"
)

// UserBinding 第三方账号 / 手机号绑定
type UserBinding struct {
	ID       string `json:"id" gorm:"primaryKey;type:varchar(36)"`
	UserID   string `json:"user_id" gorm:"uniqueIndex:idx_user_provider;type:varchar(36);not null"`
	Provider string `json:"provider" gorm:"uniqueIndex:idx_user_provider;type:varchar(20);not null"`
	OpenID   string `json:"open_id" gorm:"type:varchar(128);not null;default:''"`
	// UnionID 微信开放平台同一主体下的多个应用（Android、iOS）openid 各不相同、unionid 相同，
	// 靠它才能认出是同一个人。渠道没有返回时为空。
	UnionID   string    `json:"union_id" gorm:"type:varchar(128);not null;default:''"`
	Account   string    `json:"account" gorm:"type:varchar(100);not null;default:''"`  // 展示账号：手机号 / 第三方昵称
	Nickname  string    `json:"nickname" gorm:"type:varchar(100);not null;default:''"` // 第三方昵称
	Avatar    string    `json:"avatar" gorm:"type:varchar(500);not null;default:''"`
	BoundAt   time.Time `json:"bound_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (UserBinding) TableName() string {
	return "user_bindings"
}

// UserNotificationSetting 消息通知开关
type UserNotificationSetting struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    string    `json:"user_id" gorm:"uniqueIndex:idx_user_notify_key;type:varchar(36);not null"`
	Key       string    `json:"key" gorm:"uniqueIndex:idx_user_notify_key;type:varchar(50);not null"`
	Enabled   bool      `json:"enabled" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (UserNotificationSetting) TableName() string {
	return "user_notification_settings"
}

// VerifyCode 手机验证码。登录 / 注册 / 重置密码 / 绑定手机号共用一条记录表，
// 用 scene 区分场景。新记录只存 sha256(secret:code)，Code 列保留兼容历史数据。
type VerifyCode struct {
	ID        uint       `json:"id" gorm:"primaryKey;autoIncrement"`
	Phone     string     `json:"phone" gorm:"index:idx_phone_scene;type:varchar(20);not null"`
	Code      string     `json:"-" gorm:"type:varchar(10);not null;default:''"` // 历史字段，新记录为空
	CodeHash  string     `json:"-" gorm:"type:varchar(64);not null;default:''"`
	Scene     string     `json:"scene" gorm:"index:idx_phone_scene;type:varchar(20);not null"`
	IP        string     `json:"ip" gorm:"type:varchar(64);not null;default:''"`
	Attempts  int        `json:"attempts" gorm:"not null;default:0"`
	ExpiresAt time.Time  `json:"expires_at"`
	Used      bool       `json:"used" gorm:"not null;default:false"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// TableName 指定表名
func (VerifyCode) TableName() string {
	return "verify_codes"
}

// EmailVerifyCode 邮箱验证码（找回密码等场景）
// CodeHash 存 sha256(secret:code)，不落明文；Attempts 限制爆破次数。
type EmailVerifyCode struct {
	ID        uint       `json:"id" gorm:"primaryKey;autoIncrement"`
	Email     string     `json:"email" gorm:"index:idx_email_scene;type:varchar(100);not null"`
	Scene     string     `json:"scene" gorm:"index:idx_email_scene;type:varchar(20);not null"`
	CodeHash  string     `json:"-" gorm:"type:varchar(64);not null"`
	IP        string     `json:"ip" gorm:"type:varchar(64);not null;default:''"`
	Attempts  int        `json:"attempts" gorm:"not null;default:0"`
	Used      bool       `json:"used" gorm:"not null;default:false"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// TableName 指定表名
func (EmailVerifyCode) TableName() string {
	return "email_verify_codes"
}
