package model

import "time"

// Message is immutable after publication. Its ID also deduplicates publish requests.
type Message struct {
	ID        string    `json:"id" gorm:"type:varchar(36);primaryKey"`
	Kind      string    `json:"kind" gorm:"type:varchar(20);not null"`
	Audience  string    `json:"audience" gorm:"type:varchar(20);not null"`
	Title     string    `json:"title" gorm:"type:varchar(120);not null"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	TicketID  string    `json:"ticket_id,omitempty" gorm:"type:varchar(36)"`
	CreatedBy string    `json:"created_by" gorm:"type:varchar(36);not null"`
	CreatedAt time.Time `json:"created_at" gorm:"index;not null"`
}

type MessageReceipt struct {
	MessageID string     `gorm:"type:varchar(36);primaryKey"`
	UserID    string     `gorm:"type:varchar(36);primaryKey;index:idx_message_inbox"`
	ReadAt    *time.Time `gorm:"index:idx_message_inbox"`
}

type MessageDelivery struct {
	Reason       string `gorm:"type:varchar(120)"`
	Verification string `gorm:"type:varchar(20);default:'';not null"`
	VerifiedAt   *time.Time
	VerifiedBy   string    `json:"-"`
	ProviderID   string    `gorm:"type:varchar(255)" json:"-"`
	MessageID    string    `gorm:"type:varchar(36);primaryKey"`
	UserID       string    `gorm:"type:varchar(36);primaryKey"`
	Channel      string    `gorm:"type:varchar(12);primaryKey"`
	Status       string    `gorm:"type:varchar(12);not null;index:idx_message_delivery_queue"`
	CreatedAt    time.Time `gorm:"not null;index:idx_message_delivery_queue"`
	UpdatedAt    time.Time `gorm:"not null"`
}
