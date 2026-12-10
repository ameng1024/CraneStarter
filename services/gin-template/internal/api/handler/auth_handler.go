package handler

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/ratelimit"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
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
