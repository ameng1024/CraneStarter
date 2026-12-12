package model

import (
	"time"

	"gorm.io/gorm"
)

// 文章状态
const (
	ArticleStatusDraft     = "draft"
	ArticleStatusPublished = "published"
)

// ArticleCategory 文章分类
type ArticleCategory struct {
	ID          string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Name        string         `json:"name" gorm:"uniqueIndex:idx_active_article_category,where:deleted_at IS NULL;type:varchar(50);not null"`
	Description string         `json:"description" gorm:"type:varchar(255);not null;default:''"`
	Sort        int            `json:"sort" gorm:"not null;default:0"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName 指定表名
func (ArticleCategory) TableName() string {
	return "article_categories"
}

// Article 文章
type Article struct {
	ID          string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Title       string         `json:"title" gorm:"type:varchar(200);not null"`
	CategoryID  string         `json:"category_id" gorm:"type:varchar(36);not null;index"`
	Summary     string         `json:"summary" gorm:"type:varchar(500);not null;default:''"`
	Content     string         `json:"content" gorm:"type:text;not null;default:''"`
	Cover       string         `json:"cover" gorm:"type:varchar(500);not null;default:''"`
	Status      string         `json:"status" gorm:"type:varchar(20);not null;default:'draft';index"`
	AuthorID    string         `json:"author_id" gorm:"type:varchar(36);not null;index"`
	AuthorName  string         `json:"author_name" gorm:"type:varchar(50);not null;default:''"`
	Views       int            `json:"views" gorm:"not null;default:0"`
	PublishedAt *time.Time     `json:"published_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName 指定表名
func (Article) TableName() string {
	return "articles"
}
