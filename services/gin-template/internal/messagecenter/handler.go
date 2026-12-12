package messagecenter

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// Register expects an authenticated group and a separate administrator group.
func (s *Service) Register(inbox, admin *gin.RouterGroup) {
	inbox.GET("", s.getInbox)
	inbox.GET("/:id", s.getMessage)
	inbox.PATCH("/read-all", s.readAll)
	inbox.PATCH("/:id/read", s.readMessage)
	s.management(admin)
	admin.GET("/channels", func(c *gin.Context) { response.Success(c, s.availableChannels()) })
	admin.GET("", s.getPublications)
	admin.POST("", s.publishMessage)
}

// @Summary 我的收件箱
// @Tags 消息中心
// @Produce json
// @Security Bearer
// @Param summary query bool false "只返回摘要"
// @Param status query string false "read 或 unread"
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} response.Response{data=inboxResult}
// @Router /api/v1/messages [get]
func (s *Service) getInbox(c *gin.Context) {
	var req inboxQuery
	if c.ShouldBindQuery(&req) != nil {
		response.BadRequest(c, "消息列表参数无效")
		return
	}
	c.Header("Cache-Control", "no-store")
	result, err := s.inbox(c.Request.Context(), c.GetString("userID"), req)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, result)
}

// @Summary 消息详情
// @Tags 消息中心
// @Produce json
// @Security Bearer
// @Param id path string true "消息 ID"
// @Success 200 {object} response.Response{data=inboxMessage}
// @Router /api/v1/messages/{id} [get]
func (s *Service) getMessage(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "消息 ID 无效")
		return
	}
	c.Header("Cache-Control", "no-store")
	message, err := s.inboxDetail(c.Request.Context(), c.GetString("userID"), id.String())
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.NotFound(c, "消息不存在")
		return
	}
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, message)
}

func (s *Service) readMessage(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "消息 ID 无效")
		return
	}
	err = s.markRead(c.Request.Context(), c.GetString("userID"), id.String())
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.NotFound(c, "消息不存在")
		return
	}
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, nil)
}

func (s *Service) readAll(c *gin.Context) {
	if err := s.markAllRead(c.Request.Context(), c.GetString("userID")); err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, nil)
}

func (s *Service) getPublications(c *gin.Context) {
	var page pagination
	if c.ShouldBindQuery(&page) != nil {
		response.BadRequest(c, "发布记录参数无效")
		return
	}
	c.Header("Cache-Control", "no-store")
	result, err := s.published(c.Request.Context(), page)
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, result)
}

func (s *Service) publishMessage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 96*1024)
	var req publishRequest
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "请检查消息类型、标题、正文和收件人")
		return
	}
	result, err := s.publish(c.Request.Context(), c.GetString("userID"), req)
	switch {
	case errors.Is(err, errInvalidMessage), errors.Is(err, errInvalidRecipient), errors.Is(err, errChannelDisabled):
		response.BadRequest(c, err.Error())
	case errors.Is(err, errAlreadyPublished):
		response.Error(c, http.StatusConflict, err.Error())
	case err != nil:
		response.InternalError(c, err)
	default:
		response.Success(c, result)
	}
}
