package handler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/membership"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/operations"
	"aurvis.cn/crane-starter/gin-template/internal/points"
	"aurvis.cn/crane-starter/gin-template/internal/presence"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/ratelimit"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
	"aurvis.cn/crane-starter/gin-template/pkg/session"
	"aurvis.cn/crane-starter/gin-template/pkg/storage"
)

// Handler 处理器结构
// loginLimiter 同一 IP + 账号 10 分钟内失败 5 次，封 10 分钟，挡撞库
var loginLimiter = ratelimit.New(5, 10*time.Minute, 10*time.Minute)

type Handler struct {
	Operations        *operations.Service
	sessionDB         *gorm.DB
	userService       service.UserService
	authService       service.AuthService
	oauthService      service.OAuthService
	accountService    service.AccountService
	articleService    service.ArticleService
	siteAssetService  service.SiteAssetService
	appVersionService service.AppVersionService
	feedbackService   service.FeedbackService
	storage           storage.Uploader
	presence          *presence.Handler
	membership        *membership.Service
	rbac              service.RBACService
	audit             service.AuditService
	dictionary        service.DictionaryService
	media             service.MediaService
	dashboard         service.DashboardService
	points            *points.Service
}

// NewHandler 创建处理器实例
func NewHandler(
	userService service.UserService,
	authService service.AuthService,
	oauthService service.OAuthService,
	accountService service.AccountService,
	articleService service.ArticleService,
	siteAssetService service.SiteAssetService,
	appVersionService service.AppVersionService,
	feedbackService service.FeedbackService,
	uploader storage.Uploader,
	presenceService *presence.Service,
	membershipService *membership.Service,
	rbacService service.RBACService,
	auditService service.AuditService,
	dictionaryService service.DictionaryService,
	mediaService service.MediaService,
	dashboardService service.DashboardService,
	pointsService *points.Service,
) *Handler {
	return &Handler{
		userService:       userService,
		authService:       authService,
		oauthService:      oauthService,
		accountService:    accountService,
		articleService:    articleService,
		siteAssetService:  siteAssetService,
		appVersionService: appVersionService,
		feedbackService:   feedbackService,
		storage:           uploader,
		presence:          newPresenceHandler(presenceService),
		membership:        membershipService,
		rbac:              rbacService,
		audit:             auditService,
		dictionary:        dictionaryService,
		media:             mediaService,
		dashboard:         dashboardService,
		points:            pointsService,
	}
}

// RBAC 角色权限服务（给中间件与路由注册使用）
func (h *Handler) RBAC() service.RBACService {
	return h.rbac
}

// Audit 审计服务（给审计中间件使用）
func (h *Handler) Audit() service.AuditService {
	return h.audit
}

// Membership 会员权益服务（给路由注册使用）
func (h *Handler) Membership() *membership.Service {
	return h.membership
}

// Points 积分服务（给路由注册使用）
func (h *Handler) Points() *points.Service {
	return h.points
}

// HealthCheck 健康检查
// @Summary 健康检查
// @Description 检查服务是否正常运行
// @Tags 系统
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /health [get]
func (h *Handler) HealthCheck(c *gin.Context) {
	response.Success(c, gin.H{
		"status": "ok",
	})
}

// Ready 检查主数据库。
// @Summary 服务就绪检查
// @Tags 系统
// @Success 200 {object} response.Response
// @Failure 503 {object} response.Response
// @Router /ready [get]
func (h *Handler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	var result int
	if h.sessionDB == nil || h.sessionDB.WithContext(ctx).Raw("SELECT 1").Scan(&result).Error != nil || result != 1 {
		c.Set(response.ResponseCodeKey, 503)
		c.JSON(503, response.Response{Code: 503, Message: "not ready"})
		return
	}
	response.Success(c, gin.H{"status": "ready"})
}

// CreateUser 创建用户
// @Summary 创建用户
// @Description 注册新用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param request body dto.CreateUserRequest true "用户信息"
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/users [post]
func (h *Handler) CreateUser(c *gin.Context) {
	req := middleware.MustGetRequest[dto.CreateUserRequest](c)
	if !h.ensureRoleExists(c, req.Role) {
		return
	}

	user, err := h.userService.Create(c.Request.Context(), req)
	if err != nil {
		if err == service.ErrUserExists {
			response.BadRequest(c, "用户名或邮箱已存在")
			return
		}
		if err == service.ErrWeakPassword {
			response.BadRequest(c, "密码至少 8 位，且需同时包含字母和数字")
			return
		}
		response.InternalError(c, err)
		return
	}

	response.Success(c, user)
}

// GetUser 获取用户
// @Summary 获取用户信息
// @Description 根据用户ID获取用户详细信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path string true "用户ID"
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/users/{id} [get]
func (h *Handler) GetUser(c *gin.Context) {
	req := middleware.MustGetRequest[dto.GetUserRequest](c)

	user, err := h.userService.GetByID(c.Request.Context(), req.ID)
	if err != nil {
		if err == service.ErrUserNotFound {
			response.NotFound(c, "user not found")
			return
		}
		response.InternalError(c, err)
		return
	}

	response.Success(c, user)
}

// UpdateUser 更新用户
// @Summary 更新用户信息
// @Description 更新用户信息（需要认证）
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "用户ID"
// @Param request body dto.UpdateUserRequest true "更新信息"
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/users/{id} [put]
func (h *Handler) UpdateUser(c *gin.Context) {
	req := middleware.MustGetRequest[dto.UpdateUserRequest](c)

	if currentUserID, ok := c.Get("userID"); ok && req.ID == currentUserID && req.Role != nil {
		// 值没变就当作没传，避免后台编辑自己时因为表单回填角色而直接报错
		if currentRole, ok := c.Get("userRole"); ok && *req.Role == currentRole {
			req.Role = nil
		} else {
			response.BadRequest(c, "不能修改当前登录账号的角色")
			return
		}
	}

	if req.Role != nil && !h.ensureRoleExists(c, *req.Role) {
		return
	}

	user, err := h.userService.Update(c.Request.Context(), req.ID, req)
	if err != nil {
		if err == service.ErrUserNotFound {
			response.NotFound(c, "用户不存在")
			return
		}
		if err == service.ErrUserExists {
			response.BadRequest(c, "用户名或邮箱已被占用")
			return
		}
		if err == service.ErrUsernameInvalid {
			response.BadRequest(c, "用户名需为 6-20 个字符且不含空格")
			return
		}
		response.InternalError(c, err)
		return
	}

	response.Success(c, user)
}

// DeleteUser 删除用户
// @Summary 删除用户
// @Description 删除用户（需要认证和管理员权限）
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "用户ID"
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/users/{id} [delete]
func (h *Handler) DeleteUser(c *gin.Context) {
	req := middleware.MustGetRequest[dto.DeleteUserRequest](c)

	if currentUserID, ok := c.Get("userID"); ok && req.ID == currentUserID {
		response.BadRequest(c, "不能删除当前登录账号")
		return
	}

	if err := h.userService.Delete(c.Request.Context(), req.ID); err != nil {
		if err == service.ErrUserNotFound {
			response.NotFound(c, "用户不存在")
			return
		}
		if err == service.ErrLastAdmin {
			response.BadRequest(c, "至少需要保留一个系统管理员账号")
			return
		}
		response.InternalError(c, err)
		return
	}

	response.Success(c, nil)
}

// ResetUserPassword 管理员重置指定用户的密码
// 重置后该用户所有已签发的 token 立即失效，需要用新密码重新登录。
func (h *Handler) ResetUserPassword(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ResetUserPasswordRequest](c)

	if err := h.userService.ResetPasswordByAdmin(c.Request.Context(), req.ID, req.Password); err != nil {
		switch {
		case err == service.ErrUserNotFound:
			response.NotFound(c, "用户不存在")
		case err == service.ErrWeakPassword:
			response.BadRequest(c, "密码至少 8 位，且需同时包含字母和数字")
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Success(c, nil)
}

// SetUserStatus 启用 / 禁用账号
func (h *Handler) SetUserStatus(c *gin.Context) {
	req := middleware.MustGetRequest[dto.SetUserStatusRequest](c)

	if currentUserID, ok := c.Get("userID"); ok && req.ID == currentUserID && req.Disabled {
		response.BadRequest(c, "不能禁用当前登录账号")
		return
	}

	if err := h.userService.SetDisabled(c.Request.Context(), req.ID, req.Disabled); err != nil {
		switch {
		case err == service.ErrUserNotFound:
			response.NotFound(c, "用户不存在")
		case err == service.ErrLastAdmin:
			response.BadRequest(c, "至少需要保留一个可登录的系统管理员")
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Success(c, nil)
}

// LogoutUser 强制下线：让该用户已签发的 token 全部失效
func (h *Handler) LogoutUser(c *gin.Context) {
	req := middleware.MustGetRequest[dto.LogoutAllRequest](c)

	if currentUserID, ok := c.Get("userID"); ok && req.ID == currentUserID {
		response.BadRequest(c, "不能强制下线当前登录账号")
		return
	}

	if err := h.userService.RevokeSessions(c.Request.Context(), req.ID); err != nil {
		if err == service.ErrUserNotFound {
			response.NotFound(c, "用户不存在")
			return
		}
		response.InternalError(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *Handler) WithSessionDB(db *gorm.DB) *Handler {
	h.sessionDB = db
	return h
}

// CheckSession 供认证中间件回调：校验账号状态与 token 版本
func (h *Handler) CheckSession(ctx context.Context, userID string, tokenVersion int, sessionID string) error {
	var count int64
	if err := h.sessionDB.WithContext(ctx).Model(&model.RevokedSession{}).Where("id = ?", sessionID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return session.ErrRevoked
	}
	return h.userService.ValidateSession(ctx, userID, tokenVersion)
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录并获取JWT token
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "登录信息"
// @Success 200 {object} response.Response{data=dto.LoginResponse}
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	req := middleware.MustGetRequest[dto.LoginRequest](c)

	limiterKey := fmt.Sprintf("login:%s:%s", c.ClientIP(), strings.ToLower(strings.TrimSpace(req.Username)))
	if req.Type == "mobile" || strings.TrimSpace(req.Username) == "" {
		limiterKey = fmt.Sprintf("login:%s:%s", c.ClientIP(), req.Phone)
	}
	if wait := loginLimiter.Blocked(limiterKey); wait > 0 {
		minutes := int(wait.Minutes()) + 1
		response.Error(c, 429, fmt.Sprintf("登录失败次数过多，请 %d 分钟后再试", minutes))
		return
	}

	var (
		loginResp *dto.LoginResponse
		err       error
	)
	if req.Type == "mobile" {
		loginResp, err = h.accountService.LoginByPhone(c.Request.Context(), req.Phone, req.Code, c.ClientIP())
	} else {
		loginResp, err = h.userService.Login(c.Request.Context(), req, c.ClientIP())
	}
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) || errors.Is(err, service.ErrInvalidPassword) {
			loginLimiter.Fail(limiterKey)
		}
		switch {
		case errors.Is(err, service.ErrUserNotFound), errors.Is(err, service.ErrInvalidPassword):
			response.BadRequest(c, "用户名或密码错误")
		case errors.Is(err, service.ErrNotSystemAccount):
			response.Forbidden(c, "仅系统账号可登录后台")
		case errors.Is(err, service.ErrAccountDisabled):
			response.Forbidden(c, "账号已被禁用，请联系管理员")
		case errors.Is(err, service.ErrVerifyCodeInvalid):
			response.BadRequest(c, "验证码错误或已过期")
		case errors.Is(err, service.ErrInvalidPhone):
			response.BadRequest(c, "请输入正确的手机号")
		default:
			response.InternalError(c, err)
		}
		return
	}

	loginLimiter.Reset(limiterKey)

	// 登录成功单独记审计：此请求还没带 token，审计中间件拿不到操作人
	if h.audit != nil {
		entry := &model.AuditLog{
			ActorID:    loginResp.UserID,
			ActorName:  loginResp.Username,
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

	response.Success(c, loginResp)
}

// SendLoginCode 发送后台登录验证码
// @Summary 发送登录验证码
// @Description 仅系统账号已绑定的手机号可收到验证码；开发环境直接回传验证码
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.SendCodeRequest true "手机号"
// @Success 200 {object} response.Response{data=dto.SendCodeResponse}
// @Failure 400 {object} response.Response
// @Router /api/v1/auth/sms-code [post]
func (h *Handler) SendLoginCode(c *gin.Context) {
	req := middleware.MustGetRequest[dto.SendCodeRequest](c)

	resp, err := h.accountService.SendLoginCode(c.Request.Context(), req, c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotSystemAccount):
			response.Forbidden(c, "该手机号未绑定系统账号")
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

	response.Success(c, resp)
}

// Logout 用户登出
// @Summary 用户登出
// @Description 只撤销请求携带的当前登录会话
// @Tags 认证
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response
// @Router /api/v1/auth/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	row := model.RevokedSession{ID: c.GetString("sessionID"), ExpiresAt: c.GetTime("sessionExpires")}
	if row.ID == "" || row.ExpiresAt.IsZero() {
		response.Unauthorized(c)
		return
	}
	db := h.sessionDB.WithContext(c.Request.Context())
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
		response.InternalError(c, err)
		return
	}
	db.Where("expires_at <= ?", time.Now()).Delete(&model.RevokedSession{})
	response.Success(c, gin.H{"status": "ok"})
}

// ListUsers 获取用户列表
// @Summary 获取用户列表
// @Description 获取用户列表（分页）
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Failure 500 {object} response.Response
// @Router /api/v1/users [get]
func (h *Handler) ListUsers(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ListUsersRequest](c)

	users, err := h.userService.List(c.Request.Context(), req)
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, users)
}
