package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.uber.org/zap"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/logger"
	"aurvis.cn/crane-starter/gin-template/pkg/sms"
)

// 手机验证码场景。登录 / 注册 / 重置密码 / 绑定手机号共用同一个腾讯云模板，
// 只是校验时按场景隔离：注册拿到的验证码不能拿去重置密码。
const (
	PhoneSceneLoginRegister = "login_register"
	PhoneSceneLogin         = "login"
	PhoneSceneRegister      = "register"
	PhoneSceneReset         = "reset"
	PhoneSceneBind          = "bind_phone"
	PhoneSceneOAuthBind     = "oauth_bind"
)

const (
	PhoneCodeTTL         = 5 * time.Minute
	PhoneCodeCooldown    = 60 * time.Second
	PhoneCodeHourlyLimit = 5
	PhoneCodeMaxAttempts = 5
)

var (
	ErrPhoneTaken         = errors.New("phone already registered")
	ErrPhoneNotRegistered = errors.New("phone not registered")
	ErrPhoneBound         = errors.New("phone already bound to another account")
	ErrSMSNotConfigured   = errors.New("sms service not configured")
)

// PhoneCodeService 统一收口手机验证码：生成、频控、落库、发短信、校验。
// 后台登录、App 手机号登录、注册、重置密码、绑定手机号都走这里。
type PhoneCodeService struct {
	repo   repository.VerifyCodeRepository
	sender sms.CodeSender
	cfg    *config.Config
}

// NewPhoneCodeService 创建手机验证码服务
func NewPhoneCodeService(
	repo repository.VerifyCodeRepository,
	sender sms.CodeSender,
	cfg *config.Config,
) *PhoneCodeService {
	return &PhoneCodeService{repo: repo, sender: sender, cfg: cfg}
}

// Enabled 短信通道是否配置完整。后台 / 前端的登录页可以据此提示。
func (s *PhoneCodeService) Enabled() bool {
	return s.sender != nil && s.sender.Enabled()
}

// Send 下发验证码。同一个手机号同一场景 60 秒内只能发一次，一小时最多 5 条。
func (s *PhoneCodeService) Send(ctx context.Context, phone, scene, ip string) (*dto.SendPhoneCodeResponse, error) {
	phone = normalizePhone(phone)
	if !isPhone(phone) {
		return nil, ErrInvalidPhone
	}

	latest, err := s.repo.LastCreated(ctx, phone, scene)
	if err != nil {
		return nil, err
	}
	if latest != nil && time.Since(latest.CreatedAt) < PhoneCodeCooldown {
		return nil, ErrCodeTooFrequent
	}
	count, err := s.repo.CountSince(ctx, phone, time.Now().Add(-time.Hour))
	if err != nil {
		return nil, err
	}
	if count >= PhoneCodeHourlyLimit {
		return nil, ErrCodeTooMany
	}

	resp := &dto.SendPhoneCodeResponse{
		ExpiresIn: int(PhoneCodeTTL.Seconds()),
		Cooldown:  int(PhoneCodeCooldown.Seconds()),
	}

	code, err := randomCode()
	if err != nil {
		return nil, err
	}

	// 生产环境必须真发短信；开发环境允许只打日志 + 回显，方便本机联调。
	if !s.Enabled() {
		if s.cfg.Server.Mode == "release" {
			return nil, ErrSMSNotConfigured
		}
		if err := s.save(ctx, phone, scene, code, ip); err != nil {
			return nil, err
		}
		logger.Info("phone code generated (dev, sms not configured)",
			zap.String("scene", scene),
			zap.String("phone", maskPhone(phone)),
			zap.String("code", code),
		)
		resp.DebugCode = code
		return resp, nil
	}

	record, err := s.saveAndReturn(ctx, phone, scene, code, ip)
	if err != nil {
		return nil, err
	}
	if err := s.sender.SendCode(ctx, phone, code); err != nil {
		// 发送失败就删掉这条记录，别让用户被 60 秒冷却锁住。
		_ = s.repo.Delete(ctx, record.ID)
		logger.Error("send phone code sms failed",
			zap.String("scene", scene),
			zap.String("phone", maskPhone(phone)),
			zap.Error(err),
		)
		return nil, err
	}
	return resp, nil
}

// Consume 校验并消费验证码，适合登录 / 重置密码 / 绑定手机号。
func (s *PhoneCodeService) Consume(ctx context.Context, phone, scene, code string) error {
	record, err := s.Verify(ctx, phone, scene, code)
	if err != nil {
		return err
	}
	return s.MarkUsed(ctx, record)
}

// Verify 只校验不消费。注册场景先校验、账号创建成功后再 MarkUsed，
// 避免用户名或手机号冲突时验证码被白白用掉。
func (s *PhoneCodeService) Verify(ctx context.Context, phone, scene, code string) (*model.VerifyCode, error) {
	phone = normalizePhone(phone)
	if !isPhone(phone) || code == "" {
		return nil, ErrCodeInvalid
	}

	record, err := s.repo.Latest(ctx, phone, scene)
	if err != nil {
		return nil, err
	}
	if record == nil || record.Used || time.Now().After(record.ExpiresAt) || record.Attempts >= PhoneCodeMaxAttempts {
		return nil, ErrCodeInvalid
	}
	if record.CodeHash != hashCode(s.cfg.JWT.Secret, code) {
		_ = s.repo.IncreaseAttempts(ctx, record.ID)
		return nil, ErrCodeInvalid
	}
	return record, nil
}

// MarkUsed 把已经通过校验的验证码标记为已使用。
func (s *PhoneCodeService) MarkUsed(ctx context.Context, record *model.VerifyCode) error {
	if record == nil {
		return nil
	}
	return s.repo.MarkUsed(ctx, record.ID)
}

func (s *PhoneCodeService) save(ctx context.Context, phone, scene, code, ip string) error {
	_, err := s.saveAndReturn(ctx, phone, scene, code, ip)
	return err
}

func (s *PhoneCodeService) saveAndReturn(ctx context.Context, phone, scene, code, ip string) (*model.VerifyCode, error) {
	record := &model.VerifyCode{
		Phone:     phone,
		Scene:     scene,
		CodeHash:  hashCode(s.cfg.JWT.Secret, code),
		IP:        ip,
		ExpiresAt: time.Now().Add(PhoneCodeTTL),
	}
	if err := s.repo.Create(ctx, record); err != nil {
		return nil, err
	}
	return record, nil
}

func normalizePhone(phone string) string {
	return strings.TrimSpace(phone)
}
