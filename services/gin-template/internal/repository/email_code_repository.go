package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// EmailCodeRepository 邮箱验证码仓储
type EmailCodeRepository interface {
	Create(ctx context.Context, code *model.EmailVerifyCode) error
	Latest(ctx context.Context, email, scene string) (*model.EmailVerifyCode, error)
	CountSince(ctx context.Context, email string, since time.Time) (int64, error)
	MarkUsed(ctx context.Context, id uint) error
	IncreaseAttempts(ctx context.Context, id uint) error
	BindAccountEmail(ctx context.Context, codeID uint, userID, email string, maxAttempts int) (bool, error)
}

type emailCodeRepository struct {
	db *gorm.DB
}

// NewEmailCodeRepository 创建邮箱验证码仓储
func NewEmailCodeRepository(db *gorm.DB) EmailCodeRepository {
	return &emailCodeRepository{db: db}
}

func (r *emailCodeRepository) Create(ctx context.Context, code *model.EmailVerifyCode) error {
	return r.db.WithContext(ctx).Create(code).Error
}

func (r *emailCodeRepository) Latest(ctx context.Context, email, scene string) (*model.EmailVerifyCode, error) {
	var code model.EmailVerifyCode
	err := r.db.WithContext(ctx).
		Where("email = ? AND scene = ? AND used = ?", email, scene, false).
		Order("id DESC").
		First(&code).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &code, nil
}

func (r *emailCodeRepository) CountSince(ctx context.Context, email string, since time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.EmailVerifyCode{}).
		Where("email = ? AND created_at >= ?", email, since).
		Count(&count).Error
	return count, err
}

func (r *emailCodeRepository) MarkUsed(ctx context.Context, id uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&model.EmailVerifyCode{}).
		Where("id = ?", id).
		Updates(map[string]any{"used": true, "used_at": &now}).Error
}

func (r *emailCodeRepository) IncreaseAttempts(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).
		Model(&model.EmailVerifyCode{}).
		Where("id = ?", id).
		UpdateColumn("attempts", gorm.Expr("attempts + 1")).Error
}

func (r *emailCodeRepository) BindAccountEmail(ctx context.Context, codeID uint, userID, email string, maxAttempts int) (bool, error) {
	now := time.Now()
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		code := tx.Model(&model.EmailVerifyCode{}).
			Where("id = ? AND used = ? AND expires_at > ? AND attempts < ?", codeID, false, now, maxAttempts).
			Updates(map[string]any{"used": true, "used_at": now})
		if code.Error != nil {
			return code.Error
		}
		if code.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		user := tx.Model(&model.User{}).
			Where("id = ? AND email = ? AND disabled = ?", userID, "", false).
			Update("email", email)
		if user.Error != nil {
			return user.Error
		}
		if user.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
	if err == gorm.ErrRecordNotFound {
		return false, nil
	}
	return err == nil, err
}
