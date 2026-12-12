package handler

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// OAuthLogin 第三方登录（微信 / QQ / 华为）
// @Summary 第三方登录
// @Description 微信和华为传 SDK 拿到的授权码 code，QQ 传 access_token 和 open_id，凭据由服务端向平台核实。
// @Description 身份已绑定手机号时直接返回登录态；未绑定时 bind_required 为 true，只带一张 10 分钟有效的 ticket，客户端接着走「绑定手机号」。
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.OAuthLoginRequest true "渠道与授权凭据"
// @Success 200 {object} response.Response{data=dto.OAuthLoginResponse}
// @Failure 400 {object} response.Response
// @Failure 503 {object} response.Response
// @Router /api/v1/auth/oauth/login [post]
func (h *Handler) OAuthLogin(c *gin.Context) {
	req := middleware.MustGetRequest[dto.OAuthLoginRequest](c)

	// 第三方身份没有账号名可以当维度，按 IP + 渠道计失败次数
	limiterKey := "oauth-login:" + c.ClientIP() + ":" + req.Provider
	if wait := loginLimiter.Blocked(limiterKey); wait > 0 {
		minutes := int(wait.Minutes()) + 1
		response.Error(c, 429, fmt.Sprintf("登录失败次数过多，请 %d 分钟后再试", minutes))
		return
	}

	resp, err := h.oauthService.Login(c.Request.Context(), req, c.ClientIP())
	if err != nil {
		if errors.Is(err, service.ErrOAuthDenied) {
			loginLimiter.Fail(limiterKey)
		}
		writeOAuthError(c, err)
		return
	}
	loginLimiter.Reset(limiterKey)

	// 还没绑定手机号，没有登录态可记
	if resp.BindRequired {
		response.Success(c, resp)
		return
	}
	h.recordLoginAudit(c, &resp.LoginResponse)
	response.Success(c, resp)
}

// OAuthSendCode 第三方登录绑定手机号：发送短信验证码
// @Summary 第三方登录绑定手机号 - 发送验证码
// @Description 没有有效 ticket 不发短信：ticket 证明这个第三方身份已经向平台核实过
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.OAuthSendCodeRequest true "ticket 与手机号"
// @Success 200 {object} response.Response{data=dto.SendPhoneCodeResponse}
// @Failure 400 {object} response.Response
// @Failure 503 {object} response.Response
// @Router /api/v1/auth/oauth/phone/code [post]
func (h *Handler) OAuthSendCode(c *gin.Context) {
	if !authWriteLimiter.Allow("oauth-code:" + c.ClientIP()) {
		response.Error(c, 429, "请求过于频繁，请稍后再试")
		return
	}
	req := middleware.MustGetRequest[dto.OAuthSendCodeRequest](c)

	resp, err := h.oauthService.SendBindCode(c.Request.Context(), req, c.ClientIP())
	if err != nil {
		if errors.Is(err, service.ErrOAuthTicketInvalid) {
			response.BadRequest(c, "授权信息已过期，请重新登录")
			return
		}
		writePhoneCodeError(c, err)
		return
	}
	response.Success(c, resp)
}

// OAuthBind 第三方登录绑定手机号：校验短信验证码，绑完即登录
// @Summary 第三方登录绑定手机号
// @Description 手机号已有账号时把第三方身份绑到该账号上；两边都没有时新建账号
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.OAuthBindRequest true "ticket、手机号、验证码与协议"
// @Success 200 {object} response.Response{data=dto.LoginResponse}
// @Failure 400 {object} response.Response
// @Failure 403 {object} response.Response
// @Router /api/v1/auth/oauth/bind [post]
func (h *Handler) OAuthBind(c *gin.Context) {
	req := middleware.MustGetRequest[dto.OAuthBindRequest](c)

	resp, err := h.oauthService.Bind(c.Request.Context(), req, c.ClientIP())
	if err != nil {
		writeOAuthError(c, err)
		return
	}
	h.recordLoginAudit(c, resp)
	response.Success(c, resp)
}

// writeOAuthError 第三方登录的错误文案。
// 平台不可用的细节只写服务端日志，接口上给一句笼统的话。
func writeOAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrOAuthNotConfigured):
		response.Error(c, 503, "该登录方式暂未开放")
	case errors.Is(err, service.ErrOAuthDenied):
		response.BadRequest(c, "授权已失效，请重新授权")
	case errors.Is(err, service.ErrOAuthUnavailable):
		response.Error(c, 503, "第三方登录暂时不可用，请稍后再试或换一种方式登录")
	case errors.Is(err, service.ErrOAuthTicketInvalid):
		response.BadRequest(c, "授权信息已过期，请重新登录")
	case errors.Is(err, service.ErrOAuthAlreadyBound):
		response.BadRequest(c, "该第三方账号已绑定了其他手机号，无法合并账号")
	case errors.Is(err, service.ErrAgreementRequired):
		response.BadRequest(c, "请先阅读并同意用户协议与隐私政策")
	case errors.Is(err, service.ErrCodeInvalid):
		response.BadRequest(c, "验证码错误或已过期，请重新获取")
	case errors.Is(err, service.ErrInvalidPhone):
		response.BadRequest(c, "请输入正确的手机号")
	case errors.Is(err, service.ErrAccountDisabled):
		response.Forbidden(c, "账号已被禁用，请联系管理员")
	default:
		response.InternalError(c, err)
	}
}

func (h *Handler) LinkAccountOAuth(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	if !authWriteLimiter.Allow("link-oauth:" + c.ClientIP()) {
		response.Error(c, 429, "请求过于频繁，请稍后再试")
		return
	}
	req := middleware.MustGetRequest[dto.OAuthLoginRequest](c)
	if err := h.oauthService.LinkAccount(c.Request.Context(), userID, req); err != nil {
		switch {
		case errors.Is(err, service.ErrOAuthPhoneRequired):
			response.BadRequest(c, "请先绑定手机号")
		case errors.Is(err, service.ErrBindingExists):
			response.BadRequest(c, "当前账号已绑定该登录方式")
		case errors.Is(err, service.ErrOAuthAlreadyBound):
			response.BadRequest(c, "该第三方账号已绑定到其他账号")
		default:
			writeOAuthError(c, err)
		}
		return
	}
	response.Success(c, gin.H{"bound": true})
}
