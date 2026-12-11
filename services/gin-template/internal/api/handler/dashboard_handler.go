package handler

import (
	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// GetBusinessOverview 业务看板概览
// @Summary 业务看板概览
// @Description 用户、在线、付费核心指标与最近 14 天趋势
// @Tags 数据看板
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.DashboardOverviewResponse}
// @Router /api/v1/system/dashboard/overview [get]
func (h *Handler) GetBusinessOverview(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	data, err := h.dashboard.Overview(c.Request.Context())
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, data)
}
