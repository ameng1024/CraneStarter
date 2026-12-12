package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
)

var (
	ErrFeedbackNotFound       = errors.New("feedback not found")
	ErrFeedbackInvalid        = errors.New("feedback invalid")
	ErrFeedbackAlreadyHandled = errors.New("feedback already handled")
)

var feedbackKinds = map[string]struct{}{
	model.FeedbackKindSuggestion: {},
	model.FeedbackKindContent:    {},
	model.FeedbackKindExperience: {},
	model.FeedbackKindAccount:    {},
	model.FeedbackKindOther:      {},
}

var feedbackSources = map[string]struct{}{
	model.FeedbackSourceWeb:       {},
	model.FeedbackSourceIOS:       {},
	model.FeedbackSourceAndroid:   {},
	model.FeedbackSourceHarmonyOS: {},
	model.FeedbackSourceMiniApp:   {},
	model.FeedbackSourceDesktop:   {},
}

// FeedbackService 意见反馈服务接口
type FeedbackService interface {
	Create(ctx context.Context, userID string, req *dto.CreateFeedbackRequest) (*dto.CreateFeedbackResponse, error)
	List(ctx context.Context, req *dto.ListFeedbacksRequest) (*dto.FeedbackListResponse, error)
	Get(ctx context.Context, id string) (*dto.FeedbackResponse, error)
	Handle(ctx context.Context, id, handledBy string, req *dto.HandleFeedbackRequest) (*dto.FeedbackResponse, error)
}

type feedbackService struct {
	repo     repository.FeedbackRepository
	userRepo repository.UserRepository
}

// NewFeedbackService 创建意见反馈服务
func NewFeedbackService(repo repository.FeedbackRepository, userRepo repository.UserRepository) FeedbackService {
	return &feedbackService{repo: repo, userRepo: userRepo}
}

func (s *feedbackService) Create(ctx context.Context, userID string, req *dto.CreateFeedbackRequest) (*dto.CreateFeedbackResponse, error) {
	content := strings.TrimSpace(req.Content)
	contact := strings.TrimSpace(req.Contact)
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = model.FeedbackSourceWeb
	}
	if _, ok := feedbackKinds[req.Kind]; !ok {
		return nil, fmt.Errorf("%w: 反馈类型不正确", ErrFeedbackInvalid)
	}
	if _, ok := feedbackSources[source]; !ok {
		return nil, fmt.Errorf("%w: 反馈来源不正确", ErrFeedbackInvalid)
	}
	if count := utf8.RuneCountInString(content); count < 8 {
		return nil, fmt.Errorf("%w: 反馈内容至少 8 个字", ErrFeedbackInvalid)
	} else if count > 800 {
		return nil, fmt.Errorf("%w: 反馈内容不能超过 800 个字", ErrFeedbackInvalid)
	}
	if utf8.RuneCountInString(contact) > 120 {
		return nil, fmt.Errorf("%w: 联系方式不能超过 120 个字", ErrFeedbackInvalid)
	}
	images, err := normalizeFeedbackImages(req.Images)
	if err != nil {
		return nil, err
	}

	var uid *string
	if id := strings.TrimSpace(userID); id != "" {
		uid = &id
	}
	feedback := &model.Feedback{
		ID:      uuid.NewString(),
		UserID:  uid,
		Kind:    req.Kind,
		Content: content,
		Contact: contact,
		Source:  source,
		Images:  images,
		Status:  model.FeedbackStatusPending,
	}
	if err := s.repo.Create(ctx, feedback); err != nil {
		return nil, err
	}
	return &dto.CreateFeedbackResponse{ID: feedback.ID}, nil
}

func (s *feedbackService) List(ctx context.Context, req *dto.ListFeedbacksRequest) (*dto.FeedbackListResponse, error) {
	req.SetDefaults()
	filter := repository.FeedbackFilter{
		Status:  req.Status,
		Kind:    req.Kind,
		Source:  req.Source,
		Keyword: strings.TrimSpace(req.Keyword),
	}
	list, err := s.repo.List(ctx, filter, (req.Page-1)*req.PageSize, req.PageSize)
	if err != nil {
		return nil, err
	}
	total, err := s.repo.Count(ctx, filter)
	if err != nil {
		return nil, err
	}
	counts, err := s.repo.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}
	users, err := s.usersForFeedbacks(ctx, list)
	if err != nil {
		return nil, err
	}

	items := make([]*dto.FeedbackResponse, len(list))
	for i, feedback := range list {
		items[i] = toFeedbackResponse(feedback, users[userIDValue(feedback)])
	}

	return &dto.FeedbackListResponse{
		Page:         req.Page,
		PageSize:     req.PageSize,
		Total:        total,
		WaitingStaff: counts["staff"],
		PendingCount: counts[model.FeedbackStatusPending],
		DoneCount:    counts[model.FeedbackStatusDone],
		List:         items,
	}, nil
}

func (s *feedbackService) Get(ctx context.Context, id string) (*dto.FeedbackResponse, error) {
	feedback, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if feedback == nil {
		return nil, ErrFeedbackNotFound
	}
	user, err := s.userForFeedback(ctx, feedback)
	if err != nil {
		return nil, err
	}
	return toFeedbackResponse(feedback, user), nil
}

func (s *feedbackService) Handle(ctx context.Context, id, handledBy string, req *dto.HandleFeedbackRequest) (*dto.FeedbackResponse, error) {
	feedback, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if feedback == nil {
		return nil, ErrFeedbackNotFound
	}
	if feedback.Status == model.FeedbackStatusDone {
		return nil, ErrFeedbackAlreadyHandled
	}

	now := time.Now()
	feedback.Status = model.FeedbackStatusDone
	feedback.AdminNote = strings.TrimSpace(req.AdminNote)
	feedback.HandledBy = strings.TrimSpace(handledBy)
	feedback.HandledAt = &now
	if utf8.RuneCountInString(feedback.AdminNote) > 500 {
		return nil, fmt.Errorf("%w: 处理备注不能超过 500 个字", ErrFeedbackInvalid)
	}
	user, err := s.userForFeedback(ctx, feedback)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, feedback, req.LastReplyID); err != nil {
		if errors.Is(err, repository.ErrNewReply) {
			return nil, fmt.Errorf("%w: 工单有新回复，请核对后再结单", ErrFeedbackInvalid)
		}
		if errors.Is(err, repository.ErrFeedbackClosed) {
			return nil, ErrFeedbackAlreadyHandled
		}
		return nil, err
	}
	return toFeedbackResponse(feedback, user), nil
}

func (s *feedbackService) usersForFeedbacks(ctx context.Context, list []*model.Feedback) (map[string]*model.User, error) {
	ids := make([]string, 0, len(list))
	seen := make(map[string]struct{}, len(list))
	for _, feedback := range list {
		id := userIDValue(feedback)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	users, err := s.userRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	result := make(map[string]*model.User, len(users))
	for _, user := range users {
		result[user.ID] = user
	}
	return result, nil
}

func (s *feedbackService) userForFeedback(ctx context.Context, feedback *model.Feedback) (*model.User, error) {
	id := userIDValue(feedback)
	if id == "" {
		return nil, nil
	}
	return s.userRepo.GetByID(ctx, id)
}

func userIDValue(feedback *model.Feedback) string {
	if feedback == nil || feedback.UserID == nil {
		return ""
	}
	return strings.TrimSpace(*feedback.UserID)
}

func normalizeFeedbackImages(images []string) ([]string, error) {
	if len(images) > 3 {
		return nil, fmt.Errorf("%w: 最多上传 3 张截图", ErrFeedbackInvalid)
	}
	result := make([]string, 0, len(images))
	seen := make(map[string]struct{}, len(images))
	for _, image := range images {
		image = strings.TrimSpace(image)
		if image == "" {
			continue
		}
		if len(image) > 500 {
			return nil, fmt.Errorf("%w: 截图地址过长", ErrFeedbackInvalid)
		}
		parsed, err := url.ParseRequestURI(image)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return nil, fmt.Errorf("%w: 截图地址不正确", ErrFeedbackInvalid)
		}
		if _, ok := seen[image]; ok {
			continue
		}
		seen[image] = struct{}{}
		result = append(result, image)
	}
	return result, nil
}

func toFeedbackResponse(feedback *model.Feedback, user *model.User) *dto.FeedbackResponse {
	userID := userIDValue(feedback)
	userName := "游客"
	userAvatar := ""
	if userID != "" {
		userName = "已注销用户"
		if user != nil {
			userName = user.Nickname
			if userName == "" {
				userName = user.Username
			}
			userAvatar = user.Avatar
		}
	}

	images := feedback.Images
	if images == nil {
		images = []string{}
	}
	handledAt := ""
	if feedback.HandledAt != nil {
		handledAt = feedback.HandledAt.Format(time.DateTime)
	}

	return &dto.FeedbackResponse{
		ID:          feedback.ID,
		Kind:        feedback.Kind,
		Content:     feedback.Content,
		Images:      images,
		Contact:     feedback.Contact,
		Source:      feedback.Source,
		Status:      feedback.Status,
		WaitingUser: feedback.Status == model.FeedbackStatusPending && feedback.WaitingUser,
		UserID:      userID,
		UserName:    userName,
		UserAvatar:  userAvatar,
		AdminNote:   feedback.AdminNote,
		HandledBy:   feedback.HandledBy,
		HandledAt:   handledAt,
		CreatedAt:   feedback.CreatedAt.Format(time.DateTime),
		UpdatedAt:   feedback.UpdatedAt.Format(time.DateTime),
	}
}
