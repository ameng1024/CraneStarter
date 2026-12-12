package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/jwt"
	"aurvis.cn/crane-starter/gin-template/pkg/session"
	"aurvis.cn/crane-starter/gin-template/pkg/validator"
)

var (
	ErrUserExists       = errors.New("user already exists")
	ErrUsernameInvalid  = errors.New("invalid username")
	ErrUserNotFound     = errors.New("user not found")
	ErrInvalidPassword  = errors.New("invalid password")
	ErrNotSystemAccount = errors.New("system account required")
	ErrLastAdmin        = errors.New("last admin account")
	ErrAccountDisabled  = errors.New("account disabled")
	ErrInvalidPhone     = errors.New("invalid phone number")
)

// UserService 用户服务接口
type UserService interface {
	Create(ctx context.Context, req *dto.CreateUserRequest) (*dto.UserResponse, error)
	GetByID(ctx context.Context, id string) (*dto.UserResponse, error)
	Update(ctx context.Context, id string, req *dto.UpdateUserRequest) (*dto.UserResponse, error)
	Delete(ctx context.Context, id string) error
	Login(ctx context.Context, req *dto.LoginRequest, ip string) (*dto.LoginResponse, error)
	List(ctx context.Context, req *dto.ListUsersRequest) (*dto.UserListResponse, error)

	// ValidateSession 校验 token 是否仍然可用；disabled / 版本号不一致都会拒绝
	ValidateSession(ctx context.Context, userID string, tokenVersion int) error
	// ResetPasswordByAdmin 管理员重置用户密码，同时吊销该用户已登录的会话
	ResetPasswordByAdmin(ctx context.Context, id, password string) error
	// SetDisabled 启用 / 禁用账号，禁用时吊销已登录会话
	SetDisabled(ctx context.Context, id string, disabled bool) error
	// RevokeSessions 强制下线：token 版本号 +1
	RevokeSessions(ctx context.Context, id string) error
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
	phone := normalizePhone(req.Phone)
	if (username == "" && phone == "") || req.Password == "" {
		return nil, ErrUserNotFound
	}

	// 用户名、邮箱、手机号都能登录。手机号账号默认没有密码，
	// 走「手机号验证码重置密码」设置后才可用。
	var (
		user *model.User
		err  error
	)
	switch {
	case username == "":
		user, err = s.userRepo.GetByPhone(ctx, phone)
	case strings.Contains(username, "@"):
		user, err = s.userRepo.GetByEmail(ctx, strings.ToLower(username))
	default:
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

	if user.Disabled {
		return nil, ErrAccountDisabled
	}

	// 后台只允许后台角色登录；官网（audience=web）允许普通用户。
	// user 是 C 端账号，其余角色 code 都是后台角色（RBAC 里可自定义）。
	if req.Audience != "web" && user.Role == model.RoleUser {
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

	token, err := jwt.GenerateToken(user.ID, user.Username, user.Role, user.TokenVersion, cfg.JWT.Secret, cfg.JWT.Expire) // pragma: allowlist secret
	if err != nil {
		return nil, err
	}

	nickname := user.Nickname
	if nickname == "" {
		nickname = user.Username
	}
	return &dto.LoginResponse{
		Token:    token,
		UserID:   user.ID,
		Username: user.Username,
		Nickname: nickname,
		Phone:    user.Phone,
		Role:     user.Role,
	}, nil
}

func (s *userService) List(ctx context.Context, req *dto.ListUsersRequest) (*dto.UserListResponse, error) {
	req.SetDefaults()
	filter := repository.ListFilter{
		Keyword: req.Keyword,
		Role:    req.Role,
		Sort:    req.Sort,
		Order:   req.Order,
		Offset:  (req.Page - 1) * req.PageSize,
		Limit:   req.PageSize,
	}
	users, err := s.userRepo.Search(ctx, filter)
	if err != nil {
		return nil, err
	}
	total, err := s.userRepo.CountSearch(ctx, filter)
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
		Page:        req.Page,
		PageSize:    req.PageSize,
		Total:       total,
		SystemCount: systemCount,
		NormalCount: normalCount,
		List:        responses,
	}, nil
}

// ValidateSession 校验登录态：账号存在、未禁用、token 版本一致
func (s *userService) ValidateSession(ctx context.Context, userID string, tokenVersion int) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return session.ErrNotFound
	}
	if user.Disabled {
		return session.ErrDisabled
	}
	if user.TokenVersion != tokenVersion {
		return session.ErrRevoked
	}
	return nil
}

// ResetPasswordByAdmin 管理员重置密码：按官网口径校验强度，并让该用户所有旧 token 失效
func (s *userService) ResetPasswordByAdmin(ctx context.Context, id, password string) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	if !isStrongPassword(password) {
		return ErrWeakPassword
	}

	hashed, err := hashPassword(password)
	if err != nil {
		return err
	}
	user.Password = hashed // pragma: allowlist secret
	user.PasswordStrength = "strong"
	user.TokenVersion++
	return s.userRepo.Update(ctx, user)
}

// SetDisabled 启停账号；禁用时同时吊销登录态，避免旧 token 还能继续用
func (s *userService) SetDisabled(ctx context.Context, id string, disabled bool) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	if disabled && user.Role == model.RoleSystem {
		adminCount, err := s.userRepo.CountByRole(ctx, model.RoleSystem)
		if err != nil {
			return err
		}
		// 允许停用超管，但必须还剩一个能登录的，避免后台彻底锁死
		if adminCount <= 1 {
			return ErrLastAdmin
		}
	}

	user.Disabled = disabled
	if disabled {
		user.TokenVersion++
	}
	return s.userRepo.Update(ctx, user)
}

// RevokeSessions 强制下线
func (s *userService) RevokeSessions(ctx context.Context, id string) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	user.TokenVersion++
	return s.userRepo.Update(ctx, user)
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
		Phone:       user.Phone,
		Avatar:      user.Avatar,
		Role:        user.Role,
		Age:         user.Age,
		Disabled:    user.Disabled,
		LastLoginAt: lastLoginAt,
		LastLoginIP: user.LastLoginIP,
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
