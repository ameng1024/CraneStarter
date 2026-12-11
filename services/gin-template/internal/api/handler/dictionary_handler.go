package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// ListDictTypes 字典类型列表
// @Summary 字典类型列表
// @Tags 数据字典
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.ListDictTypesResponse}
// @Router /api/v1/system/dicts [get]
func (h *Handler) ListDictTypes(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ListDictTypesRequest](c)
	data, err := h.dictionary.ListTypes(c.Request.Context(), req)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, data)
}

// CreateDictType 新建字典类型
// @Summary 新建字典类型
// @Tags 数据字典
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.CreateDictTypeRequest true "字典类型"
// @Success 200 {object} response.Response{data=dto.DictTypeResponse}
// @Router /api/v1/system/dicts [post]
func (h *Handler) CreateDictType(c *gin.Context) {
	req := middleware.MustGetRequest[dto.CreateDictTypeRequest](c)
	data, err := h.dictionary.CreateType(c.Request.Context(), req)
	if err != nil {
		writeDictError(c, err)
		return
	}
	response.Success(c, data)
}

// UpdateDictType 更新字典类型
// @Summary 更新字典类型
// @Tags 数据字典
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "字典ID"
// @Param request body dto.UpdateDictTypeRequest true "字典类型"
// @Success 200 {object} response.Response{data=dto.DictTypeResponse}
// @Router /api/v1/system/dicts/{id} [put]
func (h *Handler) UpdateDictType(c *gin.Context) {
	req := middleware.MustGetRequest[dto.UpdateDictTypeRequest](c)
	data, err := h.dictionary.UpdateType(c.Request.Context(), req.ID, req)
	if err != nil {
		writeDictError(c, err)
		return
	}
	response.Success(c, data)
}

// DeleteDictType 删除字典类型
// @Summary 删除字典类型
// @Tags 数据字典
// @Produce json
// @Security Bearer
// @Param id path string true "字典ID"
// @Success 200 {object} response.Response
// @Router /api/v1/system/dicts/{id} [delete]
func (h *Handler) DeleteDictType(c *gin.Context) {
	req := middleware.MustGetRequest[dto.DictTypeIDRequest](c)
	if err := h.dictionary.DeleteType(c.Request.Context(), req.ID); err != nil {
		writeDictError(c, err)
		return
	}
	response.Success(c, nil)
}

// ListDictItems 字典项列表
// @Summary 字典项列表
// @Tags 数据字典
// @Produce json
// @Security Bearer
// @Param code path string true "字典编码"
// @Success 200 {object} response.Response{data=dto.ListDictItemsResponse}
// @Router /api/v1/system/dicts/{code}/items [get]
func (h *Handler) ListDictItems(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ListDictItemsRequest](c)
	data, err := h.dictionary.ListItems(c.Request.Context(), req)
	if err != nil {
		writeDictError(c, err)
		return
	}
	response.Success(c, data)
}

// CreateDictItem 新建字典项
// @Summary 新建字典项
// @Tags 数据字典
// @Accept json
// @Produce json
// @Security Bearer
// @Param code path string true "字典编码"
// @Param request body dto.CreateDictItemRequest true "字典项"
// @Success 200 {object} response.Response{data=dto.DictItemResponse}
// @Router /api/v1/system/dicts/{code}/items [post]
func (h *Handler) CreateDictItem(c *gin.Context) {
	req := middleware.MustGetRequest[dto.CreateDictItemRequest](c)
	data, err := h.dictionary.CreateItem(c.Request.Context(), req)
	if err != nil {
		writeDictError(c, err)
		return
	}
	response.Success(c, data)
}

// UpdateDictItem 更新字典项
// @Summary 更新字典项
// @Tags 数据字典
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "字典项ID"
// @Param request body dto.UpdateDictItemRequest true "字典项"
// @Success 200 {object} response.Response{data=dto.DictItemResponse}
// @Router /api/v1/system/dict-items/{id} [put]
func (h *Handler) UpdateDictItem(c *gin.Context) {
	req := middleware.MustGetRequest[dto.UpdateDictItemRequest](c)
	data, err := h.dictionary.UpdateItem(c.Request.Context(), req.ID, req)
	if err != nil {
		writeDictError(c, err)
		return
	}
	response.Success(c, data)
}

// DeleteDictItem 删除字典项
// @Summary 删除字典项
// @Tags 数据字典
// @Produce json
// @Security Bearer
// @Param id path string true "字典项ID"
// @Success 200 {object} response.Response
// @Router /api/v1/system/dict-items/{id} [delete]
func (h *Handler) DeleteDictItem(c *gin.Context) {
	req := middleware.MustGetRequest[dto.DictItemIDRequest](c)
	if err := h.dictionary.DeleteItem(c.Request.Context(), req.ID); err != nil {
		writeDictError(c, err)
		return
	}
	response.Success(c, nil)
}

// GetPublicDict 公开字典（App / 官网读取枚举）
// @Summary 公开字典
// @Tags 数据字典
// @Produce json
// @Param code path string true "字典编码"
// @Success 200 {object} response.Response{data=dto.PublicDictResponse}
// @Router /api/v1/dicts/{code} [get]
func (h *Handler) GetPublicDict(c *gin.Context) {
	req := middleware.MustGetRequest[dto.PublicDictRequest](c)
	data, err := h.dictionary.PublicDict(c.Request.Context(), req.Code)
	if err != nil {
		writeDictError(c, err)
		return
	}
	response.Success(c, data)
}

func writeDictError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrDictNotFound), errors.Is(err, service.ErrDictItemMiss):
		response.NotFound(c, "字典不存在")
	case errors.Is(err, service.ErrDictExists):
		response.BadRequest(c, "字典编码已存在")
	case errors.Is(err, service.ErrDictReadOnly):
		response.BadRequest(c, "内置字典不可删除")
	case errors.Is(err, service.ErrDictItemDup):
		response.BadRequest(c, "同一个字典下的值不能重复")
	case errors.Is(err, service.ErrDictInvalid):
		response.BadRequest(c, trimErrorPrefix(err, "dictionary invalid: "))
	default:
		response.InternalError(c, err)
	}
}
