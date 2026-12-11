package handler

import (
	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// ListAuditLogs 审计日志列表
// @Summary 审计日志列表
// @Description 后台写操作与登录记录，支持模块、动作、操作人、关键字与时间范围筛选
// @Tags 操作审计
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.AuditLogListResponse}
// @Router /api/v1/system/audit-logs [get]
func (h *Handler) ListAuditLogs(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ListAuditLogsRequest](c)
	data, err := h.audit.List(c.Request.Context(), req)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, data)
}
