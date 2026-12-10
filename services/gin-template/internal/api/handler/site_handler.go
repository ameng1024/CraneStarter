package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// ListSiteAssets 站点素材列表
// @Summary 站点素材列表
// @Description 分页查询 Banner / UG，支持展位、类型、关键词与状态筛选
// @Tags 站点管理
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.SiteAssetListResponse}
// @Router /api/v1/site/assets [get]
func (h *Handler) ListSiteAssets(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ListSiteAssetsRequest](c)

	data, err := h.siteAssetService.List(c.Request.Context(), req)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, data)
}

// CreateSiteAsset 新建站点素材
// @Summary 新建站点素材
// @Tags 站点管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.CreateSiteAssetRequest true "素材配置"
// @Success 200 {object} response.Response{data=dto.SiteAssetResponse}
// @Router /api/v1/site/assets [post]
func (h *Handler) CreateSiteAsset(c *gin.Context) {
	req := middleware.MustGetRequest[dto.CreateSiteAssetRequest](c)

	data, err := h.siteAssetService.Create(c.Request.Context(), req)
	if err != nil {
		writeSiteAssetError(c, err)
		return
	}
	response.Success(c, data)
}

// UpdateSiteAsset 更新站点素材
// @Summary 更新站点素材
// @Tags 站点管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "素材ID"
// @Param request body dto.UpdateSiteAssetRequest true "素材配置"
// @Success 200 {object} response.Response{data=dto.SiteAssetResponse}
// @Router /api/v1/site/assets/{id} [put]
func (h *Handler) UpdateSiteAsset(c *gin.Context) {
	req := middleware.MustGetRequest[dto.UpdateSiteAssetRequest](c)

	data, err := h.siteAssetService.Update(c.Request.Context(), req.ID, req)
	if err != nil {
		writeSiteAssetError(c, err)
		return
	}
	response.Success(c, data)
}

// DeleteSiteAsset 删除站点素材
// @Summary 删除站点素材
// @Tags 站点管理
// @Produce json
// @Security Bearer
// @Param id path string true "素材ID"
// @Success 200 {object} response.Response
// @Router /api/v1/site/assets/{id} [delete]
func (h *Handler) DeleteSiteAsset(c *gin.Context) {
	req := middleware.MustGetRequest[dto.SiteAssetIDRequest](c)

	if err := h.siteAssetService.Delete(c.Request.Context(), req.ID); err != nil {
		writeSiteAssetError(c, err)
		return
	}
	response.Success(c, nil)
}

// GetSitePlacement 获取展位素材（App 端公开接口）
// @Summary 获取展位素材
// @Description 返回指定展位下已上线的 Banner 与 UG，供 App 端渲染
// @Tags 站点管理
// @Produce json
// @Param position path string true "展位标识，如 activity / home"
// @Success 200 {object} response.Response{data=dto.SitePlacementResponse}
// @Router /api/v1/site/placements/{position} [get]
func (h *Handler) GetSitePlacement(c *gin.Context) {
	req := middleware.MustGetRequest[dto.SitePlacementRequest](c)

	data, err := h.siteAssetService.GetPlacement(c.Request.Context(), req.Position)
	if err != nil {
		writeSiteAssetError(c, err)
		return
	}
	response.Success(c, data)
}

func writeSiteAssetError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrSiteAssetNotFound):
		response.NotFound(c, "站点素材不存在")
	case errors.Is(err, service.ErrSiteAssetInvalid):
		message := err.Error()
		if idx := len("site asset invalid: "); len(message) > idx {
			message = message[idx:]
		}
		response.BadRequest(c, message)
	default:
		response.InternalError(c, err)
	}
}
