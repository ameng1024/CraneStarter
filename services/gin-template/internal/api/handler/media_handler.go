package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// ListMedia 媒体素材列表
// @Summary 媒体素材列表
// @Tags 媒体素材
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.ListMediaResponse}
// @Router /api/v1/system/media [get]
func (h *Handler) ListMedia(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ListMediaRequest](c)
	data, err := h.media.List(c.Request.Context(), req)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, data)
}

// DeleteMedia 删除媒体素材记录
// @Summary 删除媒体素材（只删记录，不删对象存储文件）
// @Tags 媒体素材
// @Produce json
// @Security Bearer
// @Param id path string true "素材ID"
// @Success 200 {object} response.Response
// @Router /api/v1/system/media/{id} [delete]
func (h *Handler) DeleteMedia(c *gin.Context) {
	req := middleware.MustGetRequest[dto.MediaIDRequest](c)
	if err := h.media.Delete(c.Request.Context(), req.ID); err != nil {
		if errors.Is(err, service.ErrMediaNotFound) {
			response.NotFound(c, "素材不存在")
			return
		}
		response.InternalError(c, err)
		return
	}
	response.Success(c, nil)
}
