package dto

// CreateFeedbackRequest 提交意见反馈
type CreateFeedbackRequest struct {
	Kind    string   `json:"kind" binding:"required,oneof=功能建议 内容纠错 产品体验 账号问题 其他"`
	Content string   `json:"content" binding:"required,min=8,max=800"`
	Contact string   `json:"contact" binding:"omitempty,max=120"`
	Source  string   `json:"source" binding:"omitempty,oneof=web ios android harmonyos miniapp desktop"`
	Images  []string `json:"images" binding:"omitempty,max=3,dive,max=500"`
}

// ListFeedbacksRequest 后台反馈列表
type ListFeedbacksRequest struct {
	Page     int    `form:"page" binding:"omitempty,gte=1"`
	PageSize int    `form:"page_size" binding:"omitempty,gte=1,lte=100"`
	Status   string `form:"status" binding:"omitempty,oneof=pending done staff user"`
	Kind     string `form:"kind" binding:"omitempty,oneof=功能建议 内容纠错 产品体验 账号问题 其他"`
	Source   string `form:"source" binding:"omitempty,oneof=web ios android harmonyos miniapp desktop"`
	Keyword  string `form:"keyword" binding:"omitempty,max=100"`
}

// SetDefaults 设置分页默认值
func (r *ListFeedbacksRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.PageSize < 1 || r.PageSize > 100 {
		r.PageSize = 20
	}
}

// FeedbackIDRequest 反馈 ID
type FeedbackIDRequest struct {
	ID string `uri:"id" binding:"required"`
}

// HandleFeedbackRequest 标记反馈已处理
type HandleFeedbackRequest struct {
	LastReplyID *uint64 `json:"last_reply_id"`
	Status      string  `json:"status" binding:"required,oneof=done"`
	AdminNote   string  `json:"admin_note" binding:"omitempty,max=500"`
}

// FeedbackResponse 反馈详情
type FeedbackResponse struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	Content     string   `json:"content"`
	Images      []string `json:"images"`
	Contact     string   `json:"contact"`
	Source      string   `json:"source"`
	Status      string   `json:"status"`
	WaitingUser bool     `json:"waiting_user"`
	UserID      string   `json:"user_id"`
	UserName    string   `json:"user_name"`
	UserAvatar  string   `json:"user_avatar"`
	AdminNote   string   `json:"admin_note"`
	HandledBy   string   `json:"handled_by"`
	HandledAt   string   `json:"handled_at"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

// FeedbackListResponse 反馈列表
type FeedbackListResponse struct {
	Page         int                 `json:"page"`
	PageSize     int                 `json:"page_size"`
	Total        int64               `json:"total"`
	WaitingStaff int64               `json:"waiting_staff"`
	PendingCount int64               `json:"pending_count"`
	DoneCount    int64               `json:"done_count"`
	List         []*FeedbackResponse `json:"list"`
}

// CreateFeedbackResponse 提交结果
type CreateFeedbackResponse struct {
	ID string `json:"id"`
}
