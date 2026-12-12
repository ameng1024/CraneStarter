package messagecenter

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/mail"
)

const (
	kindMessage      = "message"
	kindAnnouncement = "announcement"
	audienceAll      = "all"
	audienceSelected = "selected"
	channelEmail     = "email"
	channelSMS       = "sms"
)

var (
	errInvalidMessage   = errors.New("请填写有效的标题、正文和发送范围")
	errInvalidRecipient = errors.New("选择的用户已禁用、不存在，或没有可用的收件人")
	errChannelDisabled  = errors.New("所选邮件或短信渠道尚未配置")
	errAlreadyPublished = errors.New("该消息已发布，请查看发布记录")
)

type SMSSender interface {
	Enabled() bool
	Send(phone string) error
}

type Service struct {
	db   *gorm.DB
	mail mail.Sender
	sms  SMSSender
}

func New(db *gorm.DB, mailer mail.Sender, sms SMSSender) *Service {
	return &Service{db: db, mail: mailer, sms: sms}
}

type channels struct {
	Email bool `json:"email"`
	SMS   bool `json:"sms"`
}

func (s *Service) availableChannels() channels {
	return channels{Email: s.mail.Enabled(), SMS: s.sms.Enabled()}
}

type publishRequest struct {
	ID       string   `json:"id" binding:"required,uuid"`
	Kind     string   `json:"kind" binding:"required,oneof=message announcement"`
	Audience string   `json:"audience" binding:"required,oneof=all selected"`
	Title    string   `json:"title" binding:"required,max=120"`
	Content  string   `json:"content" binding:"required,max=8000"`
	UserIDs  []string `json:"user_ids" binding:"max=100,dive,uuid"`
	Channels channels `json:"channels"`
}

type publishResult struct {
	ID             string `json:"id"`
	RecipientCount int64  `json:"recipient_count"`
}

func (s *Service) publish(ctx context.Context, author string, req publishRequest) (publishResult, error) {
	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	id, err := uuid.Parse(req.ID)
	if err != nil || title == "" || content == "" || utf8.RuneCountInString(title) > 120 || utf8.RuneCountInString(content) > 8000 {
		return publishResult{}, errInvalidMessage
	}
	if req.Kind != kindMessage && req.Kind != kindAnnouncement {
		return publishResult{}, errInvalidMessage
	}
	switch req.Audience {
	case audienceAll:
		if req.Kind != kindAnnouncement || len(req.UserIDs) != 0 {
			return publishResult{}, errInvalidMessage
		}
	case audienceSelected:
		if len(req.UserIDs) == 0 || len(req.UserIDs) > 100 {
			return publishResult{}, errInvalidMessage
		}
	default:
		return publishResult{}, errInvalidMessage
	}
	userIDs := make([]string, 0, len(req.UserIDs))
	seen := make(map[string]struct{}, len(req.UserIDs))
	for _, raw := range req.UserIDs {
		uid, err := uuid.Parse(raw)
		if err != nil {
			return publishResult{}, errInvalidRecipient
		}
		key := uid.String()
		if _, exists := seen[key]; !exists {
			seen[key] = struct{}{}
			userIDs = append(userIDs, key)
		}
	}

	available := s.availableChannels()
	if req.Channels.Email && !available.Email || req.Channels.SMS && !available.SMS {
		return publishResult{}, errChannelDisabled
	}
	msg := model.Message{
		ID: id.String(), Kind: req.Kind, Audience: req.Audience, Title: title, Content: content,
		CreatedBy: author, CreatedAt: time.Now().UTC(),
	}
	result := publishResult{ID: msg.ID}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		insert := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&msg)
		if insert.Error != nil {
			return insert.Error
		}
		if insert.RowsAffected == 0 {
			return errAlreadyPublished
		}

		users := tx.Model(&model.User{}).Select("?, id", msg.ID).Where("disabled = ?", false)
		if req.Audience == audienceSelected {
			users = users.Where("id IN ?", userIDs)
		}
		receipts := tx.Exec("INSERT INTO message_receipts (message_id, user_id) ?", users)
		if receipts.Error != nil {
			return receipts.Error
		}
		if receipts.RowsAffected == 0 || req.Audience == audienceSelected && receipts.RowsAffected != int64(len(userIDs)) {
			return errInvalidRecipient
		}
		result.RecipientCount = receipts.RowsAffected

		for _, channel := range []struct {
			name    string
			enabled bool
		}{{channelEmail, req.Channels.Email}, {channelSMS, req.Channels.SMS}} {
			if channel.enabled {
				if err := tx.Exec(`INSERT INTO message_deliveries (message_id, user_id, channel, status, created_at, updated_at)
					SELECT message_id, user_id, ?, ?, ?, ? FROM message_receipts WHERE message_id = ?`,
					channel.name, deliveryPending, msg.CreatedAt, msg.CreatedAt, msg.ID).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	return result, err
}

type pagination struct {
	Page     int `form:"page" binding:"omitempty,min=1,max=100000"`
	PageSize int `form:"page_size" binding:"omitempty,min=1,max=50"`
}

func (p pagination) apply(query *gorm.DB) *gorm.DB {
	if p.PageSize == 0 {
		p.PageSize = 20
	}
	return query.Order("messages.created_at DESC, messages.id DESC").
		Offset((max(1, p.Page) - 1) * p.PageSize).Limit(p.PageSize)
}

type inboxQuery struct {
	pagination
	Status  string `form:"status" binding:"omitempty,oneof=read unread"`
	Summary bool   `form:"summary"`
}

type inboxMessage struct {
	model.Message
	ReadAt *time.Time `json:"read_at"`
}

type inboxResult struct {
	Items  []inboxMessage `json:"items"`
	Total  int64          `json:"total"`
	Unread int64          `json:"unread"`
}

func (s *Service) inbox(ctx context.Context, userID string, req inboxQuery) (inboxResult, error) {
	result := inboxResult{Items: []inboxMessage{}}
	db := s.db.WithContext(ctx)
	if err := db.Model(&model.MessageReceipt{}).Where("user_id = ? AND read_at IS NULL", userID).Count(&result.Unread).Error; err != nil {
		return result, err
	}
	query := s.receivedMessages(ctx, userID)
	switch req.Status {
	case "read":
		query = query.Where("r.read_at IS NOT NULL")
	case "unread":
		query = query.Where("r.read_at IS NULL")
	}
	if err := query.Count(&result.Total).Error; err != nil {
		return result, err
	}
	fields := "messages.*, r.read_at"
	if req.Summary {
		fields = "messages.id, messages.ticket_id, messages.title, messages.created_at, r.read_at"
	}
	err := req.apply(query).Select(fields).Scan(&result.Items).Error
	return result, err
}

func (s *Service) receivedMessages(ctx context.Context, userID string) *gorm.DB {
	return s.db.WithContext(ctx).Model(&model.Message{}).
		Joins("JOIN message_receipts AS r ON r.message_id = messages.id AND r.user_id = ?", userID)
}

func (s *Service) inboxDetail(ctx context.Context, userID, messageID string) (inboxMessage, error) {
	var message inboxMessage
	err := s.receivedMessages(ctx, userID).Where("messages.id = ?", messageID).
		Select("messages.*, r.read_at").Take(&message).Error
	return message, err
}

func (s *Service) markRead(ctx context.Context, userID, messageID string) error {
	result := s.db.WithContext(ctx).Model(&model.MessageReceipt{}).
		Where("user_id = ? AND message_id = ?", userID, messageID).
		UpdateColumn("read_at", gorm.Expr("COALESCE(read_at, ?)", time.Now().UTC()))
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

func (s *Service) markAllRead(ctx context.Context, userID string) error {
	return s.db.WithContext(ctx).Model(&model.MessageReceipt{}).
		Where("user_id = ? AND read_at IS NULL", userID).UpdateColumn("read_at", time.Now().UTC()).Error
}

type deliveryCount struct {
	Channel string `json:"channel"`
	Status  string `json:"status"`
	Count   int64  `json:"count"`
}

type publication struct {
	model.Message
	RecipientCount int64           `json:"recipient_count"`
	ReadCount      int64           `json:"read_count"`
	Deliveries     []deliveryCount `json:"deliveries" gorm:"-"`
}

type publishedResult struct {
	Items []publication `json:"items"`
	Total int64         `json:"total"`
}

func (s *Service) published(ctx context.Context, page pagination) (publishedResult, error) {
	result := publishedResult{Items: []publication{}}
	db := s.db.WithContext(ctx)
	if err := db.Model(&model.Message{}).Count(&result.Total).Error; err != nil {
		return result, err
	}
	if err := page.apply(db.Model(&model.Message{})).Select(`messages.*,
		(SELECT COUNT(*) FROM message_receipts AS r WHERE r.message_id = messages.id) AS recipient_count,
		(SELECT COUNT(*) FROM message_receipts AS r WHERE r.message_id = messages.id AND r.read_at IS NOT NULL) AS read_count`).
		Scan(&result.Items).Error; err != nil || len(result.Items) == 0 {
		return result, err
	}
	ids := make([]string, 0, len(result.Items))
	for i := range result.Items {
		ids = append(ids, result.Items[i].ID)
		result.Items[i].Deliveries = []deliveryCount{}
	}
	var groups []struct {
		MessageID string
		Channel   string
		Status    string
		Count     int64
	}
	if err := db.Model(&model.MessageDelivery{}).Select("message_id, channel, status, COUNT(*) AS count").
		Where("message_id IN ?", ids).Group("message_id, channel, status").Order("channel, status").Scan(&groups).Error; err != nil {
		return result, err
	}
	byID := make(map[string][]deliveryCount, len(ids))
	for _, group := range groups {
		byID[group.MessageID] = append(byID[group.MessageID], deliveryCount{group.Channel, group.Status, group.Count})
	}
	for i := range result.Items {
		if counts := byID[result.Items[i].ID]; len(counts) > 0 {
			result.Items[i].Deliveries = counts
		}
	}
	return result, nil
}
