package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// AppVersionRepository App 版本策略仓储接口
type AppVersionRepository interface {
	List(ctx context.Context) ([]*model.AppVersionPolicy, error)
	GetByPlatform(ctx context.Context, platform string) (*model.AppVersionPolicy, error)
	Create(ctx context.Context, policy *model.AppVersionPolicy) error
	Update(ctx context.Context, policy *model.AppVersionPolicy) error
}

type appVersionRepository struct {
	db *gorm.DB
}

// NewAppVersionRepository 创建 App 版本策略仓储
func NewAppVersionRepository(db *gorm.DB) AppVersionRepository {
	return &appVersionRepository{db: db}
}

func (r *appVersionRepository) List(ctx context.Context) ([]*model.AppVersionPolicy, error) {
	var list []*model.AppVersionPolicy
	err := r.db.WithContext(ctx).
		Order("CASE platform WHEN 'ios' THEN 0 WHEN 'android' THEN 1 WHEN 'harmonyos' THEN 2 ELSE 3 END").
		Find(&list).Error
	return list, err
}

func (r *appVersionRepository) GetByPlatform(ctx context.Context, platform string) (*model.AppVersionPolicy, error) {
	var policy model.AppVersionPolicy
	err := r.db.WithContext(ctx).Where("platform = ?", platform).First(&policy).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &policy, nil
}

func (r *appVersionRepository) Create(ctx context.Context, policy *model.AppVersionPolicy) error {
	return r.db.WithContext(ctx).Create(policy).Error
}

func (r *appVersionRepository) Update(ctx context.Context, policy *model.AppVersionPolicy) error {
	return r.db.WithContext(ctx).Save(policy).Error
}
