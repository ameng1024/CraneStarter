package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// SiteAssetFilter 站点素材筛选条件
type SiteAssetFilter struct {
	Position string
	Type     string
	Keyword  string
	Status   string
}

// SiteAssetRepository 站点素材仓储接口
type SiteAssetRepository interface {
	List(ctx context.Context, filter SiteAssetFilter, offset, limit int) ([]*model.SiteAsset, error)
	Count(ctx context.Context, filter SiteAssetFilter) (int64, error)
	CountByType(ctx context.Context, position string) (map[string]int64, error)
	Get(ctx context.Context, id string) (*model.SiteAsset, error)
	ListEnabled(ctx context.Context, position string) ([]*model.SiteAsset, error)
	Create(ctx context.Context, asset *model.SiteAsset) error
	Update(ctx context.Context, asset *model.SiteAsset) error
	Delete(ctx context.Context, id string) error
}

type siteAssetRepository struct {
	db *gorm.DB
}

// NewSiteAssetRepository 创建站点素材仓储实例
func NewSiteAssetRepository(db *gorm.DB) SiteAssetRepository {
	return &siteAssetRepository{db: db}
}

func (r *siteAssetRepository) query(ctx context.Context, filter SiteAssetFilter) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&model.SiteAsset{})
	if filter.Position != "" {
		query = query.Where("position = ?", filter.Position)
	}
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("title ILIKE ?", like)
	}
	return query
}

func (r *siteAssetRepository) List(ctx context.Context, filter SiteAssetFilter, offset, limit int) ([]*model.SiteAsset, error) {
	var list []*model.SiteAsset
	err := r.query(ctx, filter).
		Order("sort ASC").
		Order("created_at ASC").
		Offset(offset).
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *siteAssetRepository) Count(ctx context.Context, filter SiteAssetFilter) (int64, error) {
	var count int64
	err := r.query(ctx, filter).Count(&count).Error
	return count, err
}

func (r *siteAssetRepository) CountByType(ctx context.Context, position string) (map[string]int64, error) {
	type row struct {
		Type  string
		Count int64
	}
	var rows []row
	query := r.db.WithContext(ctx).Model(&model.SiteAsset{}).
		Select("type, count(*) as count").
		Group("type")
	if position != "" {
		query = query.Where("position = ?", position)
	}
	if err := query.Scan(&rows).Error; err != nil {
		return nil, err
	}
	result := make(map[string]int64, len(rows))
	for _, item := range rows {
		result[item.Type] = item.Count
	}
	return result, nil
}

func (r *siteAssetRepository) Get(ctx context.Context, id string) (*model.SiteAsset, error) {
	var asset model.SiteAsset
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&asset).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &asset, nil
}

func (r *siteAssetRepository) ListEnabled(ctx context.Context, position string) ([]*model.SiteAsset, error) {
	var list []*model.SiteAsset
	err := r.db.WithContext(ctx).
		Where("position = ? AND status = ?", position, model.SiteAssetStatusEnabled).
		Order("sort ASC").
		Order("created_at ASC").
		Find(&list).Error
	return list, err
}

func (r *siteAssetRepository) Create(ctx context.Context, asset *model.SiteAsset) error {
	return r.db.WithContext(ctx).Create(asset).Error
}

func (r *siteAssetRepository) Update(ctx context.Context, asset *model.SiteAsset) error {
	return r.db.WithContext(ctx).Save(asset).Error
}

func (r *siteAssetRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.SiteAsset{}, "id = ?", id).Error
}
