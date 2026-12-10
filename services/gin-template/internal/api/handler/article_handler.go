package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// ListArticles 文章列表
// @Summary 文章列表
// @Description 分页查询文章，支持关键词、分类与状态筛选
// @Tags 文章管理
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.ArticleListResponse}
// @Router /api/v1/content/articles [get]
func (h *Handler) ListArticles(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ListArticlesRequest](c)

	data, err := h.articleService.ListArticles(c.Request.Context(), req)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, data)
}

// GetArticle 文章详情
// @Summary 文章详情
// @Tags 文章管理
// @Produce json
// @Security Bearer
// @Param id path string true "文章ID"
// @Success 200 {object} response.Response{data=dto.ArticleResponse}
// @Router /api/v1/content/articles/{id} [get]
func (h *Handler) GetArticle(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ArticleIDRequest](c)

	data, err := h.articleService.GetArticle(c.Request.Context(), req.ID)
	if err != nil {
		writeArticleError(c, err)
		return
	}
	response.Success(c, data)
}

// CreateArticle 新建文章
// @Summary 新建文章
// @Tags 文章管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.CreateArticleRequest true "文章内容"
// @Success 200 {object} response.Response{data=dto.ArticleResponse}
// @Router /api/v1/content/articles [post]
func (h *Handler) CreateArticle(c *gin.Context) {
	req := middleware.MustGetRequest[dto.CreateArticleRequest](c)
	userID := c.GetString("userID")

	data, err := h.articleService.CreateArticle(c.Request.Context(), userID, req)
	if err != nil {
		writeArticleError(c, err)
		return
	}
	response.Success(c, data)
}

// UpdateArticle 更新文章
// @Summary 更新文章
// @Tags 文章管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "文章ID"
// @Param request body dto.UpdateArticleRequest true "文章内容"
// @Success 200 {object} response.Response{data=dto.ArticleResponse}
// @Router /api/v1/content/articles/{id} [put]
func (h *Handler) UpdateArticle(c *gin.Context) {
	req := middleware.MustGetRequest[dto.UpdateArticleRequest](c)

	data, err := h.articleService.UpdateArticle(c.Request.Context(), req.ID, req)
	if err != nil {
		writeArticleError(c, err)
		return
	}
	response.Success(c, data)
}

// DeleteArticle 删除文章
// @Summary 删除文章
// @Tags 文章管理
// @Produce json
// @Security Bearer
// @Param id path string true "文章ID"
// @Success 200 {object} response.Response
// @Router /api/v1/content/articles/{id} [delete]
func (h *Handler) DeleteArticle(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ArticleIDRequest](c)

	if err := h.articleService.DeleteArticle(c.Request.Context(), req.ID); err != nil {
		writeArticleError(c, err)
		return
	}
	response.Success(c, nil)
}

// ListArticleCategories 分类列表
// @Summary 文章分类列表
// @Tags 文章管理
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=[]dto.CategoryResponse}
// @Router /api/v1/content/categories [get]
func (h *Handler) ListArticleCategories(c *gin.Context) {
	data, err := h.articleService.ListCategories(c.Request.Context())
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, data)
}

// CreateArticleCategory 新建分类
// @Summary 新建文章分类
// @Tags 文章管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.CategoryRequest true "分类信息"
// @Success 200 {object} response.Response{data=dto.CategoryResponse}
// @Router /api/v1/content/categories [post]
func (h *Handler) CreateArticleCategory(c *gin.Context) {
	req := middleware.MustGetRequest[dto.CategoryRequest](c)

	data, err := h.articleService.CreateCategory(c.Request.Context(), req)
	if err != nil {
		writeArticleError(c, err)
		return
	}
	response.Success(c, data)
}

// UpdateArticleCategory 更新分类
// @Summary 更新文章分类
// @Tags 文章管理
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "分类ID"
// @Param request body dto.UpdateCategoryRequest true "分类信息"
// @Success 200 {object} response.Response{data=dto.CategoryResponse}
// @Router /api/v1/content/categories/{id} [put]
func (h *Handler) UpdateArticleCategory(c *gin.Context) {
	req := middleware.MustGetRequest[dto.UpdateCategoryRequest](c)

	data, err := h.articleService.UpdateCategory(c.Request.Context(), req.ID, req)
	if err != nil {
		writeArticleError(c, err)
		return
	}
	response.Success(c, data)
}

// DeleteArticleCategory 删除分类
// @Summary 删除文章分类
// @Tags 文章管理
// @Produce json
// @Security Bearer
// @Param id path string true "分类ID"
// @Success 200 {object} response.Response
// @Router /api/v1/content/categories/{id} [delete]
func (h *Handler) DeleteArticleCategory(c *gin.Context) {
	req := middleware.MustGetRequest[dto.CategoryIDRequest](c)

	if err := h.articleService.DeleteCategory(c.Request.Context(), req.ID); err != nil {
		writeArticleError(c, err)
		return
	}
	response.Success(c, nil)
}

func writeArticleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrArticleNotFound):
		response.NotFound(c, "文章不存在")
	case errors.Is(err, service.ErrCategoryNotFound):
		response.BadRequest(c, "文章分类不存在")
	case errors.Is(err, service.ErrCategoryExists):
		response.BadRequest(c, "分类名称已存在")
	case errors.Is(err, service.ErrCategoryInUse):
		response.BadRequest(c, "该分类下还有文章，无法删除")
	default:
		response.InternalError(c, err)
	}
}
