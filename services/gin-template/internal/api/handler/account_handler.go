package handler

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// currentUserID 从鉴权中间件写入的上下文里取当前用户
func currentUserID(c *gin.Context) (string, bool) {
	value, exists := c.Get("userID")
	if !exists {
		response.Unauthorized(c)
		return "", false
	}
	userID, ok := value.(string)
	if !ok || userID == "" {
		response.Unauthorized(c)
		return "", false
	}
	return userID, true
}

// GetProfile 获取当前用户资料
// @Summary 获取当前用户资料
// @Tags 账户中心
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.ProfileResponse}
// @Router /api/v1/account/profile [get]
func (h *Handler) GetProfile(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	profile, err := h.accountService.GetProfile(c.Request.Context(), userID)
	if err != nil {
		if err == service.ErrUserNotFound {
			response.NotFound(c, "user not found")
			return
		}
		response.InternalError(c, err)
		return
	}
	response.Success(c, profile)
}

// UpdateProfile 更新当前用户资料
// @Summary 更新当前用户资料
// @Tags 账户中心
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.UpdateProfileRequest true "资料"
// @Success 200 {object} response.Response{data=dto.ProfileResponse}
// @Router /api/v1/account/profile [put]
func (h *Handler) UpdateProfile(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	req := middleware.MustGetRequest[dto.UpdateProfileRequest](c)

	profile, err := h.accountService.UpdateProfile(c.Request.Context(), userID, req)
	if err != nil {
		switch err {
		case service.ErrUserNotFound:
			response.NotFound(c, "user not found")
		case service.ErrEmptyNickname:
			response.BadRequest(c, "昵称不能为空")
		case service.ErrEmailVerificationRequired:
			response.BadRequest(c, "请在账号与安全中验证并绑定邮箱")
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Success(c, profile)
}

// GetAccountOverview 个人中心概览
// @Summary 个人中心概览
// @Tags 账户中心
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.AccountOverviewResponse}
// @Router /api/v1/account/overview [get]
func (h *Handler) GetAccountOverview(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	overview, err := h.accountService.Overview(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, overview)
}

// ListBindings 获取账号绑定列表
// @Summary 账号绑定列表
// @Tags 账户中心
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=[]dto.BindingItem}
// @Router /api/v1/account/bindings [get]
func (h *Handler) ListBindings(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	items, err := h.accountService.ListBindings(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, items)
}

// BindProvider 绑定账号
// @Summary 绑定微信/手机号/QQ
// @Tags 账户中心
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.BindProviderRequest true "绑定信息"
// @Success 200 {object} response.Response{data=dto.BindingItem}
// @Router /api/v1/account/bindings [post]
func (h *Handler) BindProvider(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	req := middleware.MustGetRequest[dto.BindProviderRequest](c)

	item, err := h.accountService.Bind(c.Request.Context(), userID, req)
	if err != nil {
		switch err {
		case service.ErrBindingExists:
			response.BadRequest(c, "该账号已绑定")
		case service.ErrVerifyCodeInvalid:
			response.BadRequest(c, "验证码无效或已过期")
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Success(c, item)
}

// UnbindProvider 解绑账号
// @Summary 解绑微信/手机号/QQ
// @Tags 账户中心
// @Produce json
// @Security Bearer
// @Param provider path string true "渠道，phone/wechat/qq"
// @Success 200 {object} response.Response
// @Router /api/v1/account/bindings/{provider} [delete]
func (h *Handler) UnbindProvider(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	provider := c.Param("provider")
	switch provider {
	case "phone", "wechat", "qq":
	default:
		response.BadRequest(c, "不支持的绑定渠道")
		return
	}

	if err := h.accountService.Unbind(c.Request.Context(), userID, provider); err != nil {
		if err == service.ErrBindingNotFound {
			response.NotFound(c, "绑定不存在")
			return
		}
		response.InternalError(c, err)
		return
	}
	response.Success(c, gin.H{"provider": provider})
}

// SendBindCode 发送手机绑定验证码
// @Summary 发送手机绑定验证码
// @Tags 账户中心
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.SendCodeRequest true "手机号"
// @Success 200 {object} response.Response{data=dto.SendCodeResponse}
// @Router /api/v1/account/bindings/phone/code [post]
func (h *Handler) SendBindCode(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	req := middleware.MustGetRequest[dto.SendCodeRequest](c)

	result, err := h.accountService.SendCode(c.Request.Context(), userID, req, c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidPhone):
			response.BadRequest(c, "请输入正确的手机号")
		case errors.Is(err, service.ErrCodeTooFrequent):
			response.BadRequest(c, "验证码发送过于频繁，请 60 秒后再试")
		case errors.Is(err, service.ErrCodeTooMany):
			response.BadRequest(c, "该手机号今日验证码发送次数过多，请稍后再试")
		case errors.Is(err, service.ErrSMSNotConfigured):
			response.Error(c, 503, "短信服务未配置，暂时无法发送验证码")
		default:
			if !writeSMSProviderError(c, err) {
				response.InternalError(c, err)
			}
		}
		return
	}
	response.Success(c, result)
}

// ChangePassword 修改密码
// @Summary 修改登录密码
// @Tags 账户中心
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.ChangePasswordRequest true "密码"
// @Success 200 {object} response.Response{data=dto.PasswordStrengthResponse}
// @Router /api/v1/account/password [put]
func (h *Handler) ChangePassword(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	req := middleware.MustGetRequest[dto.ChangePasswordRequest](c)

	result, err := h.accountService.ChangePassword(c.Request.Context(), userID, req)
	if err != nil {
		switch err {
		case service.ErrInvalidPassword:
			response.BadRequest(c, "原密码不正确")
		case service.ErrSamePassword:
			response.BadRequest(c, "新密码不能与原密码相同")
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Success(c, result)
}

// DeleteAccount 注销当前账号
// @Summary 注销账号
// @Description 校验用户名与密码后软删除账号，原用户名与邮箱可重新注册，账号不可恢复
// @Tags 账户中心
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.DeleteAccountRequest true "用户名确认与密码"
// @Success 200 {object} response.Response
// @Router /api/v1/account/delete [post]
func (h *Handler) DeleteAccount(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	req := middleware.MustGetRequest[dto.DeleteAccountRequest](c)

	limiterKey := "delete:" + userID
	if wait := loginLimiter.Blocked(limiterKey); wait > 0 {
		response.Error(c, 429, fmt.Sprintf("密码错误次数过多，请 %d 分钟后再试", int(wait.Minutes())+1))
		return
	}

	if err := h.accountService.DeleteAccount(c.Request.Context(), userID, req); err != nil {
		switch {
		case errors.Is(err, service.ErrConfirmMismatch):
			response.BadRequest(c, "用户名不匹配，请完整输入当前用户名")
		case errors.Is(err, service.ErrInvalidPassword):
			loginLimiter.Fail(limiterKey)
			response.BadRequest(c, "密码不正确")
		case errors.Is(err, service.ErrSystemAccountDelete):
			response.Forbidden(c, "系统管理员账号不支持自助注销")
		case errors.Is(err, service.ErrUserNotFound):
			response.NotFound(c, "账号不存在")
		default:
			response.InternalError(c, err)
		}
		return
	}

	loginLimiter.Reset(limiterKey)
	response.Success(c, gin.H{"deleted": true})
}

// ListNotifications 获取通知设置
// @Summary 通知设置
// @Tags 账户中心
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=[]dto.NotificationItem}
// @Router /api/v1/account/notifications [get]
func (h *Handler) ListNotifications(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	items, err := h.accountService.ListNotifications(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, items)
}

// UpdateNotifications 更新通知设置
// @Summary 更新通知设置
// @Tags 账户中心
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.UpdateNotificationRequest true "通知开关"
// @Success 200 {object} response.Response{data=[]dto.NotificationItem}
// @Router /api/v1/account/notifications [put]
func (h *Handler) UpdateNotifications(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	req := middleware.MustGetRequest[dto.UpdateNotificationRequest](c)

	items, err := h.accountService.UpdateNotifications(c.Request.Context(), userID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, items)
}

// UploadAvatar 上传头像
// @Summary 上传头像
// @Tags 账户中心
// @Accept multipart/form-data
// @Produce json
// @Security Bearer
// @Param file formData file true "头像图片"
// @Success 200 {object} response.Response{data=dto.ProfileResponse}
// @Router /api/v1/account/avatar [post]
func (h *Handler) UploadAvatar(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请选择头像文件")
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif":
	default:
		response.BadRequest(c, "仅支持 png/jpg/webp/gif 格式")
		return
	}
	if file.Size > 5*1024*1024 {
		response.BadRequest(c, "头像不能超过 5MB")
		return
	}

	var url string
	if h.storage != nil && h.storage.Configured() {
		src, err := file.Open()
		if err != nil {
			response.InternalError(c, err)
			return
		}
		defer src.Close()

		key := fmt.Sprintf("avatars/%s-%d%s", userID, time.Now().UnixMilli(), ext)
		url, err = h.storage.Upload(c.Request.Context(), key, src, imageContentType(ext))
		if err != nil {
			response.Error(c, 502, "头像上传失败："+err.Error())
			return
		}
	} else {
		// 未配置 COS 时回退到本地静态目录，保证本地开发可用
		dir := filepath.Join("uploads", "avatars")
		if err := os.MkdirAll(dir, 0o750); err != nil {
			response.InternalError(c, err)
			return
		}
		filename := fmt.Sprintf("%s-%d%s", userID, time.Now().UnixMilli(), ext)
		dst := filepath.Join(dir, filename)
		if err := c.SaveUploadedFile(file, dst); err != nil {
			response.InternalError(c, err)
			return
		}
		url = fmt.Sprintf("/uploads/avatars/%s?t=%d", filename, uuid.New().ID())
	}

	profile, err := h.accountService.SaveAvatar(c.Request.Context(), userID, url)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, profile)
}

func (h *Handler) SendAccountEmailCode(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	if !authWriteLimiter.Allow("bind-email-code:" + c.ClientIP()) {
		response.Error(c, 429, "请求过于频繁，请稍后再试")
		return
	}
	req := middleware.MustGetRequest[dto.SendAccountEmailCodeRequest](c)
	ticket, err := h.authService.SendAccountEmailCode(c.Request.Context(), userID, req.Email, c.ClientIP())
	if err != nil {
		writeAccountEmailError(c, err)
		return
	}
	response.Success(c, ticket)
}

func (h *Handler) BindAccountEmail(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	if !authWriteLimiter.Allow("bind-email:" + c.ClientIP()) {
		response.Error(c, 429, "请求过于频繁，请稍后再试")
		return
	}
	req := middleware.MustGetRequest[dto.BindAccountEmailRequest](c)
	if err := h.authService.BindAccountEmail(c.Request.Context(), userID, req.Email, req.Code); err != nil {
		writeAccountEmailError(c, err)
		return
	}
	response.Success(c, gin.H{"bound": true})
}

func writeAccountEmailError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrAccountEmailAlreadyBound):
		response.BadRequest(c, "当前账号已绑定邮箱")
	case errors.Is(err, service.ErrEmailTaken):
		response.BadRequest(c, "该邮箱已被其他账号使用")
	case errors.Is(err, service.ErrCodeInvalid):
		response.BadRequest(c, "验证码错误或已过期，请重新获取")
	case errors.Is(err, service.ErrCodeTooFrequent), errors.Is(err, service.ErrCodeTooMany):
		response.Error(c, 429, "验证码发送过于频繁，请稍后再试")
	case errors.Is(err, service.ErrMailNotConfigured):
		response.Error(c, 503, "邮件服务未配置，暂时无法发送验证码")
	case errors.Is(err, service.ErrUserNotFound):
		response.NotFound(c, "账号不存在")
	default:
		response.InternalError(c, err)
	}
}
