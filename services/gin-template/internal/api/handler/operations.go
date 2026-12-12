package handler

import (
	"context"

	"aurvis.cn/crane-starter/gin-template/internal/hostmonitor"
	"aurvis.cn/crane-starter/gin-template/internal/operations"
	"aurvis.cn/crane-starter/gin-template/pkg/mail"
)

func (h *Handler) StartOperations(ctx context.Context, monitor *hostmonitor.Monitor, sender mail.Sender) error {
	s := operations.New(h.sessionDB, monitor, sender)
	if m := h.membership; m != nil {
		s.Add("orders", "关闭超时订单", 1, m.ExpirePendingOrders)
		s.Add("entitlements", "检查权益到期", 10, m.ExpireEntitlements)
		s.Add("apple", "苹果通知补偿", 2, m.RequeuePendingNotifications)
	}
	if h.presence != nil && h.presence.Service() != nil {
		s.Add("presence", "清理在线会话索引", 5, func(ctx context.Context) error { _, err := h.presence.Service().RunCleanup(ctx); return err })
	}
	h.Operations = s
	return s.Start(ctx)
}
