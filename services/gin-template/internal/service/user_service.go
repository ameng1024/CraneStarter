package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/d60-Lab/gin-template/internal/dto"
	"github.com/d60-Lab/gin-template/internal/model"
	"github.com/d60-Lab/gin-template/internal/repository"
	"github.com/d60-Lab/gin-template/pkg/config"
	"github.com/d60-Lab/gin-template/pkg/jwt"
	"github.com/d60-Lab/gin-template/pkg/validator"
)

var (
	ErrUserExists       = errors.New("user already exists")
	ErrUsernameInvalid  = errors.New("invalid username")
	ErrUserNotFound     = errors.New("user not found")
	ErrInvalidPassword  = errors.New("invalid password")
	ErrNotSystemAccount = errors.New("system account required")
	ErrLastAdmin        = errors.New("last admin account")
	ErrInvalidPhone     = errors.New("invalid phone number")
)

// UserService 用户服务接口
type UserService interface {
	Create(ctx context.Context, req *dto.CreateUserRequest) (*dto.UserResponse, error)
	GetByID(ctx context.Context, id string) (*dto.UserResponse, error)
	Update(ctx context.Context, id string, req *dto.UpdateUserRequest) (*dto.UserResponse, error)
	Delete(ctx context.Context, id string) error
	Login(ctx context.Context, req *dto.LoginRequest, ip string) (*dto.LoginResponse, error)
	List(ctx context.Context, page, pageSize int, keyword string) (*dto.UserListResponse, error)
}

type userService struct {
	userRepo repository.UserRepository
	cfg      *config.Config
}

// NewUserService 创建用户服务实例
func NewUserService(userRepo repository.UserRepository, cfg *config.Config) UserService {
	return &userService{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

func (s *userService) Create(ctx context.Context, req *dto.CreateUserRequest) (*dto.UserResponse, error) {
	// 检查用户名是否已存在
	existingUser, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, ErrUserExists
	}

	// 检查邮箱是否已存在
	existingUser, err = s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, ErrUserExists
	}

	// 密码强度与官网注册保持一致：8–64 位且同时含字母和数字
	if !isStrongPassword(req.Password) {
		return nil, ErrWeakPassword
	}

	// 加密密码
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// 创建用户
	role := req.Role
	if role == "" {
		role = model.RoleUser
	}

	user := &model.User{
		ID:       uuid.New().String(),
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword, // pragma: allowlist secret
		Age:      req.Age,
		Role:     role,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return s.toUserResponse(user), nil
}

func (s *userService) GetByID(ctx context.Context, id string) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return s.toUserResponse(user), nil
}

func (s *userService) Update(ctx context.Context, id string, req *dto.UpdateUserRequest) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	// 更新字段
	if req.Username != nil && *req.Username != user.Username {
		// 改名时按新规则校验：6–20 个字符，不含空格
		if !validator.IsValidUsername(*req.Username) {
			return nil, ErrUsernameInvalid
		}
		existing, err := s.userRepo.GetByUsername(ctx, *req.Username)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != user.ID {
			return nil, ErrUserExists
		}
		user.Username = *req.Username
	}
	if req.Email != nil && *req.Email != user.Email {
		existing, err := s.userRepo.GetByEmail(ctx, *req.Email)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != user.ID {
			return nil, ErrUserExists
		}
		user.Email = *req.Email
	}
	if req.Age != nil {
		user.Age = *req.Age
	}
	if req.Role != nil {
		user.Role = *req.Role
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return s.toUserResponse(user), nil
}

func (s *userService) Delete(ctx context.Context, id string) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}

	// 至少保留一个系统管理员，避免后台把自己锁死
	if user.Role == model.RoleSystem {
		adminCount, err := s.userRepo.CountByRole(ctx, model.RoleSystem)
		if err != nil {
			return err
		}
		if adminCount <= 1 {
			return ErrLastAdmin
		}
	}

	// 删除前把用户名 / 邮箱腾出来：软删除后唯一索引仍然占位，
	// 不释放的话该用户想重新注册会一直提示「已存在」。
	user.Username = "deleted_" + user.ID
	user.Email = "deleted-" + user.ID + "@deleted.local"
	user.Nickname = "已删除用户"
	user.Password = "" // pragma: allowlist secret
	user.PasswordStrength = ""
	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	return s.userRepo.Delete(ctx, id)
}

func (s *userService) Login(ctx context.Context, req *dto.LoginRequest, ip string) (*dto.LoginResponse, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		return nil, ErrUserNotFound
	}

	// 用户名或邮箱都能登录
	var (
		user *model.User
		err  error
	)
	if strings.Contains(username, "@") {
		user, err = s.userRepo.GetByEmail(ctx, strings.ToLower(username))
	} else {
		user, err = s.userRepo.GetByUsername(ctx, username)
	}
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	// 验证密码
	if !checkPasswordHash(req.Password, user.Password) {
		return nil, ErrInvalidPassword
	}

	// 后台只允许系统账号登录；官网（audience=web）允许普通用户
	if req.Audience != "web" && user.Role != model.RoleSystem {
		return nil, ErrNotSystemAccount
	}

	return issueLoginToken(ctx, s.userRepo, s.cfg, user, ip)
}

// issueLoginToken 记录最近登录信息并签发带角色的 JWT
func issueLoginToken(
	ctx context.Context,
	userRepo repository.UserRepository,
	cfg *config.Config,
	user *model.User,
	ip string,
) (*dto.LoginResponse, error) {
	now := time.Now()
	user.LastLoginAt = &now
	user.LastLoginIP = ip
	if err := userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	token, err := jwt.GenerateToken(user.ID, user.Username, user.Role, cfg.JWT.Secret, cfg.JWT.Expire) // pragma: allowlist secret
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token:    token,
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
	}, nil
}

func (s *userService) List(ctx context.Context, page, pageSize int, keyword string) (*dto.UserListResponse, error) {
	offset := (page - 1) * pageSize
	users, err := s.userRepo.Search(ctx, keyword, offset, pageSize)
	if err != nil {
		return nil, err
	}
	total, err := s.userRepo.CountSearch(ctx, keyword)
	if err != nil {
		return nil, err
	}
	systemCount, err := s.userRepo.CountByRole(ctx, model.RoleSystem)
	if err != nil {
		return nil, err
	}
	normalCount, err := s.userRepo.CountByRole(ctx, model.RoleUser)
	if err != nil {
		return nil, err
	}

	responses := make([]*dto.UserResponse, len(users))
	for i, user := range users {
		responses[i] = s.toUserResponse(user)
	}

	return &dto.UserListResponse{
		Page:        page,
		PageSize:    pageSize,
		Total:       total,
		SystemCount: systemCount,
		NormalCount: normalCount,
		List:        responses,
	}, nil
}

func (s *userService) toUserResponse(user *model.User) *dto.UserResponse {
	lastLoginAt := ""
	if user.LastLoginAt != nil {
		lastLoginAt = user.LastLoginAt.Format("2006-01-02 15:04:05")
	}
	return &dto.UserResponse{
		ID:          user.ID,
		Username:    user.Username,
		Nickname:    user.Nickname,
		Email:       user.Email,
		Avatar:      user.Avatar,
		Role:        user.Role,
		Age:         user.Age,
		LastLoginAt: lastLoginAt,
		CreatedAt:   user.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   user.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

// hashPassword 加密密码
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// checkPasswordHash 验证密码
func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
