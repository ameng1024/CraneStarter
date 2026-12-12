package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// AccountRepository 账户中心仓储接口
type AccountRepository interface {
	DeleteAccount(ctx context.Context, user *model.User) error
	ListBindings(ctx context.Context, userID string) ([]*model.UserBinding, error)
	GetBinding(ctx context.Context, userID, provider string) (*model.UserBinding, error)
	GetBindingByAccount(ctx context.Context, provider, account string) (*model.UserBinding, error)
	// GetBindingByOpenID / GetBindingByUnionID 按第三方身份反查绑定，第三方登录靠它们找到账号。
	// 没有记录时返回 (nil, nil)。
	GetBindingByOpenID(ctx context.Context, provider, openID string) (*model.UserBinding, error)
	GetBindingByUnionID(ctx context.Context, provider, unionID string) (*model.UserBinding, error)
	SaveBinding(ctx context.Context, binding *model.UserBinding) error
	CreateOAuthBinding(ctx context.Context, binding *model.UserBinding) error
	DeleteBinding(ctx context.Context, userID, provider string) error

	ListNotifications(ctx context.Context, userID string) ([]*model.UserNotificationSetting, error)
	SaveNotifications(ctx context.Context, items []model.UserNotificationSetting) error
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

func (r *accountRepository) CreateOAuthBinding(ctx context.Context, binding *model.UserBinding) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND disabled = ? AND phone <> ?", binding.UserID, false, "").
			First(&user).Error; err != nil {
			return err
		}
		return tx.Create(binding).Error
	})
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

func (r *accountRepository) SaveNotifications(ctx context.Context, items []model.UserNotificationSetting) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"enabled", "updated_at"}),
	}).Create(&items).Error
}

// DeleteAccount releases the login identifiers and removes bindings in the same transaction as deletion.
func (r *accountRepository) DeleteAccount(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return deleteUserData(tx.Where("username = ? AND password = ? AND role <> ?", user.Username, user.Password, model.RoleSystem), user.ID)
	})
}

func deleteUserData(tx *gorm.DB, id string) error {
	updated := tx.Session(&gorm.Session{}).Model(&model.User{}).Where("id = ?", id).Updates(map[string]any{
		"username":          "deleted_" + id,
		"email":             "deleted-" + id + "@deleted.local",
		"phone":             "",
		"nickname":          "已注销用户",
		"password":          "",
		"password_strength": "",
	})
	if updated.Error != nil {
		return updated.Error
	}
	if updated.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	db := tx.Session(&gorm.Session{NewDB: true})
	if err := db.Where("user_id = ?", id).Delete(&model.UserBinding{}).Error; err != nil {
		return err
	}
	result := db.Delete(&model.User{}, "id = ?", id)
	if result.Error == nil && result.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}
