package handler

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/presence"
)

// newPresenceHandler 把在线状态的 HTTP 层组装起来。
//
// 用户身份沿用 Auth 中间件写进上下文的 userID（字符串 UUID），
// 后台接口的 AdminOnly 由路由层挂载，这里不再重复加中间件。
func newPresenceHandler(svc *presence.Service) *presence.Handler {
	return presence.NewHandler(svc, presence.HandlerOptions{
		UIDFunc: func(c *gin.Context) (string, bool) {
			v, exists := c.Get("userID")
			if !exists {
				return "", false
			}
			uid, ok := v.(string)
			if !ok || uid == "" {
				return "", false
			}
			return uid, true
		},
	})
}

// Presence 返回在线状态的 HTTP 处理器，供路由层挂载。
func (h *Handler) Presence() *presence.Handler {
	return h.presence
}

// StartPresenceSampler 启动在线人数历史采样：每 interval 落一个点，供后台画 24 小时曲线。
func (h *Handler) StartPresenceSampler(ctx context.Context, interval time.Duration) {
	if h.presence == nil {
		return
	}
	go h.presence.Service().RunSamplerLoop(ctx, interval)
}

// StartPresenceCleanup 启动索引清理协程（清理 Redis 里已过期会话的索引残留）。
func (h *Handler) StartPresenceCleanup(ctx context.Context, interval time.Duration) {
	if h.presence == nil {
		return
	}
	go h.presence.Service().RunCleanupLoop(ctx, interval)
}
