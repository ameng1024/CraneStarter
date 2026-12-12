package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// UserRepository 用户仓储接口
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id string) (*model.User, error)
	GetByIDs(ctx context.Context, ids []string) ([]*model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByPhone(ctx context.Context, phone string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	UpdateFields(ctx context.Context, user *model.User, fields ...string) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, offset, limit int) ([]*model.User, error)
	Search(ctx context.Context, q ListFilter) ([]*model.User, error)
	CountSearch(ctx context.Context, q ListFilter) (int64, error)
	CountByRole(ctx context.Context, role string) (int64, error)
}

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository 创建用户仓储实例
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByIDs(ctx context.Context, ids []string) ([]*model.User, error) {
	if len(ids) == 0 {
		return []*model.User{}, nil
	}
	var users []*model.User
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&users).Error
	return users, err
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByPhone(ctx context.Context, phone string) (*model.User, error) {
	if strings.TrimSpace(phone) == "" {
		return nil, nil
	}
	var user model.User
	err := r.db.WithContext(ctx).Where("phone = ?", phone).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// UpdateFields writes only server-selected columns. Never upsert a row deleted during a request.
func (r *userRepository) UpdateFields(ctx context.Context, user *model.User, fields ...string) error {
	if len(fields) == 0 {
		return nil
	}
	result := r.db.WithContext(ctx).Model(user).Select(fields).Updates(user)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *userRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return deleteUserData(tx, id) })
}

func (r *userRepository) List(ctx context.Context, offset, limit int) ([]*model.User, error) {
	var users []*model.User
	err := r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&users).Error
	return users, err
}

// ListFilter 用户列表查询条件
type ListFilter struct {
	Keyword string
	Role    string
	Sort    string
	Order   string
	Offset  int
	Limit   int
}

// Search 按条件查用户列表（关键词 / 角色 / 排序）
func (r *userRepository) Search(ctx context.Context, q ListFilter) ([]*model.User, error) {
	var users []*model.User
	err := r.filterQuery(ctx, q).
		Order(orderClause(q.Sort, q.Order)).
		Offset(q.Offset).
		Limit(q.Limit).
		Find(&users).Error
	return users, err
}

func (r *userRepository) CountSearch(ctx context.Context, q ListFilter) (int64, error) {
	var count int64
	err := r.filterQuery(ctx, q).Model(&model.User{}).Count(&count).Error
	return count, err
}

// orderClause 白名单排序，避免把前端传值直接拼进 SQL
func orderClause(sort, order string) string {
	column := "created_at"
	switch sort {
	case "last_login_at":
		column = "last_login_at"
	case "username":
		column = "username"
	}
	direction := "DESC"
	if order == "asc" {
		direction = "ASC"
	}
	if sort == "last_login_at" {
		// 从未登录的排在最后，避免 NULL 抢占最前面
		return "last_login_at " + direction + " NULLS LAST"
	}
	return column + " " + direction
}

func (r *userRepository) CountByRole(ctx context.Context, role string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.User{}).Where("role = ?", role).Count(&count).Error
	return count, err
}

func (r *userRepository) filterQuery(ctx context.Context, q ListFilter) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&model.User{})
	if role := strings.TrimSpace(q.Role); role != "" {
		query = query.Where("role = ?", role)
	}
	keyword := strings.TrimSpace(q.Keyword)
	if keyword == "" {
		return query
	}
	like := "%" + keyword + "%"
	return query.Where("username ILIKE ? OR nickname ILIKE ? OR email ILIKE ?", like, like, like)
}
