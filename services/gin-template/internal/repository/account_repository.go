package repository

import (
	"context"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// AccountRepository 账户中心仓储接口
type AccountRepository interface {
	ListBindings(ctx context.Context, userID string) ([]*model.UserBinding, error)
	GetBinding(ctx context.Context, userID, provider string) (*model.UserBinding, error)
	GetBindingByAccount(ctx context.Context, provider, account string) (*model.UserBinding, error)
	// GetBindingByOpenID / GetBindingByUnionID 按第三方身份反查绑定，第三方登录靠它们找到账号。
	// 没有记录时返回 (nil, nil)。
	GetBindingByOpenID(ctx context.Context, provider, openID string) (*model.UserBinding, error)
	GetBindingByUnionID(ctx context.Context, provider, unionID string) (*model.UserBinding, error)
	SaveBinding(ctx context.Context, binding *model.UserBinding) error
	DeleteBinding(ctx context.Context, userID, provider string) error

	ListNotifications(ctx context.Context, userID string) ([]*model.UserNotificationSetting, error)
	SaveNotification(ctx context.Context, item *model.UserNotificationSetting) error
}

type accountRepository struct {
	db *gorm.DB
}

// NewAccountRepository 创建账户中心仓储实例
func NewAccountRepository(db *gorm.DB) AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) ListBindings(ctx context.Context, userID string) ([]*model.UserBinding, error) {
	var bindings []*model.UserBinding
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&bindings).Error
	return bindings, err
}

func (r *accountRepository) GetBinding(ctx context.Context, userID, provider string) (*model.UserBinding, error) {
	var binding model.UserBinding
	err := r.db.WithContext(ctx).Where("user_id = ? AND provider = ?", userID, provider).First(&binding).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &binding, nil
}

func (r *accountRepository) GetBindingByAccount(ctx context.Context, provider, account string) (*model.UserBinding, error) {
	var binding model.UserBinding
	err := r.db.WithContext(ctx).
		Where("provider = ? AND account = ?", provider, account).
		First(&binding).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &binding, nil
}

func (r *accountRepository) GetBindingByOpenID(ctx context.Context, provider, openID string) (*model.UserBinding, error) {
	return r.getFirstBinding(ctx, "provider = ? AND open_id = ?", provider, openID)
}

func (r *accountRepository) GetBindingByUnionID(ctx context.Context, provider, unionID string) (*model.UserBinding, error) {
	return r.getFirstBinding(ctx, "provider = ? AND union_id = ?", provider, unionID)
}

// getFirstBinding 按条件取一条绑定；查不到返回 (nil, nil)，调用方不用再判 ErrRecordNotFound。
func (r *accountRepository) getFirstBinding(ctx context.Context, query string, args ...any) (*model.UserBinding, error) {
	var binding model.UserBinding
	err := r.db.WithContext(ctx).Where(query, args...).Order("bound_at ASC").First(&binding).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &binding, nil
}

func (r *accountRepository) SaveBinding(ctx context.Context, binding *model.UserBinding) error {
	return r.db.WithContext(ctx).Save(binding).Error
}

func (r *accountRepository) DeleteBinding(ctx context.Context, userID, provider string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND provider = ?", userID, provider).
		Delete(&model.UserBinding{}).Error
}

func (r *accountRepository) ListNotifications(ctx context.Context, userID string) ([]*model.UserNotificationSetting, error) {
	var items []*model.UserNotificationSetting
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&items).Error
	return items, err
}

func (r *accountRepository) SaveNotification(ctx context.Context, item *model.UserNotificationSetting) error {
	var existing model.UserNotificationSetting
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND key = ?", item.UserID, item.Key).
		First(&existing).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		return r.db.WithContext(ctx).Create(item).Error
	}
	existing.Enabled = item.Enabled
	return r.db.WithContext(ctx).Save(&existing).Error
}
