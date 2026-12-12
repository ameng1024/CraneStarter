package middleware

import (
	"context"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/jwt"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
	"aurvis.cn/crane-starter/gin-template/pkg/session"
)

// SessionValidator 校验 token 是否仍然可用（账号存在、未禁用、版本号一致）。
// 传 nil 表示只验签名与过期时间，不做服务端吊销校验。
type SessionValidator func(ctx context.Context, userID string, tokenVersion int, sessionID string) error

// Auth JWT 认证中间件
// validate 非空时会查库确认账号状态和 token 版本，用来支持禁用账号与登录态吊销
func Auth(cfg *config.Config, validate SessionValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		// 移除 "Bearer " 前缀
		token = strings.TrimPrefix(token, "Bearer ")

		claims, err := jwt.ParseToken(token, cfg.JWT.Secret)
		if err != nil {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		if !checkSession(c, validate, claims) {
			return
		}

		// 将用户信息存入上下文
		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("userRole", claims.Role)
		c.Next()
	}
}

// checkSession 统一处理吊销 / 禁用 / 账号不存在三种情况；返回 false 表示已写响应并中断
func checkSession(c *gin.Context, validate SessionValidator, claims *jwt.Claims) bool {
	c.Set("sessionID", claims.ID)
	c.Set("sessionExpires", claims.ExpiresAt.Time)
	if validate == nil {
		return true
	}
	err := validate(c.Request.Context(), claims.UserID, claims.Version, claims.ID)
	switch {
	case err == nil:
		return true
	case errors.Is(err, session.ErrDisabled):
		response.Forbidden(c, "账号已被禁用，请联系管理员")
	case errors.Is(err, session.ErrRevoked):
		response.UnauthorizedWith(c, "登录已失效，请重新登录")
	case errors.Is(err, session.ErrNotFound):
		response.UnauthorizedWith(c, "账号不存在或已注销")
	default:
		response.InternalError(c, err)
	}
	c.Abort()
	return false
}

// OptionalAuth 可选认证中间件。
// 未带 token 时按游客放行；带了 token 但无效时仍返回 401，避免用户以为自己已登录。
func OptionalAuth(cfg *config.Config, validate SessionValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.Next()
			return
		}

		token = strings.TrimPrefix(token, "Bearer ")
		claims, err := jwt.ParseToken(token, cfg.JWT.Secret)
		if err != nil {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		if !checkSession(c, validate, claims) {
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("userRole", claims.Role)
		c.Next()
	}
}

// AdminOnly 后台账号中间件：拦截 C 端普通用户，具体模块权限交给 RequirePermission。
// 使用方法：middleware.AdminOnly() 放行任意后台角色；传参时只放行指定角色 code。
func AdminOnly(allowedRoles ...string) gin.HandlerFunc {
	// 默认放行除普通用户以外的所有后台角色，细粒度权限由 RBAC 中间件判断
	if len(allowedRoles) == 0 {
		allowedRoles = nil
	}

	return func(c *gin.Context) {
		userID, exists := c.Get("userID")
		if !exists {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		// 从上下文获取用户角色（需要在 Auth 中间件中设置）
		role, exists := c.Get("userRole")
		if !exists {
			// 如果没有设置角色，默认拒绝访问
			// 实际项目中可以从数据库/缓存查询用户角色
			response.Forbidden(c, "permission denied: role not found")
			c.Abort()
			return
		}

		userRole, ok := role.(string)
		if !ok {
			response.Forbidden(c, "permission denied: invalid role type")
			c.Abort()
			return
		}

		// 检查用户角色是否在允许列表中；未指定时只拒绝普通用户
		allowed := len(allowedRoles) == 0 && userRole != "user"
		for _, r := range allowedRoles {
			if userRole == r {
				allowed = true
				break
			}
		}

		if !allowed {
			response.Forbidden(c, "permission denied: insufficient privileges")
			c.Abort()
			return
		}

		_ = userID // 可用于日志记录
		c.Next()
	}
}
