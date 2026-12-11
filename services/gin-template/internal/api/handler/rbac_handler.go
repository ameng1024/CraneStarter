package handler

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// ListRoles 角色列表
// @Summary 角色列表
// @Tags 角色权限
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.ListRolesResponse}
// @Router /api/v1/system/roles [get]
func (h *Handler) ListRoles(c *gin.Context) {
	data, err := h.rbac.ListRoles(c.Request.Context())
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, data)
}

// CreateRole 新建角色
// @Summary 新建角色
// @Tags 角色权限
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.CreateRoleRequest true "角色"
// @Success 200 {object} response.Response{data=dto.RoleResponse}
// @Router /api/v1/system/roles [post]
func (h *Handler) CreateRole(c *gin.Context) {
	req := middleware.MustGetRequest[dto.CreateRoleRequest](c)
	data, err := h.rbac.CreateRole(c.Request.Context(), req)
	if err != nil {
		writeRoleError(c, err)
		return
	}
	response.Success(c, data)
}

// UpdateRole 更新角色
// @Summary 更新角色
// @Tags 角色权限
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "角色ID"
// @Param request body dto.UpdateRoleRequest true "角色"
// @Success 200 {object} response.Response{data=dto.RoleResponse}
// @Router /api/v1/system/roles/{id} [put]
func (h *Handler) UpdateRole(c *gin.Context) {
	req := middleware.MustGetRequest[dto.UpdateRoleRequest](c)
	data, err := h.rbac.UpdateRole(c.Request.Context(), req.ID, req)
	if err != nil {
		writeRoleError(c, err)
		return
	}
	response.Success(c, data)
}

// DeleteRole 删除角色
// @Summary 删除角色
// @Tags 角色权限
// @Produce json
// @Security Bearer
// @Param id path string true "角色ID"
// @Success 200 {object} response.Response
// @Router /api/v1/system/roles/{id} [delete]
func (h *Handler) DeleteRole(c *gin.Context) {
	req := middleware.MustGetRequest[dto.RoleIDRequest](c)
	if err := h.rbac.DeleteRole(c.Request.Context(), req.ID); err != nil {
		writeRoleError(c, err)
		return
	}
	response.Success(c, nil)
}

// SetRolePermissions 覆盖角色权限
// @Summary 设置角色权限
// @Tags 角色权限
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "角色ID"
// @Param request body dto.SetRolePermissionsRequest true "权限点"
// @Success 200 {object} response.Response{data=dto.RoleResponse}
// @Router /api/v1/system/roles/{id}/permissions [put]
func (h *Handler) SetRolePermissions(c *gin.Context) {
	req := middleware.MustGetRequest[dto.SetRolePermissionsRequest](c)
	data, err := h.rbac.SetPermissions(c.Request.Context(), req.ID, req.Permissions)
	if err != nil {
		writeRoleError(c, err)
		return
	}
	response.Success(c, data)
}

// PermissionCatalog 权限点目录
// @Summary 权限点目录 + 角色列表
// @Tags 角色权限
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.PermissionCatalogResponse}
// @Router /api/v1/system/permissions [get]
func (h *Handler) PermissionCatalog(c *gin.Context) {
	data, err := h.rbac.Catalog(c.Request.Context())
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, data)
}

// MyPermissions 当前账号权限
// @Summary 当前登录账号的权限点
// @Tags 角色权限
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.MyPermissionsResponse}
// @Router /api/v1/system/me/permissions [get]
func (h *Handler) MyPermissions(c *gin.Context) {
	data, err := h.rbac.MyPermissions(c.Request.Context(), c.GetString("userRole"))
	if err != nil {
		writeRoleError(c, err)
		return
	}
	response.Success(c, data)
}

func writeRoleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrRoleNotFound):
		response.NotFound(c, "角色不存在")
	case errors.Is(err, service.ErrRoleExists):
		response.BadRequest(c, "角色编码已存在")
	case errors.Is(err, service.ErrRoleReadOnly):
		response.BadRequest(c, "内置角色不可修改")
	case errors.Is(err, service.ErrRoleInUse):
		response.BadRequest(c, trimErrorPrefix(err, "role is in use: "))
	case errors.Is(err, service.ErrRoleInvalid):
		response.BadRequest(c, trimErrorPrefix(err, "role invalid: "))
	default:
		response.InternalError(c, err)
	}
}

// ensureRoleExists 校验用户角色：普通用户或已存在的后台角色，避免写入脏角色导致无法登录
func (h *Handler) ensureRoleExists(c *gin.Context, role string) bool {
	role = strings.TrimSpace(role)
	if role == "" || role == model.RoleUser {
		return true
	}
	if h.rbac == nil {
		return role == model.RoleSystem
	}
	roles, err := h.rbac.RoleOptions(c.Request.Context())
	if err != nil {
		response.InternalError(c, err)
		return false
	}
	for _, item := range roles {
		if item.Code == role {
			return true
		}
	}
	response.BadRequest(c, "角色不存在："+role)
	return false
}
