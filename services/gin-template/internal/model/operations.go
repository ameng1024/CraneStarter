package model

import "time"

// Only handlers registered by the application can be scheduled.
type ScheduledJob struct {
	Key     string     `json:"key" gorm:"primaryKey"`
	Name    string     `json:"name"`
	Enabled bool       `json:"enabled"`
	Minutes int        `json:"minutes"`
	Retries int        `json:"retries"`
	LastRun *time.Time `json:"last_run"`
	Status  string     `json:"status"`
}

type JobRun struct {
	ID         uint64    `json:"id" gorm:"primaryKey"`
	Key        string    `json:"key" gorm:"index"`
	Trigger    string    `json:"trigger"`
	StartedAt  time.Time `json:"started_at" gorm:"index"`
	DurationMS int64     `json:"duration_ms"`
	Attempts   int       `json:"attempts"`
	Status     string    `json:"status"`
	Detail     string    `json:"detail"`
}

type AlertPolicy struct {
	ID       int    `json:"-" gorm:"primaryKey"`
	CPU      int    `json:"cpu" binding:"min=1,max=100"`
	Memory   int    `json:"memory" binding:"min=1,max=100"`
	Disk     int    `json:"disk" binding:"min=1,max=100"`
	Samples  int    `json:"samples" binding:"min=1,max=20"`
	Recovery bool   `json:"recovery"`
	Email    string `json:"email" binding:"omitempty,max=254,email"`
}
type AlertEvent struct {
	ID               uint64     `json:"id" gorm:"primaryKey"`
	Key              string     `json:"key" gorm:"index"`
	Detail           string     `json:"detail"`
	CreatedAt        time.Time  `json:"created_at"`
	ResolvedAt       *time.Time `json:"resolved_at" gorm:"index"`
	Delivery         string     `json:"delivery"`
	RecoveryDelivery string     `json:"recovery_delivery,omitempty"`
}

const TicketTemplateID = "ticket-reply"
const ClosedTicketTemplateID = "ticket-closed"

func IsTicketTemplate(id string) bool { return id == TicketTemplateID || id == ClosedTicketTemplateID }
func ClosedTicketTemplate() MessageTemplate {
	return MessageTemplate{ID: ClosedTicketTemplateID, Name: "工单办结提醒", Title: "你的反馈已处理", Content: "工单已办结，可在「我的工单」查看记录。"}
}

func DefaultTicketTemplate() MessageTemplate {
	return MessageTemplate{ID: TicketTemplateID, Name: "工单回复提醒", Title: "客服已回复你的反馈", Content: "请进入「意见反馈 → 我的工单」查看回复。"}
}

type MessageTemplate struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"uniqueIndex"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Email     bool      `json:"email"`
	SMS       bool      `json:"sms"`
	UpdatedAt time.Time `json:"updated_at"`
}
type TicketReply struct {
	ID         uint64    `json:"id" gorm:"primaryKey"`
	FeedbackID string    `json:"-" gorm:"index"`
	Staff      bool      `json:"staff"`
	AuthorID   string    `json:"-"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
}
