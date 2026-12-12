package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// VerifyCodeRepository 手机验证码仓储
type VerifyCodeRepository interface {
	Create(ctx context.Context, code *model.VerifyCode) error
	Delete(ctx context.Context, id uint) error
	Latest(ctx context.Context, phone, scene string) (*model.VerifyCode, error)
	LastCreated(ctx context.Context, phone, scene string) (*model.VerifyCode, error)
	CountSince(ctx context.Context, phone string, since time.Time) (int64, error)
	MarkUsed(ctx context.Context, id uint) error
	IncreaseAttempts(ctx context.Context, id uint) error
}

type verifyCodeRepository struct {
	db *gorm.DB
}

// NewVerifyCodeRepository 创建手机验证码仓储
func NewVerifyCodeRepository(db *gorm.DB) VerifyCodeRepository {
	return &verifyCodeRepository{db: db}
}

func (r *verifyCodeRepository) Create(ctx context.Context, code *model.VerifyCode) error {
	return r.db.WithContext(ctx).Create(code).Error
}

func (r *verifyCodeRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.VerifyCode{}, id).Error
}

func (r *verifyCodeRepository) Latest(ctx context.Context, phone, scene string) (*model.VerifyCode, error) {
	var code model.VerifyCode
	err := r.db.WithContext(ctx).
		Where("phone = ? AND scene = ? AND used = ?", phone, scene, false).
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

func (r *verifyCodeRepository) LastCreated(ctx context.Context, phone, scene string) (*model.VerifyCode, error) {
	var code model.VerifyCode
	err := r.db.WithContext(ctx).
		Where("phone = ? AND scene = ?", phone, scene).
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

func (r *verifyCodeRepository) CountSince(ctx context.Context, phone string, since time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.VerifyCode{}).
		Where("phone = ? AND created_at >= ?", phone, since).
		Count(&count).Error
	return count, err
}

func (r *verifyCodeRepository) MarkUsed(ctx context.Context, id uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&model.VerifyCode{}).
		Where("id = ?", id).
		Updates(map[string]any{"used": true, "used_at": &now}).Error
}

func (r *verifyCodeRepository) IncreaseAttempts(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).
		Model(&model.VerifyCode{}).
		Where("id = ?", id).
		UpdateColumn("attempts", gorm.Expr("attempts + 1")).Error
}
