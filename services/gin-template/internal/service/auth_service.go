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

	"github.com/d60-Lab/gin-template/internal/dto"
	"github.com/d60-Lab/gin-template/internal/model"
	"github.com/d60-Lab/gin-template/internal/repository"
	"github.com/d60-Lab/gin-template/pkg/config"
	"github.com/d60-Lab/gin-template/pkg/logger"
	"github.com/d60-Lab/gin-template/pkg/mail"
	"go.uber.org/zap"
)

// 验证码相关常量
const (
	EmailCodeSceneReset  = "reset"
	EmailCodeTTL         = 10 * time.Minute
	EmailCodeCooldown    = 60 * time.Second
	EmailCodeHourlyLimit = 5
	EmailCodeMaxAttempts = 5
	passwordMinLength    = 8
	passwordMaxLength    = 64
)

var (
	ErrAgreementRequired = errors.New("agreement required")
	ErrWeakPassword      = errors.New("password too weak")
	ErrCodeTooFrequent   = errors.New("verify code too frequent")
	ErrCodeTooMany       = errors.New("verify code hourly limit reached")
	ErrCodeInvalid       = errors.New("verify code invalid")
	ErrMailNotConfigured = errors.New("mail service not configured")
)

// AuthService 官网账号能力：注册、找回密码
type AuthService interface {
	Register(ctx context.Context, req *dto.RegisterRequest, ip string) (*dto.LoginResponse, error)
	SendResetCode(ctx context.Context, req *dto.SendEmailCodeRequest, ip string) (*dto.SendEmailCodeResponse, error)
	ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error
}

type authService struct {
	userRepo repository.UserRepository
	codeRepo repository.EmailCodeRepository
	cfg      *config.Config
	mailer   mail.Sender
}

// NewAuthService 创建账号服务
func NewAuthService(
	userRepo repository.UserRepository,
	codeRepo repository.EmailCodeRepository,
	cfg *config.Config,
	mailer mail.Sender,
) AuthService {
	return &authService{
		userRepo: userRepo,
		codeRepo: codeRepo,
		cfg:      cfg,
		mailer:   mailer,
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

func (s *authService) SendResetCode(
	ctx context.Context,
	req *dto.SendEmailCodeRequest,
	ip string,
) (*dto.SendEmailCodeResponse, error) {
	email := normalizeEmail(req.Email)
	resp := &dto.SendEmailCodeResponse{
		ExpiresIn: int(EmailCodeTTL.Seconds()),
		Cooldown:  int(EmailCodeCooldown.Seconds()),
	}

	// 未注册邮箱不提示，避免账号枚举；但同样受频率限制
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	latest, err := s.codeRepo.Latest(ctx, email, EmailCodeSceneReset)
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

	if user == nil {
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
		Scene:     EmailCodeSceneReset,
		CodeHash:  hashCode(s.cfg.JWT.Secret, code),
		IP:        ip,
		ExpiresAt: time.Now().Add(EmailCodeTTL),
	}
	if err := s.codeRepo.Create(ctx, record); err != nil {
		return nil, err
	}

	if s.mailer.Enabled() {
		if err := s.mailer.Send(email, "CraneStarter 找回密码验证码", resetCodeEmailHTML(code, int(EmailCodeTTL.Minutes()))); err != nil {
			logger.Error("send reset code mail failed", zap.String("email", email), zap.Error(err))
			return nil, err
		}
	} else {
		// 开发环境没有 SMTP：把验证码打到日志并回显，方便本机联调
		logger.Info("reset code generated (dev)",
			zap.String("email", email),
			zap.String("code", code),
		)
		resp.DebugCode = code
	}

	return resp, nil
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

func resetCodeEmailHTML(code string, ttlMinutes int) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN"><body style="margin:0;padding:32px;background:#f5f0e6;font-family:-apple-system,'PingFang SC','Microsoft YaHei',sans-serif;color:#151917;">
  <div style="max-width:520px;margin:0 auto;background:#fbf8f1;border:1px solid rgba(21,25,23,0.13);border-radius:16px;padding:32px;">
    <div style="font-size:13px;letter-spacing:.18em;text-transform:uppercase;color:#66665e;">CraneStarter</div>
    <h1 style="font-size:22px;margin:12px 0 8px;">找回密码验证码</h1>
    <p style="margin:0 0 20px;color:#66665e;font-size:14px;line-height:1.7;">你正在重置 CraneStarter 账号密码，验证码 %d 分钟内有效。如果不是你本人操作，请忽略这封邮件。</p>
    <div style="font-size:34px;letter-spacing:12px;font-weight:600;padding:16px 0;border-top:1px solid rgba(21,25,23,0.13);border-bottom:1px solid rgba(21,25,23,0.13);text-align:center;">%s</div>
    <p style="margin:20px 0 0;color:#66665e;font-size:12px;">为保障账号安全，验证码请勿转发给他人。</p>
  </div>
</body></html>`, ttlMinutes, code)
}
