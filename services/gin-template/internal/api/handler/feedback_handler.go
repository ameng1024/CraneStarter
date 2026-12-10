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

// CreateFeedback 提交意见反馈
// @Summary 提交意见反馈
// @Description 各端用户提交反馈；登录用户自动关联账号，游客也可提交
// @Tags 意见反馈
// @Accept json
// @Produce json
// @Param request body dto.CreateFeedbackRequest true "反馈内容"
// @Success 200 {object} response.Response{data=dto.CreateFeedbackResponse}
// @Router /api/v1/feedback [post]
func (h *Handler) CreateFeedback(c *gin.Context) {
	req := middleware.MustGetRequest[dto.CreateFeedbackRequest](c)

	data, err := h.feedbackService.Create(c.Request.Context(), c.GetString("userID"), req)
	if err != nil {
		writeFeedbackError(c, err)
		return
	}
	response.Success(c, data)
}

// ListFeedbacks 获取反馈列表
// @Summary 意见反馈列表
// @Description 后台按状态、类型、来源、关键词筛选反馈
// @Tags 意见反馈
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=dto.FeedbackListResponse}
// @Router /api/v1/system/feedbacks [get]
func (h *Handler) ListFeedbacks(c *gin.Context) {
	req := middleware.MustGetRequest[dto.ListFeedbacksRequest](c)

	data, err := h.feedbackService.List(c.Request.Context(), req)
	if err != nil {
		writeFeedbackError(c, err)
		return
	}
	response.Success(c, data)
}

// GetFeedback 获取反馈详情
// @Summary 意见反馈详情
// @Tags 意见反馈
// @Produce json
// @Security Bearer
// @Param id path string true "反馈 ID"
// @Success 200 {object} response.Response{data=dto.FeedbackResponse}
// @Router /api/v1/system/feedbacks/{id} [get]
func (h *Handler) GetFeedback(c *gin.Context) {
	req := middleware.MustGetRequest[dto.FeedbackIDRequest](c)

	data, err := h.feedbackService.Get(c.Request.Context(), req.ID)
	if err != nil {
		writeFeedbackError(c, err)
		return
	}
	response.Success(c, data)
}

// HandleFeedback 标记反馈已处理
// @Summary 处理意见反馈
// @Description 将待处理反馈标记为已处理，可附内部处理备注
// @Tags 意见反馈
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "反馈 ID"
// @Param request body dto.HandleFeedbackRequest true "处理结果"
// @Success 200 {object} response.Response{data=dto.FeedbackResponse}
// @Router /api/v1/system/feedbacks/{id} [patch]
func (h *Handler) HandleFeedback(c *gin.Context) {
	req := middleware.MustGetRequest[dto.HandleFeedbackRequest](c)
	id := c.Param("id")

	data, err := h.feedbackService.Handle(c.Request.Context(), id, c.GetString("username"), req)
	if err != nil {
		writeFeedbackError(c, err)
		return
	}
	response.Success(c, data)
}

func writeFeedbackError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrFeedbackNotFound):
		response.NotFound(c, "反馈不存在")
	case errors.Is(err, service.ErrFeedbackAlreadyHandled):
		response.Error(c, 409, "该反馈已处理，请勿重复操作")
	case errors.Is(err, service.ErrFeedbackInvalid):
		message := strings.TrimPrefix(err.Error(), "feedback invalid: ")
		response.BadRequest(c, message)
	default:
		response.InternalError(c, err)
	}
}
