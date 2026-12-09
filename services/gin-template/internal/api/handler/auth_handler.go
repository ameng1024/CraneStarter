package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/d60-Lab/gin-template/internal/api/middleware"
	"github.com/d60-Lab/gin-template/internal/dto"
	"github.com/d60-Lab/gin-template/internal/service"
	"github.com/d60-Lab/gin-template/pkg/response"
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
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Success(c, resp)
}

// SendResetCode 发送找回密码验证码
// @Summary 发送找回密码验证码
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.SendEmailCodeRequest true "邮箱"
// @Success 200 {object} response.Response{data=dto.SendEmailCodeResponse}
// @Router /api/v1/auth/password/code [post]
func (h *Handler) SendResetCode(c *gin.Context) {
	req := middleware.MustGetRequest[dto.SendEmailCodeRequest](c)
	if req.Scene == "" {
		req.Scene = service.EmailCodeSceneReset
	}

	resp, err := h.authService.SendResetCode(c.Request.Context(), req, c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, service.ErrCodeTooFrequent):
			response.BadRequest(c, "验证码发送过于频繁，请 60 秒后再试")
		case errors.Is(err, service.ErrCodeTooMany):
			response.BadRequest(c, "该邮箱今日验证码发送次数过多，请稍后再试")
		case errors.Is(err, service.ErrMailNotConfigured):
			response.Error(c, 503, "邮件服务未配置，暂时无法发送验证码")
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
