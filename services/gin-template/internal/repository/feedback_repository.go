package repository

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// FeedbackFilter 反馈列表筛选条件
type FeedbackFilter struct {
	Status  string
	Kind    string
	Source  string
	Keyword string
}

var ErrNewReply = errors.New("ticket conversation changed")
var ErrFeedbackClosed = errors.New("feedback is no longer pending")

// FeedbackRepository 意见反馈仓储接口
type FeedbackRepository interface {
	List(ctx context.Context, filter FeedbackFilter, offset, limit int) ([]*model.Feedback, error)
	Count(ctx context.Context, filter FeedbackFilter) (int64, error)
	CountByStatus(ctx context.Context) (map[string]int64, error)
	Get(ctx context.Context, id string) (*model.Feedback, error)
	Create(ctx context.Context, feedback *model.Feedback) error
	Update(ctx context.Context, feedback *model.Feedback, lastReplyID *uint64) error
}

type feedbackRepository struct {
	db      *gorm.DB
	onClose func(*gorm.DB, *model.Feedback) error
}

// NewFeedbackRepository 创建意见反馈仓储
func NewFeedbackRepository(db *gorm.DB) FeedbackRepository {
	return &feedbackRepository{db: db}
}

func (r *feedbackRepository) List(ctx context.Context, filter FeedbackFilter, offset, limit int) ([]*model.Feedback, error) {
	var list []*model.Feedback
	err := r.query(ctx, filter).
		Order("updated_at DESC, id DESC").
		Offset(offset).
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *feedbackRepository) Count(ctx context.Context, filter FeedbackFilter) (int64, error) {
	var count int64
	err := r.query(ctx, filter).Model(&model.Feedback{}).Count(&count).Error
	return count, err
}

func (r *feedbackRepository) CountByStatus(ctx context.Context) (map[string]int64, error) {
	type row struct {
		Status      string
		WaitingUser bool
		Count       int64
	}
	var rows []row
	if err := r.db.WithContext(ctx).
		Model(&model.Feedback{}).
		Select("status, waiting_user, COUNT(*) AS count").
		Group("status, waiting_user").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	result := map[string]int64{
		model.FeedbackStatusPending: 0,
		model.FeedbackStatusDone:    0,
	}
	for _, item := range rows {
		result[item.Status] += item.Count
		if item.Status == model.FeedbackStatusPending && !item.WaitingUser {
			result["staff"] += item.Count
		}
	}
	return result, nil
}

func (r *feedbackRepository) Get(ctx context.Context, id string) (*model.Feedback, error) {
	var feedback model.Feedback
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&feedback).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &feedback, nil
}

func (r *feedbackRepository) Create(ctx context.Context, feedback *model.Feedback) error {
	return r.db.WithContext(ctx).Create(feedback).Error
}

func NewTicketRepository(db *gorm.DB, onClose func(*gorm.DB, *model.Feedback) error) FeedbackRepository {
	return &feedbackRepository{db: db, onClose: onClose}
}

func (r *feedbackRepository) Update(ctx context.Context, feedback *model.Feedback, lastReplyID *uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize with posting a reply. Check the revision only after acquiring the ticket lock.
		if lastReplyID != nil {
			var current model.Feedback
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id", "status").Where("id=?", feedback.ID).Take(&current).Error; err != nil {
				return err
			}
			if current.Status != model.FeedbackStatusPending {
				return ErrFeedbackClosed
			}
			var latest uint64
			if err := tx.Model(&model.TicketReply{}).Select("COALESCE(MAX(id),0)").Where("feedback_id=?", feedback.ID).Scan(&latest).Error; err != nil {
				return err
			}
			if latest != *lastReplyID {
				return ErrNewReply
			}
		}
		result := tx.Model(&model.Feedback{}).Where("id = ? AND status = ?", feedback.ID, model.FeedbackStatusPending).
			Select("status", "admin_note", "handled_at", "handled_by", "updated_at").Updates(feedback)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrFeedbackClosed
		}
		if r.onClose != nil && feedback.Status == model.FeedbackStatusDone {
			return r.onClose(tx, feedback)
		}
		return nil
	})
}

func (r *feedbackRepository) query(ctx context.Context, filter FeedbackFilter) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&model.Feedback{})
	if filter.Status == "staff" || filter.Status == "user" {
		query = query.Where("status = ? AND waiting_user = ?", model.FeedbackStatusPending, filter.Status == "user")
	} else if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Kind != "" {
		query = query.Where("kind = ?", filter.Kind)
	}
	if filter.Source != "" {
		query = query.Where("source = ?", filter.Source)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("content ILIKE ? OR contact ILIKE ?", like, like)
	}
	return query
}
