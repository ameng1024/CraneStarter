package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

var (
	ErrBindingNotFound   = errors.New("binding not found")
	ErrBindingExists     = errors.New("binding already exists")
	ErrVerifyCodeInvalid = errors.New("verify code invalid or expired")
	ErrSamePassword      = errors.New("new password must be different")

	ErrConfirmMismatch     = errors.New("confirm name mismatch")
	ErrSystemAccountDelete = errors.New("system account cannot be deleted")
)

// 通知项目，与前端展示顺序一致
var notificationCatalog = []struct {
	Key   string
	Title string
}{
	{Key: "user-message", Title: "用户消息"},
	{Key: "system-message", Title: "系统消息"},
	{Key: "todo-task", Title: "待办任务"},
}

var bindingCatalog = []struct {
	Provider    string
	Title       string
	Placeholder string
}{
	{Provider: model.BindingProviderWeChat, Title: "绑定微信", Placeholder: "微信用户"},
	{Provider: model.BindingProviderPhone, Title: "绑定手机号", Placeholder: "手机号"},
	{Provider: model.BindingProviderHuawei, Title: "绑定华为账号", Placeholder: "华为用户"},
	{Provider: model.BindingProviderQQ, Title: "绑定 QQ", Placeholder: "QQ 用户"},
}

// AccountService 账户中心服务接口
type AccountService interface {
	GetProfile(ctx context.Context, userID string) (*dto.ProfileResponse, error)
	UpdateProfile(ctx context.Context, userID string, req *dto.UpdateProfileRequest) (*dto.ProfileResponse, error)
	Overview(ctx context.Context, userID string) (*dto.AccountOverviewResponse, error)
	ListBindings(ctx context.Context, userID string) ([]dto.BindingItem, error)
	Bind(ctx context.Context, userID string, req *dto.BindProviderRequest) (*dto.BindingItem, error)
	Unbind(ctx context.Context, userID, provider string) error
	SendCode(ctx context.Context, userID string, req *dto.SendCodeRequest, ip string) (*dto.SendCodeResponse, error)
	SendLoginCode(ctx context.Context, req *dto.SendCodeRequest, ip string) (*dto.SendCodeResponse, error)
	LoginByPhone(ctx context.Context, phone, code, ip string) (*dto.LoginResponse, error)
	ChangePassword(ctx context.Context, userID string, req *dto.ChangePasswordRequest) (*dto.PasswordStrengthResponse, error)
	DeleteAccount(ctx context.Context, userID string, req *dto.DeleteAccountRequest) error
	ListNotifications(ctx context.Context, userID string) ([]dto.NotificationItem, error)
	UpdateNotifications(ctx context.Context, userID string, req *dto.UpdateNotificationRequest) ([]dto.NotificationItem, error)
	SaveAvatar(ctx context.Context, userID, avatarURL string) (*dto.ProfileResponse, error)
}

type accountService struct {
	userRepo    repository.UserRepository
	accountRepo repository.AccountRepository
	phoneCodes  *PhoneCodeService
	cfg         *config.Config
}

// NewAccountService 创建账户中心服务实例
func NewAccountService(
	userRepo repository.UserRepository,
	accountRepo repository.AccountRepository,
	phoneCodes *PhoneCodeService,
	cfg *config.Config,
) AccountService {
	return &accountService{
		userRepo:    userRepo,
		accountRepo: accountRepo,
		phoneCodes:  phoneCodes,
		cfg:         cfg,
	}
}

func (s *accountService) GetProfile(ctx context.Context, userID string) (*dto.ProfileResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return s.toProfile(ctx, user)
}

var ErrEmptyNickname = errors.New("empty nickname")
var ErrEmailVerificationRequired = errors.New("email verification required")

func (s *accountService) UpdateProfile(ctx context.Context, userID string, req *dto.UpdateProfileRequest) (*dto.ProfileResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	if req.Email != nil && *req.Email != user.Email {
		return nil, ErrEmailVerificationRequired
	}
	fields := make([]string, 0, 9)
	if req.Nickname != nil {
		user.Nickname = strings.TrimSpace(*req.Nickname)
		if user.Nickname == "" {
			return nil, ErrEmptyNickname
		}
		fields = append(fields, "Nickname")
	}
	set := func(column string, dst *string, value *string) {
		if value != nil {
			*dst = *value
			fields = append(fields, column)
		}
	}
	set("Signature", &user.Signature, req.Signature)
	set("Title", &user.Title, req.Title)
	set("Team", &user.Team, req.Team)
	set("Province", &user.Province, req.Province)
	set("City", &user.City, req.City)
	set("Address", &user.Address, req.Address)
	set("Avatar", &user.Avatar, req.Avatar)
	if req.Tags != nil {
		user.Tags = joinTags(*req.Tags)
		fields = append(fields, "Tags")
	}
	if err := s.userRepo.UpdateFields(ctx, user, fields...); err != nil {
		return nil, err
	}
	return s.toProfile(ctx, user)
}

func (s *accountService) Overview(ctx context.Context, userID string) (*dto.AccountOverviewResponse, error) {
	profile, err := s.GetProfile(ctx, userID)
	if err != nil {
		return nil, err
	}
	bindings, err := s.ListBindings(ctx, userID)
	if err != nil {
		return nil, err
	}
	notifications, err := s.ListNotifications(ctx, userID)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	return &dto.AccountOverviewResponse{
		Profile:       *profile,
		Bindings:      bindings,
		Notifications: notifications,
		Security: dto.SecurityOverview{
			PasswordStrength: user.PasswordStrength,
			PhoneBound:       phoneBound(bindings),
			Phone:            profile.Phone,
			Email:            profile.Email,
			LastLoginAt:      formatTime(user.LastLoginAt),
			LastLoginIP:      user.LastLoginIP,
		},
	}, nil
}

func (s *accountService) ListBindings(ctx context.Context, userID string) ([]dto.BindingItem, error) {
	bindings, err := s.accountRepo.ListBindings(ctx, userID)
	if err != nil {
		return nil, err
	}
	byProvider := make(map[string]*model.UserBinding, len(bindings))
	for _, item := range bindings {
		byProvider[item.Provider] = item
	}

	items := make([]dto.BindingItem, 0, len(bindingCatalog))
	for _, meta := range bindingCatalog {
		item := dto.BindingItem{
			Provider: meta.Provider,
			Title:    meta.Title,
		}
		if binding, ok := byProvider[meta.Provider]; ok {
			item.Bound = true
			item.Account = binding.Account
			item.Nickname = binding.Nickname
			item.Avatar = binding.Avatar
			item.BoundAt = binding.BoundAt.Format("2006-01-02 15:04:05")
			item.Description = fmt.Sprintf("已绑定：%s", binding.Account)
			if meta.Provider == model.BindingProviderPhone {
				item.Description = fmt.Sprintf("已绑定手机：%s", maskPhone(binding.Account))
			}
		} else {
			item.Description = fmt.Sprintf("当前未绑定%s", strings.TrimPrefix(meta.Title, "绑定"))
			if meta.Provider == model.BindingProviderPhone {
				item.Description = "当前未绑定手机号"
			}
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *accountService) Bind(ctx context.Context, userID string, req *dto.BindProviderRequest) (*dto.BindingItem, error) {
	existing, err := s.accountRepo.GetBinding(ctx, userID, req.Provider)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrBindingExists
	}

	binding := &model.UserBinding{
		ID:       uuid.New().String(),
		UserID:   userID,
		Provider: req.Provider,
		BoundAt:  time.Now(),
	}

	switch req.Provider {
	case model.BindingProviderPhone:
		phone := normalizePhone(req.Phone)
		if phone == "" || req.Code == "" {
			return nil, ErrVerifyCodeInvalid
		}
		if !isPhone(phone) {
			return nil, ErrVerifyCodeInvalid
		}
		// 一个手机号只能绑一个账号，否则手机号登录会落到谁身上就不确定了。
		owner, err := s.userRepo.GetByPhone(ctx, phone)
		if err != nil {
			return nil, err
		}
		if owner != nil && owner.ID != userID {
			return nil, ErrPhoneBound
		}
		if err := s.phoneCodes.Consume(ctx, phone, PhoneSceneBind, req.Code); err != nil {
			return nil, ErrVerifyCodeInvalid
		}

		user, err := s.userRepo.GetByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		if user == nil {
			return nil, ErrUserNotFound
		}
		user.Phone = phone
		if err := s.userRepo.Update(ctx, user); err != nil {
			return nil, err
		}

		binding.Account = phone
		binding.OpenID = phone
		binding.Nickname = phone

	default:
		return nil, ErrOAuthDenied
	}

	if err := s.accountRepo.SaveBinding(ctx, binding); err != nil {
		return nil, err
	}

	items, err := s.ListBindings(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].Provider == req.Provider {
			return &items[i], nil
		}
	}
	return nil, ErrBindingNotFound
}

func (s *accountService) Unbind(ctx context.Context, userID, provider string) error {
	binding, err := s.accountRepo.GetBinding(ctx, userID, provider)
	if err != nil {
		return err
	}
	if binding == nil {
		return ErrBindingNotFound
	}
	if provider == model.BindingProviderPhone {
		user, err := s.userRepo.GetByID(ctx, userID)
		if err != nil {
			return err
		}
		if user != nil && user.Phone != "" {
			user.Phone = ""
			if err := s.userRepo.Update(ctx, user); err != nil {
				return err
			}
		}
	}
	return s.accountRepo.DeleteBinding(ctx, userID, provider)
}

func (s *accountService) SendCode(ctx context.Context, _ string, req *dto.SendCodeRequest, ip string) (*dto.SendCodeResponse, error) {
	return s.sendPhoneCode(ctx, req.Phone, PhoneSceneBind, ip)
}

// SendLoginCode 下发后台登录验证码。仅系统账号绑定的手机号才会收到，
// 避免对任意手机号都能触发短信。
func (s *accountService) SendLoginCode(ctx context.Context, req *dto.SendCodeRequest, ip string) (*dto.SendCodeResponse, error) {
	if !isPhone(req.Phone) {
		return nil, ErrInvalidPhone
	}

	user, err := s.systemUserByPhone(ctx, req.Phone)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrNotSystemAccount
	}

	return s.sendPhoneCode(ctx, req.Phone, PhoneSceneLogin, ip)
}

// LoginByPhone 手机号 + 验证码登录，只允许系统账号。
func (s *accountService) LoginByPhone(ctx context.Context, phone, code, ip string) (*dto.LoginResponse, error) {
	if !isPhone(phone) {
		return nil, ErrInvalidPhone
	}
	if code == "" {
		return nil, ErrVerifyCodeInvalid
	}

	user, err := s.systemUserByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrNotSystemAccount
	}
	if user.Disabled {
		return nil, ErrAccountDisabled
	}

	if err := s.phoneCodes.Consume(ctx, phone, PhoneSceneLogin, code); err != nil {
		return nil, ErrVerifyCodeInvalid
	}

	return issueLoginToken(ctx, s.userRepo, s.cfg, user, ip)
}

// systemUserByPhone 按手机号找到系统账号；找不到或不是系统账号都返回 nil。
// 优先用 users.phone（新数据），再回落 user_bindings（历史数据 / 账户中心绑定）。
func (s *accountService) systemUserByPhone(ctx context.Context, phone string) (*model.User, error) {
	user, err := s.userRepo.GetByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}

	if user == nil {
		binding, err := s.accountRepo.GetBindingByAccount(ctx, model.BindingProviderPhone, phone)
		if err != nil {
			return nil, err
		}
		if binding == nil {
			return nil, nil
		}
		user, err = s.userRepo.GetByID(ctx, binding.UserID)
		if err != nil {
			return nil, err
		}
	}

	if user == nil || user.Role == model.RoleUser {
		return nil, nil
	}
	return user, nil
}

// sendPhoneCode 把统一验证码服务的结果转成后台接口沿用的小写响应结构。
func (s *accountService) sendPhoneCode(ctx context.Context, phone, scene, ip string) (*dto.SendCodeResponse, error) {
	resp, err := s.phoneCodes.Send(ctx, phone, scene, ip)
	if err != nil {
		return nil, err
	}
	return &dto.SendCodeResponse{
		Phone:     phone,
		Code:      resp.DebugCode,
		ExpiresIn: resp.ExpiresIn,
	}, nil
}

func (s *accountService) ChangePassword(ctx context.Context, userID string, req *dto.ChangePasswordRequest) (*dto.PasswordStrengthResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	if !checkPasswordHash(req.OldPassword, user.Password) {
		return nil, ErrInvalidPassword
	}
	if req.OldPassword == req.NewPassword {
		return nil, ErrSamePassword
	}

	hashed, err := hashPassword(req.NewPassword)
	if err != nil {
		return nil, err
	}
	user.Password = hashed
	user.PasswordStrength = passwordStrength(req.NewPassword)
	// 改密后让其它设备上的旧 token 失效；当前请求本身也已经作废，前端需要重新登录
	user.TokenVersion++
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	return &dto.PasswordStrengthResponse{Strength: user.PasswordStrength}, nil
}

func (s *accountService) ListNotifications(ctx context.Context, userID string) ([]dto.NotificationItem, error) {
	rows, err := s.accountRepo.ListNotifications(ctx, userID)
	if err != nil {
		return nil, err
	}
	enabled := make(map[string]bool, len(rows))
	for _, row := range rows {
		enabled[row.Key] = row.Enabled
	}

	items := make([]dto.NotificationItem, 0, len(notificationCatalog))
	for _, meta := range notificationCatalog {
		value, ok := enabled[meta.Key]
		if !ok {
			value = true
		}
		items = append(items, dto.NotificationItem{
			Key:     meta.Key,
			Title:   meta.Title,
			Enabled: value,
		})
	}
	return items, nil
}

func (s *accountService) UpdateNotifications(ctx context.Context, userID string, req *dto.UpdateNotificationRequest) ([]dto.NotificationItem, error) {
	allowed := make(map[string]bool, len(notificationCatalog))
	for _, meta := range notificationCatalog {
		allowed[meta.Key] = true
	}
	items := make([]model.UserNotificationSetting, 0, len(req.Items))
	for _, item := range req.Items {
		if !allowed[item.Key] {
			return nil, errors.New("unknown or duplicate notification key: " + item.Key)
		}
		delete(allowed, item.Key)
		items = append(items, model.UserNotificationSetting{UserID: userID, Key: item.Key, Enabled: item.Enabled})
	}
	if err := s.accountRepo.SaveNotifications(ctx, items); err != nil {
		return nil, err
	}
	return s.ListNotifications(ctx, userID)
}

func (s *accountService) SaveAvatar(ctx context.Context, userID, avatarURL string) (*dto.ProfileResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	user.Avatar = avatarURL
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	return s.toProfile(ctx, user)
}

func (s *accountService) toProfile(ctx context.Context, user *model.User) (*dto.ProfileResponse, error) {
	phone := user.Phone
	if phone == "" {
		binding, err := s.accountRepo.GetBinding(ctx, user.ID, model.BindingProviderPhone)
		if err != nil {
			return nil, err
		}
		if binding != nil {
			phone = binding.Account
		}
	}

	nickname := user.Nickname
	if nickname == "" {
		nickname = user.Username
	}

	return &dto.ProfileResponse{
		ID:        user.ID,
		Username:  user.Username,
		Role:      user.Role,
		Nickname:  nickname,
		Email:     user.Email,
		Phone:     phone,
		Avatar:    user.Avatar,
		Signature: user.Signature,
		Title:     user.Title,
		Team:      user.Team,
		Province:  user.Province,
		City:      user.City,
		Address:   user.Address,
		Tags:      splitTags(user.Tags),
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: user.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func splitTags(raw string) []dto.ProfileTag {
	tags := make([]dto.ProfileTag, 0)
	for _, label := range strings.Split(raw, ",") {
		label = strings.TrimSpace(label)
		if label == "" {
			continue
		}
		tags = append(tags, dto.ProfileTag{
			Key:   fmt.Sprintf("tag-%d", len(tags)),
			Label: label,
		})
	}
	return tags
}

func joinTags(tags []dto.ProfileTag) string {
	labels := make([]string, 0, len(tags))
	for _, tag := range tags {
		label := strings.TrimSpace(tag.Label)
		if label == "" {
			continue
		}
		labels = append(labels, label)
	}
	return strings.Join(labels, ",")
}

func phoneBound(bindings []dto.BindingItem) bool {
	for _, item := range bindings {
		if item.Provider == model.BindingProviderPhone {
			return item.Bound
		}
	}
	return false
}

func passwordStrength(password string) string {
	hasLetter := strings.ContainsAny(password, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
	hasDigit := strings.ContainsAny(password, "0123456789")
	hasSymbol := strings.ContainsAny(password, "!@#$%^&*()_+-=[]{};:'\",.<>/?\\|`~")
	score := 0
	if hasLetter {
		score++
	}
	if hasDigit {
		score++
	}
	if hasSymbol {
		score++
	}
	switch {
	case len(password) >= 10 && score >= 2:
		return "strong"
	case len(password) >= 8 && score >= 2:
		return "medium"
	default:
		return "weak"
	}
}

func isPhone(value string) bool {
	if len(value) != 11 {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	// 国内手机号：1 开头，第二位 3-9
	return value[0] == '1' && value[1] >= '3' && value[1] <= '9'
}

func maskPhone(phone string) string {
	if len(phone) != 11 {
		return phone
	}
	return phone[:3] + "****" + phone[7:]
}

func formatTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// DeleteAccount 注销账号：校验用户名与密码后软删除，并把用户名 / 邮箱改写为占位值，
// 这样原用户名和邮箱可以重新注册；账号本身不可恢复。
func (s *accountService) DeleteAccount(ctx context.Context, userID string, req *dto.DeleteAccountRequest) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	if user.Role == model.RoleSystem {
		return ErrSystemAccountDelete
	}
	if !strings.EqualFold(strings.TrimSpace(req.ConfirmName), user.Username) {
		return ErrConfirmMismatch
	}
	if !checkPasswordHash(req.Password, user.Password) {
		return ErrInvalidPassword
	}

	return s.accountRepo.DeleteAccount(ctx, user)
}
