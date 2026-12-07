package model

import "time"

// App 平台
const (
	AppPlatformIOS     = "ios"
	AppPlatformAndroid = "android"
	AppPlatformHarmony = "harmonyos"
)

// AppVersionPolicy App 版本与强制更新策略
type AppVersionPolicy struct {
	ID            string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Platform      string    `json:"platform" gorm:"type:varchar(16);not null;uniqueIndex"`
	MinVersion    string    `json:"min_version" gorm:"type:varchar(32);not null"`
	LatestVersion string    `json:"latest_version" gorm:"type:varchar(32);not null;default:''"`
	DownloadURL   string    `json:"download_url" gorm:"type:varchar(500);not null;default:''"`
	ReleaseNote   string    `json:"release_note" gorm:"type:varchar(500);not null;default:''"`
	Enabled       bool      `json:"enabled" gorm:"not null;default:false"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName 指定表名
func (AppVersionPolicy) TableName() string {
	return "app_version_policies"
}
