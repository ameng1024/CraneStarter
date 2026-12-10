package handler

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// ListAppVersionPolicies 获取 App 版本策略
// @Summary App 版本策略列表
// @Description 返回 iOS / Android / 鸿蒙的最低支持版本与强制更新配置
// @Tags 系统管理
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.AppVersionPolicyListResponse}
// @Router /api/v1/system/app-versions [get]
func (h *Handler) ListAppVersionPolicies(c *gin.Context) {
	data, err := h.appVersionService.List(c.Request.Context())
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, data)
}

// UpdateAppVersionPolicy 更新 App 版本策略
// @Summary 更新版本策略
// @Description 配置指定平台的最低支持版本、最新版本与下载地址
// @Tags 系统管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param platform path string true "平台：ios / android / harmonyos"
// @Param request body dto.UpdateAppVersionPolicyRequest true "版本策略"
// @Success 200 {object} response.Response{data=dto.AppVersionPolicyResponse}
// @Router /api/v1/system/app-versions/{platform} [put]
func (h *Handler) UpdateAppVersionPolicy(c *gin.Context) {
	req := middleware.MustGetRequest[dto.UpdateAppVersionPolicyRequest](c)

	data, err := h.appVersionService.Update(c.Request.Context(), req)
	if err != nil {
		writeAppVersionError(c, err)
		return
	}
	response.Success(c, data)
}

// CheckAppVersion App 启动时检查版本
// @Summary 检查 App 版本
// @Description 当前版本低于最低支持版本时返回 force_update=true；低于最新版本时返回 has_update=true
// @Tags App 版本
// @Produce json
// @Param platform query string true "平台：ios / android / harmonyos"
// @Param version query string true "当前版本，如 1.2.3"
// @Success 200 {object} response.Response{data=dto.AppUpdateCheckResponse}
// @Router /api/v1/app/version/check [get]
func (h *Handler) CheckAppVersion(c *gin.Context) {
	req := middleware.MustGetRequest[dto.CheckAppVersionRequest](c)

	data, err := h.appVersionService.Check(c.Request.Context(), req.Platform, req.Version)
	if err != nil {
		writeAppVersionError(c, err)
		return
	}
	response.Success(c, data)
}

func writeAppVersionError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrAppVersionInvalid) {
		message := err.Error()
		if idx := len("app version policy invalid: "); len(message) > idx {
			message = strings.TrimPrefix(message[idx:], "app version policy invalid: ")
		}
		response.BadRequest(c, message)
		return
	}
	response.InternalError(c, err)
}
