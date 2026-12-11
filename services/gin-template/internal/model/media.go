package model

import (
	"time"

	"gorm.io/gorm"
)

// 媒体类型
const (
	MediaKindImage = "image"
	MediaKindVideo = "video"
	MediaKindFile  = "file"
)

// MediaAsset 媒体素材库。上传成功后自动落一条记录，后台可按类型/关键词检索、删除。
type MediaAsset struct {
	ID           string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Name         string         `json:"name" gorm:"type:varchar(255);not null"`
	URL          string         `json:"url" gorm:"type:varchar(500);not null"`
	Key          string         `json:"key" gorm:"type:varchar(255);not null;default:''"`
	Mime         string         `json:"mime" gorm:"type:varchar(100);not null;default:''"`
	Size         int64          `json:"size" gorm:"not null;default:0"`
	Kind         string         `json:"kind" gorm:"type:varchar(16);not null;default:'image';index"`
	Scope        string         `json:"scope" gorm:"type:varchar(32);not null;default:'';index"`
	UploaderID   string         `json:"uploader_id" gorm:"type:varchar(36);not null;default:'';index"`
	UploaderName string         `json:"uploader_name" gorm:"type:varchar(50);not null;default:''"`
	CreatedAt    time.Time      `json:"created_at" gorm:"index"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName 指定表名
func (MediaAsset) TableName() string {
	return "media_assets"
}
