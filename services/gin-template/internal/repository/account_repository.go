package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// AccountRepository 账户中心仓储接口
type AccountRepository interface {
	ListBindings(ctx context.Context, userID string) ([]*model.UserBinding, error)
	GetBinding(ctx context.Context, userID, provider string) (*model.UserBinding, error)
	GetBindingByAccount(ctx context.Context, provider, account string) (*model.UserBinding, error)
	SaveBinding(ctx context.Context, binding *model.UserBinding) error
	DeleteBinding(ctx context.Context, userID, provider string) error

	ListNotifications(ctx context.Context, userID string) ([]*model.UserNotificationSetting, error)
	SaveNotification(ctx context.Context, item *model.UserNotificationSetting) error

	CreateVerifyCode(ctx context.Context, code *model.VerifyCode) error
	GetValidVerifyCode(ctx context.Context, phone, scene, code string) (*model.VerifyCode, error)
	MarkVerifyCodeUsed(ctx context.Context, id uint) error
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

func (r *accountRepository) CreateVerifyCode(ctx context.Context, code *model.VerifyCode) error {
	return r.db.WithContext(ctx).Create(code).Error
}

func (r *accountRepository) GetValidVerifyCode(ctx context.Context, phone, scene, code string) (*model.VerifyCode, error) {
	var item model.VerifyCode
	err := r.db.WithContext(ctx).
		Where("phone = ? AND scene = ? AND code = ? AND used = ? AND expires_at > ?", phone, scene, code, false, time.Now()).
		Order("id DESC").
		First(&item).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *accountRepository) MarkVerifyCodeUsed(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).
		Model(&model.VerifyCode{}).
		Where("id = ?", id).
		Update("used", true).Error
}
