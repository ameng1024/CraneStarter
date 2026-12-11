package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// RoleRepository 角色与权限点仓储
type RoleRepository interface {
	List(ctx context.Context) ([]*model.Role, error)
	GetByID(ctx context.Context, id string) (*model.Role, error)
	GetByCode(ctx context.Context, code string) (*model.Role, error)
	Create(ctx context.Context, role *model.Role) error
	Update(ctx context.Context, role *model.Role) error
	Delete(ctx context.Context, id string) error

	Permissions(ctx context.Context, roleCode string) ([]string, error)
	ReplacePermissions(ctx context.Context, roleCode string, permissions []string) error
	MemberCounts(ctx context.Context) (map[string]int64, error)
	CountMembers(ctx context.Context, roleCode string) (int64, error)
}

type roleRepository struct {
	db *gorm.DB
}

// NewRoleRepository 创建角色仓储实例
func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) List(ctx context.Context) ([]*model.Role, error) {
	var roles []*model.Role
	err := r.db.WithContext(ctx).Order("is_system DESC").Order("created_at ASC").Find(&roles).Error
	return roles, err
}

func (r *roleRepository) GetByID(ctx context.Context, id string) (*model.Role, error) {
	var role model.Role
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetByCode(ctx context.Context, code string) (*model.Role, error) {
	var role model.Role
	if err := r.db.WithContext(ctx).Where("code = ?", code).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) Create(ctx context.Context, role *model.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *roleRepository) Update(ctx context.Context, role *model.Role) error {
	return r.db.WithContext(ctx).Model(role).
		Select("code", "name", "description", "updated_at").
		Updates(role).Error
}

func (r *roleRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var role model.Role
		if err := tx.Where("id = ?", id).First(&role).Error; err != nil {
			return err
		}
		if err := tx.Where("role_code = ?", role.Code).Delete(&model.RolePermission{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Role{}, "id = ?", id).Error
	})
}

func (r *roleRepository) Permissions(ctx context.Context, roleCode string) ([]string, error) {
	var rows []model.RolePermission
	if err := r.db.WithContext(ctx).Where("role_code = ?", roleCode).Find(&rows).Error; err != nil {
		return nil, err
	}
	permissions := make([]string, len(rows))
	for i, row := range rows {
		permissions[i] = row.Permission
	}
	return permissions, nil
}

func (r *roleRepository) ReplacePermissions(ctx context.Context, roleCode string, permissions []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_code = ?", roleCode).Delete(&model.RolePermission{}).Error; err != nil {
			return err
		}
		if len(permissions) == 0 {
			return nil
		}
		rows := make([]model.RolePermission, 0, len(permissions))
		for _, permission := range permissions {
			rows = append(rows, model.RolePermission{RoleCode: roleCode, Permission: permission})
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error
	})
}

func (r *roleRepository) MemberCounts(ctx context.Context) (map[string]int64, error) {
	type row struct {
		Role  string
		Count int64
	}
	var rows []row
	if err := r.db.WithContext(ctx).Model(&model.User{}).
		Select("role, count(*) as count").
		Group("role").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := make(map[string]int64, len(rows))
	for _, item := range rows {
		counts[item.Role] = item.Count
	}
	return counts, nil
}

func (r *roleRepository) CountMembers(ctx context.Context, roleCode string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.User{}).Where("role = ?", roleCode).Count(&count).Error
	return count, err
}
