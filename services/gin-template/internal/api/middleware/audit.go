package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// AuditRecorder 审计落库接口，由审计服务实现
type AuditRecorder interface {
	Record(ctx context.Context, log *model.AuditLog) error
}

const (
	maxAuditBody  = 2000
	maxAuditBytes = 64 * 1024
)

// Audit 后台写操作审计。只记录后台角色的 POST/PUT/PATCH/DELETE，
// 读接口与 C 端请求不进表；登录成功由登录处理函数单独记录。
func Audit(recorder AuditRecorder) gin.HandlerFunc {
	return func(c *gin.Context) {
		if recorder == nil || !isAuditMethod(c.Request.Method) {
			c.Next()
			return
		}

		body := readAuditBody(c)
		if strings.HasPrefix(c.Request.URL.Path, "/api/v1/system/feedbacks/") || strings.HasPrefix(c.Request.URL.Path, "/api/v1/tickets/") {
			// 审计只保留工单操作和操作者，不复制内部备注、对话正文。
			body = nil
		}
		startedAt := time.Now()
		c.Next()

		role := c.GetString("userRole")
		if role == "" || role == model.RoleUser {
			return
		}

		entry := &model.AuditLog{
			ActorID:    c.GetString("userID"),
			ActorName:  c.GetString("username"),
			Module:     auditModule(c.Request.URL.Path),
			Action:     auditAction(c.Request.Method),
			Method:     c.Request.Method,
			Path:       c.Request.URL.Path,
			StatusCode: responseCode(c),
			IP:         c.ClientIP(),
			UserAgent:  truncate(c.Request.UserAgent(), 255),
			Body:       sanitizeAuditBody(body),
			DurationMS: time.Since(startedAt).Milliseconds(),
		}
		// 响应已返回，落库失败不影响业务
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = recorder.Record(ctx, entry)
		}()
	}
}

// responseCode 归一化后的状态码：成功记 200，失败记 body 里的业务码（400/403/404/500 等）。
// 项目统一用 HTTP 200 + body.code 表达结果，因此不能直接看 HTTP 状态码。
func responseCode(c *gin.Context) int {
	if code, ok := c.Get(response.ResponseCodeKey); ok {
		if v, ok := code.(int); ok && v != 0 {
			return v
		}
	}
	if status := c.Writer.Status(); status >= 400 {
		return status
	}
	return 200
}

func isAuditMethod(method string) bool {
	switch method {
	case "POST", "PUT", "PATCH", "DELETE":
		return true
	default:
		return false
	}
}

func auditAction(method string) string {
	switch method {
	case "POST":
		return model.AuditActionCreate
	case "PUT", "PATCH":
		return model.AuditActionUpdate
	case "DELETE":
		return model.AuditActionDelete
	default:
		return model.AuditActionOther
	}
}

// auditModule 从路径推断模块，与 RBAC 权限点分组保持一致
func auditModule(path string) string {
	trimmed := strings.TrimPrefix(path, "/api/v1/")
	trimmed = strings.TrimPrefix(trimmed, "/")
	segments := strings.Split(trimmed, "/")
	if len(segments) == 0 {
		return model.AuditActionOther
	}

	switch segments[0] {
	case "system":
		if len(segments) > 1 {
			switch segments[1] {
			case "users":
				return "system.users"
			case "roles":
				return "system.roles"
			case "audit-logs":
				return "system.audit"
			case "dicts":
				return "system.dict"
			case "media":
				return "system.media"
			case "membership":
				return "membership"
			case "messages":
				return "messages"
			}
		}
		return "system.settings"
	case "content":
		return "content"
	case "presence":
		return "presence"
	case "upload":
		return "system.media"
	case "ai":
		return "ai"
	case "users":
		return "system.users"
	case "membership":
		return "membership"
	case "messages":
		return "messages"
	case "settings":
		return "system.settings"
	case "auth":
		return "auth"
	default:
		return segments[0]
	}
}

func readAuditBody(c *gin.Context) []byte {
	if c.Request.Body == nil {
		return nil
	}
	contentType := c.Request.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		return nil
	}
	if c.Request.ContentLength > maxAuditBytes {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, maxAuditBytes))
	if err != nil {
		return nil
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(raw))
	return raw
}

// sanitizeAuditBody 脱敏密码、验证码、密钥类字段，并截断超长内容
func sanitizeAuditBody(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	var payload any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return truncate(string(raw), maxAuditBody)
	}
	maskSensitive(payload)
	out, err := json.Marshal(payload)
	if err != nil {
		return truncate(string(raw), maxAuditBody)
	}
	return truncate(string(out), maxAuditBody)
}

func maskSensitive(value any) {
	switch typed := value.(type) {
	case map[string]any:
		for key, item := range typed {
			lower := strings.ToLower(key)
			if strings.Contains(lower, "password") || strings.Contains(lower, "secret") ||
				strings.Contains(lower, "token") || strings.Contains(lower, "private_key") ||
				lower == "verify_code" || lower == "sms_code" || lower == "captcha" {
				typed[key] = "***"
				continue
			}
			maskSensitive(item)
		}
	case []any:
		for _, item := range typed {
			maskSensitive(item)
		}
	}
}

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "…"
}
