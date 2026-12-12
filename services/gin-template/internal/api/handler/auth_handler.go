package handler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/ratelimit"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
	"aurvis.cn/crane-starter/gin-template/pkg/sms"
)

// Register 官网注册
// @Summary 官网注册（普通用户）
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "注册信息"
// @Success 200 {object} response.Response{data=dto.LoginResponse}
// @Router /api/v1/auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	if !authWriteLimiter.Allow("register:" + c.ClientIP()) {
		response.Error(c, 429, "注册请求过于频繁，请稍后再试")
		return
	}
	req := middleware.MustGetRequest[dto.RegisterRequest](c)

	resp, err := h.authService.Register(c.Request.Context(), req, c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAgreementRequired):
			response.BadRequest(c, "请先阅读并同意用户协议与隐私政策")
		case errors.Is(err, service.ErrWeakPassword):
			response.BadRequest(c, "密码至少 8 位，且需同时包含字母和数字")
		case errors.Is(err, service.ErrUserExists):
			response.BadRequest(c, "用户名或邮箱已被注册")
		case errors.Is(err, service.ErrCodeInvalid):
			response.BadRequest(c, "验证码错误或已过期，请重新获取")
		case errors.Is(err, service.ErrAgreementRequired):
			response.BadRequest(c, "请先阅读并同意用户协议与隐私政策")
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Success(c, resp)
}

// 发码与注册按 IP 限流：同一 IP 一小时内最多 20 次，挡掉脚本刷验证码 / 批量注册
var authWriteLimiter = ratelimit.New(20, time.Hour, time.Hour)

// SendResetCode 发送找回密码验证码
// @Summary 发送找回密码验证码
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.SendEmailCodeRequest true "邮箱"
// @Success 200 {object} response.Response{data=dto.SendEmailCodeResponse}
// @Router /api/v1/auth/password/code [post]
func (h *Handler) SendResetCode(c *gin.Context) {
	if !authWriteLimiter.Allow("code:" + c.ClientIP()) {
		response.Error(c, 429, "请求过于频繁，请稍后再试")
		return
	}
	req := middleware.MustGetRequest[dto.SendEmailCodeRequest](c)
	if req.Scene == "" {
		req.Scene = service.EmailCodeSceneReset
	}

	resp, err := h.authService.SendCode(c.Request.Context(), req, c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, service.ErrCodeTooFrequent):
			response.BadRequest(c, "验证码发送过于频繁，请 60 秒后再试")
		case errors.Is(err, service.ErrCodeTooMany):
			response.BadRequest(c, "该邮箱今日验证码发送次数过多，请稍后再试")
		case errors.Is(err, service.ErrMailNotConfigured):
			response.Error(c, 503, "邮件服务未配置，暂时无法发送验证码")
		case errors.Is(err, service.ErrEmailTaken):
			response.BadRequest(c, "该邮箱已注册，请直接登录或找回密码")
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Success(c, resp)
}

// ResetPassword 通过邮箱验证码重置密码
// @Summary 重置密码
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.ResetPasswordRequest true "邮箱、验证码、新密码"
// @Success 200 {object} response.Response
// @Router /api/v1/auth/password/reset [post]
func (h *Handler) ResetPassword(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ResetPasswordRequest](c)

	if err := h.authService.ResetPassword(c.Request.Context(), req); err != nil {
		switch {
		case errors.Is(err, service.ErrCodeInvalid):
			response.BadRequest(c, "验证码错误或已过期")
		case errors.Is(err, service.ErrWeakPassword):
			response.BadRequest(c, "密码至少 8 位，且需同时包含字母和数字")
		case errors.Is(err, service.ErrUserNotFound):
			response.BadRequest(c, "账号不存在")
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Success(c, gin.H{"reset": true})
}

// SendPhoneCode 发送手机验证码（登录 / 注册 / 重置密码共用）
// @Summary 发送手机验证码
// @Description scene：login 登录、register 注册、reset 重置密码。三者共用同一个腾讯云短信模板。
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.SendPhoneCodeRequest true "手机号与场景"
// @Success 200 {object} response.Response{data=dto.SendPhoneCodeResponse}
// @Router /api/v1/auth/phone/code [post]
func (h *Handler) SendPhoneCode(c *gin.Context) {
	if !authWriteLimiter.Allow("phone-code:" + c.ClientIP()) {
		response.Error(c, 429, "请求过于频繁，请稍后再试")
		return
	}
	req := middleware.MustGetRequest[dto.SendPhoneCodeRequest](c)

	resp, err := h.authService.SendPhoneCode(c.Request.Context(), req, c.ClientIP())
	if err != nil {
		writePhoneCodeError(c, err)
		return
	}
	response.Success(c, resp)
}

// LoginByPhone 手机号验证码登录（C 端）
// @Summary 手机号验证码登录
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.PhoneLoginRequest true "手机号与验证码"
// @Success 200 {object} response.Response{data=dto.LoginResponse}
// @Router /api/v1/auth/phone/login [post]
func (h *Handler) LoginByPhone(c *gin.Context) {
	req := middleware.MustGetRequest[dto.PhoneLoginRequest](c)
	limiterKey := "phone-login:" + c.ClientIP() + ":" + req.Phone
	if wait := loginLimiter.Blocked(limiterKey); wait > 0 {
		minutes := int(wait.Minutes()) + 1
		response.Error(c, 429, fmt.Sprintf("登录失败次数过多，请 %d 分钟后再试", minutes))
		return
	}

	resp, err := h.authService.LoginByPhone(c.Request.Context(), req, c.ClientIP())
	if err != nil {
		if errors.Is(err, service.ErrCodeInvalid) || errors.Is(err, service.ErrPhoneNotRegistered) {
			loginLimiter.Fail(limiterKey)
		}
		switch {
		case errors.Is(err, service.ErrCodeInvalid):
			response.BadRequest(c, "验证码错误或已过期")
		case errors.Is(err, service.ErrPhoneNotRegistered):
			response.BadRequest(c, "该手机号尚未注册")
		case errors.Is(err, service.ErrInvalidPhone):
			response.BadRequest(c, "请输入正确的手机号")
		case errors.Is(err, service.ErrAccountDisabled):
			response.Forbidden(c, "账号已被禁用，请联系管理员")
		default:
			response.InternalError(c, err)
		}
		return
	}
	loginLimiter.Reset(limiterKey)
	h.recordLoginAudit(c, resp)
	response.Success(c, resp)
}

// RegisterByPhone 手机号注册（注册即登录）
// @Summary 手机号验证码注册
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.PhoneRegisterRequest true "手机号、验证码与协议"
// @Success 200 {object} response.Response{data=dto.LoginResponse}
// @Router /api/v1/auth/phone/register [post]
func (h *Handler) RegisterByPhone(c *gin.Context) {
	if !authWriteLimiter.Allow("phone-register:" + c.ClientIP()) {
		response.Error(c, 429, "注册请求过于频繁，请稍后再试")
		return
	}
	req := middleware.MustGetRequest[dto.PhoneRegisterRequest](c)

	resp, err := h.authService.RegisterByPhone(c.Request.Context(), req, c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAgreementRequired):
			response.BadRequest(c, "请先阅读并同意用户协议与隐私政策")
		case errors.Is(err, service.ErrPhoneTaken):
			response.BadRequest(c, "该手机号已注册，请直接登录")
		case errors.Is(err, service.ErrCodeInvalid):
			response.BadRequest(c, "验证码错误或已过期，请重新获取")
		case errors.Is(err, service.ErrInvalidPhone):
			response.BadRequest(c, "请输入正确的手机号")
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Success(c, resp)
}

// ResetPasswordByPhone 手机号验证码重置密码
// @Summary 手机号重置密码
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.PhoneResetPasswordRequest true "手机号、验证码与新密码"
// @Success 200 {object} response.Response
// @Router /api/v1/auth/phone/password/reset [post]
func (h *Handler) ResetPasswordByPhone(c *gin.Context) {
	if !authWriteLimiter.Allow("phone-reset:" + c.ClientIP()) {
		response.Error(c, 429, "请求过于频繁，请稍后再试")
		return
	}
	req := middleware.MustGetRequest[dto.PhoneResetPasswordRequest](c)

	if err := h.authService.ResetPasswordByPhone(c.Request.Context(), req); err != nil {
		switch {
		case errors.Is(err, service.ErrCodeInvalid):
			response.BadRequest(c, "验证码错误或已过期")
		case errors.Is(err, service.ErrWeakPassword):
			response.BadRequest(c, "密码至少 8 位，且需同时包含字母和数字")
		case errors.Is(err, service.ErrPhoneNotRegistered):
			response.BadRequest(c, "该手机号尚未注册")
		case errors.Is(err, service.ErrAccountDisabled):
			response.Forbidden(c, "账号已被禁用，请联系管理员")
		case errors.Is(err, service.ErrInvalidPhone):
			response.BadRequest(c, "请输入正确的手机号")
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Success(c, gin.H{"reset": true})
}

// recordLoginAudit 登录成功单独记审计：此时请求还没带 token，审计中间件拿不到操作人。
func (h *Handler) recordLoginAudit(c *gin.Context, resp *dto.LoginResponse) {
	if h.audit == nil || resp == nil {
		return
	}
	entry := &model.AuditLog{
		ActorID:    resp.UserID,
		ActorName:  resp.Username,
		Module:     "auth",
		Action:     model.AuditActionLogin,
		Method:     c.Request.Method,
		Path:       c.Request.URL.Path,
		StatusCode: 200,
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = h.audit.Record(ctx, entry)
	}()
}

// writePhoneCodeError 验证码下发失败共用一套文案。
func writePhoneCodeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrPhoneTaken):
		response.BadRequest(c, "该手机号已注册，请直接登录或重置密码")
	case errors.Is(err, service.ErrCodeTooFrequent):
		response.BadRequest(c, "验证码发送过于频繁，请 60 秒后再试")
	case errors.Is(err, service.ErrCodeTooMany):
		response.BadRequest(c, "该手机号今日验证码发送次数过多，请稍后再试")
	case errors.Is(err, service.ErrSMSNotConfigured):
		response.Error(c, 503, "短信服务未配置，暂时无法发送验证码")
	case errors.Is(err, service.ErrInvalidPhone):
		response.BadRequest(c, "请输入正确的手机号")
	default:
		if !writeSMSProviderError(c, err) {
			response.InternalError(c, err)
		}
	}
}

// writeSMSProviderError 把腾讯云短信错误翻译成用户能看懂的提示。
// 签名报备未完成、模板不可用这类问题都返回 503，前端直接展示 message 即可。
func writeSMSProviderError(c *gin.Context, err error) bool {
	var providerErr *sms.ProviderError
	if !errors.As(err, &providerErr) {
		return false
	}

	switch {
	case providerErr.IsCode("Signature"):
		response.Error(c, 503, "短信签名暂不可用：运营商报备未完成或审核未通过")
	case providerErr.IsCode("Template"):
		response.Error(c, 503, "短信模板不可用或参数不匹配，请检查模板审核状态")
	case providerErr.IsCode("Blacklist"):
		response.BadRequest(c, "该手机号已被运营商拦截，暂时无法接收短信")
	case providerErr.IsCode("InsufficientBalance"):
		response.Error(c, 503, "短信套餐余量不足，请充值后再试")
	case providerErr.IsCode("AuthFailure"):
		response.Error(c, 503, "短信密钥无效或权限不足，请检查腾讯云配置")
	case providerErr.IsCode("LimitExceeded"):
		response.Error(c, 429, "短信发送频率超限，请稍后再试")
	default:
		response.Error(c, 503, "短信发送失败，请稍后再试")
	}
	return true
}
