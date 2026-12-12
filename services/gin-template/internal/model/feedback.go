package model

import "time"

// 意见反馈状态
const (
	FeedbackStatusPending = "pending"
	FeedbackStatusDone    = "done"
)

// 意见反馈类型
const (
	FeedbackKindSuggestion = "功能建议"
	FeedbackKindContent    = "内容纠错"
	FeedbackKindExperience = "产品体验"
	FeedbackKindAccount    = "账号问题"
	FeedbackKindOther      = "其他"
)

// 意见反馈来源
const (
	FeedbackSourceWeb       = "web"
	FeedbackSourceIOS       = "ios"
	FeedbackSourceAndroid   = "android"
	FeedbackSourceHarmonyOS = "harmonyos"
	FeedbackSourceMiniApp   = "miniapp"
	FeedbackSourceDesktop   = "desktop"
)

// Feedback 意见反馈工单
type Feedback struct {
	ID          string     `json:"id" gorm:"primaryKey;type:varchar(36)"`
	UserID      *string    `json:"user_id" gorm:"type:varchar(36);index"`
	Kind        string     `json:"kind" gorm:"type:varchar(20);not null;index"`
	Content     string     `json:"content" gorm:"type:text;not null"`
	Contact     string     `json:"contact" gorm:"type:varchar(120);not null;default:''"`
	Source      string     `json:"source" gorm:"type:varchar(20);not null;index"`
	Images      []string   `json:"images" gorm:"type:jsonb;serializer:json"`
	Status      string     `json:"status" gorm:"type:varchar(16);not null;default:'pending';index"`
	WaitingUser bool       `json:"waiting_user" gorm:"not null;default:false"`
	AdminNote   string     `json:"admin_note" gorm:"type:varchar(500);not null;default:''"`
	HandledBy   string     `json:"handled_by" gorm:"type:varchar(50);not null;default:''"`
	HandledAt   *time.Time `json:"handled_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Feedback) TableName() string {
	return "feedbacks"
}
