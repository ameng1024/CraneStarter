package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// MediaFilter 媒体素材筛选条件
type MediaFilter struct {
	Kind    string
	Scope   string
	Keyword string
	Offset  int
	Limit   int
}

// MediaRepository 媒体素材仓储
type MediaRepository interface {
	Create(ctx context.Context, asset *model.MediaAsset) error
	List(ctx context.Context, filter MediaFilter) ([]*model.MediaAsset, error)
	Count(ctx context.Context, filter MediaFilter) (int64, error)
	Get(ctx context.Context, id string) (*model.MediaAsset, error)
	Delete(ctx context.Context, id string) error
	KindCounts(ctx context.Context) (map[string]int64, error)
	TotalSize(ctx context.Context) (int64, error)
	CountSince(ctx context.Context, since time.Time) (int64, error)
}

type mediaRepository struct {
	db *gorm.DB
}

// NewMediaRepository 创建媒体素材仓储实例
func NewMediaRepository(db *gorm.DB) MediaRepository {
	return &mediaRepository{db: db}
}

func (r *mediaRepository) Create(ctx context.Context, asset *model.MediaAsset) error {
	return r.db.WithContext(ctx).Create(asset).Error
}

func (r *mediaRepository) query(ctx context.Context, filter MediaFilter) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&model.MediaAsset{})
	if filter.Kind != "" {
		query = query.Where("kind = ?", filter.Kind)
	}
	if filter.Scope != "" {
		query = query.Where("scope = ?", filter.Scope)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name ILIKE ? OR key ILIKE ?", like, like)
	}
	return query
}

func (r *mediaRepository) List(ctx context.Context, filter MediaFilter) ([]*model.MediaAsset, error) {
	var assets []*model.MediaAsset
	err := r.query(ctx, filter).
		Order("created_at DESC").
		Offset(filter.Offset).
		Limit(filter.Limit).
		Find(&assets).Error
	return assets, err
}

func (r *mediaRepository) Count(ctx context.Context, filter MediaFilter) (int64, error) {
	var count int64
	err := r.query(ctx, filter).Count(&count).Error
	return count, err
}

func (r *mediaRepository) Get(ctx context.Context, id string) (*model.MediaAsset, error) {
	var asset model.MediaAsset
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&asset).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &asset, nil
}

func (r *mediaRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.MediaAsset{}, "id = ?", id).Error
}

func (r *mediaRepository) KindCounts(ctx context.Context) (map[string]int64, error) {
	type row struct {
		Kind  string
		Count int64
	}
	var rows []row
	if err := r.db.WithContext(ctx).Model(&model.MediaAsset{}).
		Select("kind, count(*) as count").
		Group("kind").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := make(map[string]int64, len(rows))
	for _, item := range rows {
		counts[item.Kind] = item.Count
	}
	return counts, nil
}

func (r *mediaRepository) TotalSize(ctx context.Context) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&model.MediaAsset{}).Select("COALESCE(SUM(size), 0)").Scan(&total).Error
	return total, err
}

func (r *mediaRepository) CountSince(ctx context.Context, since time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.MediaAsset{}).Where("created_at >= ?", since).Count(&count).Error
	return count, err
}
