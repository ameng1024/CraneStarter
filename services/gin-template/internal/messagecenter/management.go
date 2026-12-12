package messagecenter

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

func (s *Service) management(g *gin.RouterGroup) {
	g.GET("/templates", func(c *gin.Context) {
		var items []model.MessageTemplate
		if err := s.db.WithContext(c.Request.Context()).Order("updated_at DESC").Find(&items).Error; err != nil {
			response.InternalError(c, err)
			return
		}
		response.Success(c, items)
	})
	g.POST("/templates", s.saveTemplate)
	g.PUT("/templates/:id", s.saveTemplate)
	g.DELETE("/templates/:id", func(c *gin.Context) {
		if model.IsTicketTemplate(c.Param("id")) {
			response.BadRequest(c, "系统模板不可删除")
			return
		}
		if err := s.db.WithContext(c.Request.Context()).Where("id = ?", c.Param("id")).Delete(&model.MessageTemplate{}).Error; err != nil {
			response.InternalError(c, err)
			return
		}
		response.Success(c, nil)
	})
	g.GET("/deliveries", s.deliveries)
	g.GET("/deliveries/summary", func(c *gin.Context) {
		var count int64
		if err := s.db.WithContext(c.Request.Context()).Model(&model.MessageDelivery{}).Where(reviewFilter).Count(&count).Error; err != nil {
			response.InternalError(c, err)
			return
		}
		response.Success(c, gin.H{"unverified": count})
	})
	g.POST("/deliveries/verify", s.verifyDelivery)
}

func (s *Service) saveTemplate(c *gin.Context) {
	var req struct {
		Name    string `json:"name" binding:"required,max=60"`
		Title   string `json:"title" binding:"required,max=120"`
		Content string `json:"content" binding:"required,max=8000"`
		Email   bool   `json:"email"`
		SMS     bool   `json:"sms"`
	}
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "模板参数不正确")
		return
	}
	t := model.MessageTemplate{ID: c.Param("id"), Name: strings.TrimSpace(req.Name), Title: strings.TrimSpace(req.Title), Content: strings.TrimSpace(req.Content), Email: req.Email, SMS: req.SMS}
	if t.Name == "" || t.Title == "" || t.Content == "" {
		response.BadRequest(c, "请填写模板名称、标题和正文")
		return
	}
	if model.IsTicketTemplate(t.ID) {
		if strings.Contains(t.Title+t.Content, "{{") {
			response.BadRequest(c, "自动提醒请使用固定文案")
			return
		}
		if t.Email && (s.mail == nil || !s.mail.Enabled()) || t.SMS && (s.sms == nil || !s.sms.Enabled()) {
			response.BadRequest(c, "提醒渠道尚未配置")
			return
		}
	}
	db := s.db.WithContext(c.Request.Context())
	var result *gorm.DB
	if t.ID == "" {
		t.ID = uuid.NewString()
		result = db.Clauses(clause.OnConflict{DoNothing: true}).Create(&t)
		if result.Error == nil && result.RowsAffected == 0 {
			response.BadRequest(c, "模板名称已存在")
			return
		}
	} else {
		result = db.Model(&t).Select("Name", "Title", "Content", "Email", "SMS", "UpdatedAt").Updates(&t)
		if result.Error == nil && result.RowsAffected == 0 {
			response.NotFound(c, "模板不存在")
			return
		}
	}
	if result.Error != nil {
		if strings.Contains(result.Error.Error(), "23505") || strings.Contains(result.Error.Error(), "UNIQUE constraint") {
			response.BadRequest(c, "模板名称已存在")
			return
		}
		response.InternalError(c, result.Error)
		return
	}
	response.Success(c, t)
}

func (s *Service) deliveries(c *gin.Context) {
	var req struct {
		Page      int    `form:"page" binding:"omitempty,min=1,max=100000"`
		Channel   string `form:"channel" binding:"omitempty,oneof=email sms"`
		Status    string `form:"status" binding:"omitempty,oneof=pending sending submitted skipped failed unknown"`
		Review    bool   `form:"review"`
		MessageID string `form:"message_id" binding:"omitempty,uuid"`
	}
	if c.ShouldBindQuery(&req) != nil {
		response.BadRequest(c, "查询条件无效")
		return
	}
	q := s.db.WithContext(c.Request.Context()).Table("message_deliveries AS d").Joins("JOIN messages AS m ON m.id = d.message_id")
	if req.Review {
		q = q.Where(reviewFilter)
	}
	if req.Channel != "" {
		q = q.Where("d.channel = ?", req.Channel)
	}
	if req.Status != "" {
		q = q.Where("d.status = ?", req.Status)
	}
	if req.MessageID != "" {
		q = q.Where("d.message_id = ?", req.MessageID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		response.InternalError(c, err)
		return
	}
	var items []struct {
		MessageID    string     `json:"message_id"`
		Title        string     `json:"title"`
		UserID       string     `json:"user_id"`
		Channel      string     `json:"channel"`
		Status       string     `json:"status"`
		Reason       string     `json:"reason"`
		Verification string     `json:"verification"`
		VerifiedAt   *time.Time `json:"verified_at"`
		UpdatedAt    time.Time  `json:"updated_at"`
	}
	if err := q.Select("d.message_id,m.title,d.user_id,d.channel,d.status,d.reason,d.verification,d.verified_at,d.updated_at").Order("d.updated_at DESC,d.message_id,d.user_id,d.channel").Offset((max(1, req.Page) - 1) * 20).Limit(20).Scan(&items).Error; err != nil {
		response.InternalError(c, err)
		return
	}
	var counts []deliveryCount
	if err := s.db.WithContext(c.Request.Context()).Model(&model.MessageDelivery{}).Where("created_at >= ?", time.Now().Add(-24*time.Hour)).Select("channel,status,COUNT(*) AS count").Group("channel,status").Order("channel,status").Scan(&counts).Error; err != nil {
		response.InternalError(c, err)
		return
	}
	response.Success(c, gin.H{"total": total, "items": items, "counts": counts})
}

// NotifyTicketReply joins the caller's transaction. No private conversation text
// is copied into the publication log or forwarded to external providers.
func NotifyTicketReply(tx *gorm.DB, author, recipient, ticketID string) error {
	return ticketNotice(tx, author, recipient, ticketID, model.DefaultTicketTemplate())
}
func NotifyTicketClosed(tx *gorm.DB, feedback *model.Feedback) error {
	if feedback.UserID == nil || *feedback.UserID == "" {
		return nil
	}
	return ticketNotice(tx, feedback.HandledBy, *feedback.UserID, feedback.ID, model.ClosedTicketTemplate())
}
func ticketNotice(tx *gorm.DB, author, recipient, ticketID string, t model.MessageTemplate) error {
	var templates []model.MessageTemplate
	if err := tx.Where("id = ?", t.ID).Limit(1).Find(&templates).Error; err != nil {
		return err
	}
	if len(templates) > 0 {
		t = templates[0]
	}
	msg := model.Message{ID: uuid.NewString(), TicketID: ticketID, Kind: kindMessage, Audience: audienceSelected, Title: t.Title, Content: t.Content, CreatedBy: author}
	if err := tx.Create(&msg).Error; err != nil {
		return err
	}
	if err := tx.Create(&model.MessageReceipt{MessageID: msg.ID, UserID: recipient}).Error; err != nil {
		return err
	}
	for channel, enabled := range map[string]bool{channelEmail: t.Email, channelSMS: t.SMS} {
		if enabled {
			if err := tx.Create(&model.MessageDelivery{MessageID: msg.ID, UserID: recipient, Channel: channel, Status: deliveryPending}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

const reviewFilter = "status IN ('failed','unknown') AND verification = ''"

// Manual verification never changes the channel status, its timestamp or the send queue.
func (s *Service) verifyDelivery(c *gin.Context) {
	var in struct {
		MessageID string `json:"message_id" binding:"required,max=36"`
		UserID    string `json:"user_id" binding:"required,max=36"`
		Channel   string `json:"channel" binding:"oneof=email sms"`
		Result    string `json:"result" binding:"oneof=received undelivered"`
	}
	if c.ShouldBindJSON(&in) != nil {
		response.BadRequest(c, "请填写核对结果")
		return
	}
	r := s.db.WithContext(c.Request.Context()).Model(&model.MessageDelivery{}).
		Where("message_id = ? AND user_id = ? AND channel = ?", in.MessageID, in.UserID, in.Channel).
		Where(reviewFilter).UpdateColumns(map[string]any{"verification": in.Result, "verified_at": time.Now(), "verified_by": c.GetString("userID")})
	if r.Error != nil {
		response.InternalError(c, r.Error)
		return
	}
	if r.RowsAffected == 0 {
		response.BadRequest(c, "该记录已核对或状态已变化，请刷新")
		return
	}
	response.Success(c, nil)
}
