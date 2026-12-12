package model

import "time"

// RevokedSession stores only a session identifier, never the bearer credential.
type RevokedSession struct {
	ID        string    `gorm:"primaryKey;size:80"`
	ExpiresAt time.Time `gorm:"not null;index"`
}
