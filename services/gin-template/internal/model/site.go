package model

import (
	"time"

	"gorm.io/gorm"
)

// 站点素材类型
const (
	SiteAssetTypeBanner = "banner"
	SiteAssetTypeUG     = "ug"
)

// 站点素材状态
const (
	SiteAssetStatusEnabled  = "enabled"
	SiteAssetStatusDisabled = "disabled"
)

// 站点素材跳转类型
const (
	SiteLinkTypeNone = "none"
	SiteLinkTypeURL  = "url"
	SiteLinkTypeApp  = "app"
)

// SiteAsset 站点运营素材（Banner / UG 横向通栏图）
type SiteAsset struct {
	ID          string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Position    string         `json:"position" gorm:"type:varchar(64);not null;index"`
	Type        string         `json:"type" gorm:"type:varchar(16);not null;index"`
	Title       string         `json:"title" gorm:"type:varchar(100);not null"`
	Description string         `json:"description" gorm:"type:varchar(255);not null;default:''"`
	Image       string         `json:"image" gorm:"type:varchar(500);not null"`
	Images      []string       `json:"images" gorm:"type:jsonb;serializer:json"`
	LinkType    string         `json:"link_type" gorm:"type:varchar(16);not null;default:'none'"`
	Link        string         `json:"link" gorm:"type:varchar(500);not null;default:''"`
	Sort        int            `json:"sort" gorm:"not null;default:0"`
	Status      string         `json:"status" gorm:"type:varchar(16);not null;default:'enabled';index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName 指定表名
func (SiteAsset) TableName() string {
	return "site_assets"
}
