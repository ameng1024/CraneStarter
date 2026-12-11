package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// AuditFilter 审计日志筛选条件
type AuditFilter struct {
	Module   string
	Action   string
	Actor    string
	Keyword  string
	StartAt  *time.Time
	EndAt    *time.Time
	Offset   int
	Limit    int
}

// AuditRepository 审计日志仓储
type AuditRepository interface {
	Create(ctx context.Context, log *model.AuditLog) error
	List(ctx context.Context, filter AuditFilter) ([]*model.AuditLog, error)
	Count(ctx context.Context, filter AuditFilter) (int64, error)
	Modules(ctx context.Context) ([]string, error)
}

type auditRepository struct {
	db *gorm.DB
}

// NewAuditRepository 创建审计仓储实例
func NewAuditRepository(db *gorm.DB) AuditRepository {
	return &auditRepository{db: db}
}

func (r *auditRepository) Create(ctx context.Context, log *model.AuditLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *auditRepository) query(ctx context.Context, filter AuditFilter) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&model.AuditLog{})
	if module := strings.TrimSpace(filter.Module); module != "" {
		query = query.Where("module = ?", module)
	}
	if action := strings.TrimSpace(filter.Action); action != "" {
		query = query.Where("action = ?", action)
	}
	if actor := strings.TrimSpace(filter.Actor); actor != "" {
		query = query.Where("actor_name ILIKE ? OR actor_id = ?", "%"+actor+"%", actor)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("path ILIKE ? OR body ILIKE ?", like, like)
	}
	if filter.StartAt != nil {
		query = query.Where("created_at >= ?", *filter.StartAt)
	}
	if filter.EndAt != nil {
		query = query.Where("created_at <= ?", *filter.EndAt)
	}
	return query
}

func (r *auditRepository) List(ctx context.Context, filter AuditFilter) ([]*model.AuditLog, error) {
	var logs []*model.AuditLog
	err := r.query(ctx, filter).
		Order("created_at DESC").
		Offset(filter.Offset).
		Limit(filter.Limit).
		Find(&logs).Error
	return logs, err
}

func (r *auditRepository) Count(ctx context.Context, filter AuditFilter) (int64, error) {
	var count int64
	err := r.query(ctx, filter).Count(&count).Error
	return count, err
}

func (r *auditRepository) Modules(ctx context.Context) ([]string, error) {
	var modules []string
	err := r.db.WithContext(ctx).Model(&model.AuditLog{}).
		Distinct().
		Order("module ASC").
		Pluck("module", &modules).Error
	return modules, err
}
