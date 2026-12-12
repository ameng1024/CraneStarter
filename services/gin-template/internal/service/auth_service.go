package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/logger"
	"aurvis.cn/crane-starter/gin-template/pkg/mail"
	"go.uber.org/zap"
)

// 验证码相关常量
const (
	EmailCodeSceneReset    = "reset"
	EmailCodeSceneRegister = "register"
	EmailCodeTTL           = 10 * time.Minute
	EmailCodeCooldown      = 60 * time.Second
	EmailCodeHourlyLimit   = 5
	EmailCodeMaxAttempts   = 5
	passwordMinLength      = 8
	passwordMaxLength      = 64
)

var (
	ErrEmailTaken        = errors.New("email already registered")
	ErrAgreementRequired = errors.New("agreement required")
	ErrWeakPassword      = errors.New("password too weak")
	ErrCodeTooFrequent   = errors.New("verify code too frequent")
	ErrCodeTooMany       = errors.New("verify code hourly limit reached")
	ErrCodeInvalid       = errors.New("verify code invalid")
	ErrMailNotConfigured = errors.New("mail service not configured")
)

// AuthService 官网账号能力：注册、找回密码、手机号登录
type AuthService interface {
	Register(ctx context.Context, req *dto.RegisterRequest, ip string) (*dto.LoginResponse, error)
	// SendCode 发送邮箱验证码，scene 区分找回密码（reset）与注册（register）
	SendCode(ctx context.Context, req *dto.SendEmailCodeRequest, ip string) (*dto.SendEmailCodeResponse, error)
	ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error
	SendAccountEmailCode(ctx context.Context, userID, email, ip string) (*dto.SendEmailCodeResponse, error)
	BindAccountEmail(ctx context.Context, userID, email, code string) error

	// 手机号验证码：登录 / 注册 / 重置密码共用同一个腾讯云模板
	SendPhoneCode(ctx context.Context, req *dto.SendPhoneCodeRequest, ip string) (*dto.SendPhoneCodeResponse, error)
	LoginByPhone(ctx context.Context, req *dto.PhoneLoginRequest, ip string) (*dto.LoginResponse, error)
	RegisterByPhone(ctx context.Context, req *dto.PhoneRegisterRequest, ip string) (*dto.LoginResponse, error)
	ResetPasswordByPhone(ctx context.Context, req *dto.PhoneResetPasswordRequest) error
}

type authService struct {
	userRepo    repository.UserRepository
	accountRepo repository.AccountRepository
	codeRepo    repository.EmailCodeRepository
	phoneCodes  *PhoneCodeService
	cfg         *config.Config
	mailer      mail.Sender
}

// NewAuthService 创建账号服务
func NewAuthService(
	userRepo repository.UserRepository,
	accountRepo repository.AccountRepository,
	codeRepo repository.EmailCodeRepository,
	phoneCodes *PhoneCodeService,
	cfg *config.Config,
	mailer mail.Sender,
) AuthService {
	return &authService{
		userRepo:    userRepo,
		accountRepo: accountRepo,
		codeRepo:    codeRepo,
		phoneCodes:  phoneCodes,
		cfg:         cfg,
		mailer:      mailer,
	}
}

func (s *authService) Register(ctx context.Context, req *dto.RegisterRequest, ip string) (*dto.LoginResponse, error) {
	if !req.Agree {
		return nil, ErrAgreementRequired
	}

	username := strings.TrimSpace(req.Username)
	email := normalizeEmail(req.Email)
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		nickname = username
	}

	if !isStrongPassword(req.Password) {
		return nil, ErrWeakPassword
	}

	// 注册必须带上邮箱验证码，确认邮箱真实可用，顺便挡住脚本批量注册
	if err := s.consumeEmailCode(ctx, email, EmailCodeSceneRegister, req.Code); err != nil {
		return nil, err
	}

	existing, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrUserExists
	}

	existing, err = s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrUserExists
	}

	hashed, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		ID:               uuid.New().String(),
		Username:         username,
		Email:            email,
		Password:         hashed, // pragma: allowlist secret
		Role:             model.RoleUser,
		Nickname:         nickname,
		PasswordStrength: "strong",
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	logger.Info("web user registered",
		zap.String("user_id", user.ID),
		zap.String("username", user.Username),
		zap.String("ip", ip),
	)

	// 注册即登录，返回与登录一致的 token
	return issueLoginToken(ctx, s.userRepo, s.cfg, user, ip)
}

func (s *authService) SendCode(
	ctx context.Context,
	req *dto.SendEmailCodeRequest,
	ip string,
) (*dto.SendEmailCodeResponse, error) {
	email := normalizeEmail(req.Email)
	scene := req.Scene
	if scene == "" {
		scene = EmailCodeSceneReset
	}
	return s.sendEmailCode(ctx, email, scene, ip)
}

func (s *authService) sendEmailCode(ctx context.Context, email, scene, ip string) (*dto.SendEmailCodeResponse, error) {
	resp := &dto.SendEmailCodeResponse{
		ExpiresIn: int(EmailCodeTTL.Seconds()),
		Cooldown:  int(EmailCodeCooldown.Seconds()),
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	// 注册场景要说清「已注册」，否则用户填了验证码才被告知重名，体验太差；
	// 找回密码场景仍然不提示未注册，避免账号枚举。
	if (scene == EmailCodeSceneRegister || strings.HasPrefix(scene, accountEmailScenePrefix)) && user != nil {
		return nil, ErrEmailTaken
	}

	latest, err := s.codeRepo.Latest(ctx, email, scene)
	if err != nil {
		return nil, err
	}
	if latest != nil && time.Since(latest.CreatedAt) < EmailCodeCooldown {
		return nil, ErrCodeTooFrequent
	}
	count, err := s.codeRepo.CountSince(ctx, email, time.Now().Add(-time.Hour))
	if err != nil {
		return nil, err
	}
	if count >= EmailCodeHourlyLimit {
		return nil, ErrCodeTooMany
	}

	if scene == EmailCodeSceneReset && user == nil {
		// 未注册：不生成、不发信，返回同样的成功结构
		return resp, nil
	}

	if !s.mailer.Enabled() && s.cfg.Server.Mode == "release" {
		return nil, ErrMailNotConfigured
	}

	code, err := randomCode()
	if err != nil {
		return nil, err
	}

	record := &model.EmailVerifyCode{
		Email:     email,
		Scene:     scene,
		CodeHash:  hashCode(s.cfg.JWT.Secret, code),
		IP:        ip,
		ExpiresAt: time.Now().Add(EmailCodeTTL),
	}
	if err := s.codeRepo.Create(ctx, record); err != nil {
		return nil, err
	}

	subject := "CraneStarter 找回密码验证码"
	if scene == EmailCodeSceneRegister {
		subject = "CraneStarter 注册验证码"
	} else if strings.HasPrefix(scene, accountEmailScenePrefix) {
		subject = "CraneStarter 绑定邮箱验证码"
	}
	if s.mailer.Enabled() {
		if err := s.mailer.Send(email, subject, resetCodeEmailHTML(code, int(EmailCodeTTL.Minutes()), scene)); err != nil {
			logger.Error("send reset code mail failed", zap.String("email", email), zap.Error(err))
			return nil, err
		}
	} else {
		// 开发环境没有 SMTP：把验证码打到日志并回显，方便本机联调
		logger.Info("email code generated (dev)",
			zap.String("scene", scene),
			zap.String("email", email),
			zap.String("code", code),
		)
		resp.DebugCode = code
	}

	return resp, nil
}

const accountEmailScenePrefix = "b:"

var ErrAccountEmailAlreadyBound = errors.New("account already has an email")

func (s *authService) accountEmailScene(userID string) string {
	return accountEmailScenePrefix + hashCode(s.cfg.JWT.Secret, userID)[:18]
}

func (s *authService) SendAccountEmailCode(ctx context.Context, userID, email, ip string) (*dto.SendEmailCodeResponse, error) {
	if err := s.checkAccountEmailUnbound(ctx, userID); err != nil {
		return nil, err
	}
	return s.sendEmailCode(ctx, normalizeEmail(email), s.accountEmailScene(userID), ip)
}

func (s *authService) BindAccountEmail(ctx context.Context, userID, email, code string) error {
	if err := s.checkAccountEmailUnbound(ctx, userID); err != nil {
		return err
	}
	email = normalizeEmail(email)
	owner, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return err
	}
	if owner != nil {
		return ErrEmailTaken
	}
	record, err := s.codeRepo.Latest(ctx, email, s.accountEmailScene(userID))
	if err != nil {
		return err
	}
	if record == nil || record.Used || time.Now().After(record.ExpiresAt) || record.Attempts >= EmailCodeMaxAttempts {
		return ErrCodeInvalid
	}
	if record.CodeHash != hashCode(s.cfg.JWT.Secret, code) {
		_ = s.codeRepo.IncreaseAttempts(ctx, record.ID)
		return ErrCodeInvalid
	}
	bound, err := s.codeRepo.BindAccountEmail(ctx, record.ID, userID, email, EmailCodeMaxAttempts)
	if err != nil {
		return err
	}
	if !bound {
		return ErrCodeInvalid
	}
	return nil
}

func (s *authService) checkAccountEmailUnbound(ctx context.Context, userID string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	if user.Email != "" {
		return ErrAccountEmailAlreadyBound
	}
	return nil
}

// consumeEmailCode 校验并消费一次性邮箱验证码（注册场景）
func (s *authService) consumeEmailCode(ctx context.Context, email, scene, code string) error {
	record, err := s.codeRepo.Latest(ctx, email, scene)
	if err != nil {
		return err
	}
	if record == nil || record.Used || time.Now().After(record.ExpiresAt) || record.Attempts >= EmailCodeMaxAttempts {
		return ErrCodeInvalid
	}
	if record.CodeHash != hashCode(s.cfg.JWT.Secret, code) {
		_ = s.codeRepo.IncreaseAttempts(ctx, record.ID)
		return ErrCodeInvalid
	}
	return s.codeRepo.MarkUsed(ctx, record.ID)
}

func (s *authService) ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error {
	email := normalizeEmail(req.Email)
	if !isStrongPassword(req.Password) {
		return ErrWeakPassword
	}

	record, err := s.codeRepo.Latest(ctx, email, EmailCodeSceneReset)
	if err != nil {
		return err
	}
	if record == nil || record.Used || time.Now().After(record.ExpiresAt) || record.Attempts >= EmailCodeMaxAttempts {
		return ErrCodeInvalid
	}

	if record.CodeHash != hashCode(s.cfg.JWT.Secret, req.Code) {
		_ = s.codeRepo.IncreaseAttempts(ctx, record.ID)
		return ErrCodeInvalid
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}

	hashed, err := hashPassword(req.Password)
	if err != nil {
		return err
	}
	user.Password = hashed // pragma: allowlist secret
	user.PasswordStrength = "strong"
	// 重置密码后让旧登录态全部失效
	user.TokenVersion++
	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	if err := s.codeRepo.MarkUsed(ctx, record.ID); err != nil {
		return err
	}

	logger.Info("password reset by email code", zap.String("user_id", user.ID))
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// SendPhoneCode 手机验证码下发。注册场景会明确提示手机号已注册；
// 登录 / 重置密码场景对未注册手机号返回同样的成功结构，不做账号枚举。
func (s *authService) SendPhoneCode(
	ctx context.Context,
	req *dto.SendPhoneCodeRequest,
	ip string,
) (*dto.SendPhoneCodeResponse, error) {
	phone := normalizePhone(req.Phone)
	if !isPhone(phone) {
		return nil, ErrInvalidPhone
	}

	user, err := s.userRepo.GetByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}

	scene := req.Scene
	if scene == "" {
		scene = PhoneSceneLogin
	}
	switch scene {
	case PhoneSceneRegister:
		if user != nil {
			return nil, ErrPhoneTaken
		}
	case PhoneSceneLogin, PhoneSceneReset:
		if user == nil {
			// 未注册：不落库、不发短信，但返回与成功一致的结构
			return &dto.SendPhoneCodeResponse{
				ExpiresIn: int(PhoneCodeTTL.Seconds()),
				Cooldown:  int(PhoneCodeCooldown.Seconds()),
			}, nil
		}
	}

	return s.phoneCodes.Send(ctx, phone, scene, ip)
}

// LoginByPhone 手机号 + 验证码登录（C 端）。后台登录仍走 accountService，
// 只允许系统账号。
func (s *authService) LoginByPhone(
	ctx context.Context,
	req *dto.PhoneLoginRequest,
	ip string,
) (*dto.LoginResponse, error) {
	phone := normalizePhone(req.Phone)
	scene := PhoneSceneLogin
	if req.AutoRegister {
		if !req.Agree {
			return nil, ErrAgreementRequired
		}
		scene = PhoneSceneLoginRegister
	}
	user, err := s.userRepo.GetByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}
	if user == nil {
		if req.AutoRegister {
			return s.registerPhone(ctx, &dto.PhoneRegisterRequest{Phone: phone, Code: req.Code, Agree: req.Agree}, ip, scene)
		}
		return nil, ErrPhoneNotRegistered
	}
	if user.Disabled {
		return nil, ErrAccountDisabled
	}

	if err := s.phoneCodes.Consume(ctx, phone, scene, req.Code); err != nil {
		return nil, err
	}

	return issueLoginToken(ctx, s.userRepo, s.cfg, user, ip)
}

// RegisterByPhone 手机号注册，注册即登录。手机号账号没有邮箱和初始密码，
// 需要密码时走「手机号验证码重置密码」设置。
func (s *authService) RegisterByPhone(
	ctx context.Context,
	req *dto.PhoneRegisterRequest,
	ip string,
) (*dto.LoginResponse, error) {
	return s.registerPhone(ctx, req, ip, PhoneSceneRegister)
}

func (s *authService) registerPhone(ctx context.Context, req *dto.PhoneRegisterRequest, ip, scene string) (*dto.LoginResponse, error) {
	if !req.Agree {
		return nil, ErrAgreementRequired
	}

	phone := normalizePhone(req.Phone)
	if !isPhone(phone) {
		return nil, ErrInvalidPhone
	}

	record, err := s.phoneCodes.Verify(ctx, phone, scene, req.Code)
	if err != nil {
		return nil, err
	}

	existing, err := s.userRepo.GetByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrPhoneTaken
	}

	user, phoneBinding := newPhoneAccount(phone, req.Nickname)
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// 手机号绑定的写入规则见 newPhoneAccount
	if s.accountRepo != nil {
		if err := s.accountRepo.SaveBinding(ctx, phoneBinding); err != nil {
			logger.Warn("create phone binding failed",
				zap.String("user_id", user.ID),
				zap.Error(err),
			)
		}
	}

	if err := s.phoneCodes.MarkUsed(ctx, record); err != nil {
		logger.Warn("mark phone code used failed", zap.Error(err))
	}

	logger.Info("phone user registered",
		zap.String("user_id", user.ID),
		zap.String("phone", maskPhone(phone)),
		zap.String("ip", ip),
	)

	return issueLoginToken(ctx, s.userRepo, s.cfg, user, ip)
}

// ResetPasswordByPhone 手机号验证码重置密码。手机号注册的账号借此设置初始密码，
// 设置后可以走 /auth/login（phone + password）登录。
func (s *authService) ResetPasswordByPhone(
	ctx context.Context,
	req *dto.PhoneResetPasswordRequest,
) error {
	phone := normalizePhone(req.Phone)
	if !isStrongPassword(req.Password) {
		return ErrWeakPassword
	}

	user, err := s.userRepo.GetByPhone(ctx, phone)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrPhoneNotRegistered
	}
	if user.Disabled {
		return ErrAccountDisabled
	}

	if err := s.phoneCodes.Consume(ctx, phone, PhoneSceneReset, req.Code); err != nil {
		return err
	}

	hashed, err := hashPassword(req.Password)
	if err != nil {
		return err
	}
	user.Password = hashed // pragma: allowlist secret
	user.PasswordStrength = "strong"
	// 重置密码后让旧登录态全部失效
	user.TokenVersion++
	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	logger.Info("password reset by phone code", zap.String("user_id", user.ID))
	return nil
}

// newPhoneAccount 用手机号新建一个普通用户，返回用户和他的手机号绑定。
// 手机号账号没有邮箱和初始密码，用户名是不会和用户输入冲突的占位串；昵称为空时用「用户 + 手机尾号」。
// 手机号绑定是账户中心「已绑定手机号」的数据源；手机号登录本身只依赖 users.phone。
func newPhoneAccount(phone, nickname string) (*model.User, *model.UserBinding) {
	nickname = strings.TrimSpace(nickname)
	if nickname == "" {
		nickname = "用户" + phone[len(phone)-4:]
	}
	user := &model.User{
		ID:       uuid.New().String(),
		Username: newPhoneUsername(),
		Phone:    phone,
		Role:     model.RoleUser,
		Nickname: nickname,
	}
	binding := &model.UserBinding{
		ID:       uuid.New().String(),
		UserID:   user.ID,
		Provider: model.BindingProviderPhone,
		OpenID:   phone,
		Account:  phone,
		Nickname: phone,
		BoundAt:  time.Now(),
	}
	return user, binding
}

// newPhoneUsername 手机号账号没有用户名，生成一个不会与用户输入冲突的占位用户名。
func newPhoneUsername() string {
	return "u" + strings.ReplaceAll(uuid.New().String(), "-", "")
}

// isStrongPassword 至少 8 位，同时包含字母和数字
func isStrongPassword(password string) bool {
	if len(password) < passwordMinLength || len(password) > passwordMaxLength {
		return false
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	return hasLetter && hasDigit
}

func randomCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// hashCode 用服务端密钥做盐，库里只存哈希
func hashCode(secret, code string) string {
	sum := sha256.Sum256([]byte(secret + ":" + code))
	return hex.EncodeToString(sum[:])
}

func resetCodeEmailHTML(code string, ttlMinutes int, scene string) string {
	title := "找回密码验证码"
	desc := "你正在重置 CraneStarter 账号密码"
	if scene == EmailCodeSceneRegister {
		title = "注册验证码"
		desc = "你正在注册 CraneStarter 账号"
	} else if strings.HasPrefix(scene, accountEmailScenePrefix) {
		title = "绑定邮箱验证码"
		desc = "你正在为 CraneStarter 账号绑定邮箱"
	}
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN"><body style="margin:0;padding:32px;background:#f5f0e6;font-family:-apple-system,'PingFang SC','Microsoft YaHei',sans-serif;color:#151917;">
  <div style="max-width:520px;margin:0 auto;background:#fbf8f1;border:1px solid rgba(21,25,23,0.13);border-radius:16px;padding:32px;">
    <div style="font-size:13px;letter-spacing:.18em;text-transform:uppercase;color:#66665e;">CraneStarter</div>
    <h1 style="font-size:22px;margin:12px 0 8px;">%s</h1>
    <p style="margin:0 0 20px;color:#66665e;font-size:14px;line-height:1.7;">%s，验证码 %d 分钟内有效。如果不是你本人操作，请忽略这封邮件。</p>
    <div style="font-size:34px;letter-spacing:12px;font-weight:600;padding:16px 0;border-top:1px solid rgba(21,25,23,0.13);border-bottom:1px solid rgba(21,25,23,0.13);text-align:center;">%s</div>
    <p style="margin:20px 0 0;color:#66665e;font-size:12px;">为保障账号安全，验证码请勿转发给他人。</p>
  </div>
</body></html>`, title, desc, ttlMinutes, code)
}
