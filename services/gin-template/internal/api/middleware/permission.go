package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// PermissionChecker 权限判断接口，由 RBAC 服务实现
type PermissionChecker interface {
	HasPermission(ctx context.Context, roleCode, permission string) (bool, error)
}

// RequirePermission 模块级权限：GET/HEAD 要 read，其余要 write。
// 例如 RequirePermission(checker, "system.users") 对应 system.users.read / system.users.write。
func RequirePermission(checker PermissionChecker, module string) gin.HandlerFunc {
	return requirePermissionCode(checker, func(c *gin.Context) string {
		action := "write"
		switch c.Request.Method {
		case "GET", "HEAD", "OPTIONS":
			action = "read"
		}
		return module + "." + action
	})
}

// RequirePermissionCode 精确到某个权限点
func RequirePermissionCode(checker PermissionChecker, permission string) gin.HandlerFunc {
	return requirePermissionCode(checker, func(*gin.Context) string { return permission })
}

func requirePermissionCode(checker PermissionChecker, resolve func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if checker == nil {
			// 未注入 RBAC 时维持原有 AdminOnly 的粗粒度控制
			c.Next()
			return
		}
		role := strings.TrimSpace(c.GetString("userRole"))
		if role == "" {
			response.Forbidden(c, "permission denied: role not found")
			c.Abort()
			return
		}
		permission := resolve(c)
		allowed, err := checker.HasPermission(c.Request.Context(), role, permission)
		if err != nil {
			response.InternalError(c, err)
			c.Abort()
			return
		}
		if !allowed {
			response.Forbidden(c, "没有该操作的权限："+permission)
			c.Abort()
			return
		}
		c.Next()
	}
}
