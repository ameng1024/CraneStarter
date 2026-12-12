package handler

import (
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/messagecenter"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// The public view deliberately excludes staff notes, contact details and identities.
type ticketView struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Content   string    `json:"content"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (h *Handler) RegisterTickets(mine, admin *gin.RouterGroup) {
	mine.GET("", h.myTickets)
	mine.GET("/:id", func(c *gin.Context) {
		var item ticketView
		err := h.sessionDB.WithContext(c.Request.Context()).Model(&model.Feedback{}).
			Select("id,kind,content,status,updated_at").Where("id = ? AND user_id = ?", c.Param("id"), c.GetString("userID")).Take(&item).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "未找到工单")
			return
		}
		if err != nil {
			response.InternalError(c, err)
			return
		}
		c.Header("Cache-Control", "no-store")
		response.Success(c, item)
	})
	mine.GET("/:id/replies", h.conversation(false))
	mine.POST("/:id/replies", h.conversation(false))
	admin.GET("/:id/replies", h.conversation(true))
	admin.POST("/:id/replies", h.conversation(true))
}
func (h *Handler) myTickets(c *gin.Context) {
	var params struct {
		Page int `form:"page" binding:"omitempty,min=1,max=100000"`
	}
	if c.ShouldBindQuery(&params) != nil {
		response.BadRequest(c, "页码无效")
		return
	}
	if params.Page == 0 {
		params.Page = 1
	}
	var items []ticketView
	err := h.sessionDB.WithContext(c.Request.Context()).Model(&model.Feedback{}).Select("id,kind,content,status,updated_at").Where("user_id = ?", c.GetString("userID")).Order("updated_at DESC,id DESC").Limit(21).Offset((params.Page - 1) * 20).Find(&items).Error
	if err != nil {
		response.InternalError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, gin.H{"items": items[:min(len(items), 20)], "more": len(items) > 20})
}

var errNotOpen = errors.New("工单已关闭或未关联用户")

func (h *Handler) conversation(staff bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		id := c.Param("id")
		user := c.GetString("userID")
		var body struct {
			Content string `json:"content" binding:"required,max=1000"`
		}
		write := c.Request.Method == "POST"
		if write && (c.ShouldBindJSON(&body) != nil || strings.TrimSpace(body.Content) == "") {
			response.BadRequest(c, "请填写 1 至 1000 字回复")
			return
		}
		var replies []model.TicketReply
		err := h.sessionDB.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
			q := tx.Where("id = ?", id)
			if !staff {
				q = q.Where("user_id = ?", user)
			}
			if write {
				q = q.Clauses(clause.Locking{Strength: "UPDATE"})
			}
			var f model.Feedback
			if err := q.Take(&f).Error; err != nil {
				return err
			}
			if !write {
				return tx.Where("feedback_id = ?", id).Order("id").Find(&replies).Error
			}
			if f.Status != model.FeedbackStatusPending || f.UserID == nil {
				return errNotOpen
			}
			reply := model.TicketReply{FeedbackID: id, Staff: staff, AuthorID: user, Content: strings.TrimSpace(body.Content)}
			if err := tx.Create(&reply).Error; err != nil {
				return err
			}
			if err := tx.Model(&f).Updates(map[string]any{"updated_at": time.Now(), "waiting_user": staff}).Error; err != nil {
				return err
			}
			if !staff {
				return nil
			}
			return messagecenter.NotifyTicketReply(tx, user, *f.UserID, f.ID)
		})
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			response.NotFound(c, "未找到工单")
		case errors.Is(err, errNotOpen):
			response.BadRequest(c, err.Error())
		case err != nil:
			response.InternalError(c, err)
		case write:
			response.Success(c, nil)
		default:
			response.Success(c, replies)
		}
	}
}
