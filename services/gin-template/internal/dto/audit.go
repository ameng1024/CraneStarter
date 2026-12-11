package dto

// ListAuditLogsRequest 审计日志列表
type ListAuditLogsRequest struct {
	Page     int    `form:"page" binding:"omitempty,gte=1"`
	PageSize int    `form:"page_size" binding:"omitempty,gte=1,lte=200"`
	Module   string `form:"module" binding:"omitempty,max=32"`
	Action   string `form:"action" binding:"omitempty,oneof=create update delete login other"`
	Actor    string `form:"actor" binding:"omitempty,max=64"`
	Keyword  string `form:"keyword" binding:"omitempty,max=200"`
	Start    string `form:"start" binding:"omitempty,max=32"`
	End      string `form:"end" binding:"omitempty,max=32"`
}

// SetDefaults 设置默认值
func (r *ListAuditLogsRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.PageSize < 1 || r.PageSize > 200 {
		r.PageSize = 20
	}
}

// AuditLogResponse 审计日志详情
type AuditLogResponse struct {
	ID         uint64 `json:"id"`
	ActorID    string `json:"actor_id"`
	ActorName  string `json:"actor_name"`
	Module     string `json:"module"`
	Action     string `json:"action"`
	Method     string `json:"method"`
	Path       string `json:"path"`
	StatusCode int    `json:"status_code"`
	Success    bool   `json:"success"`
	IP         string `json:"ip"`
	UserAgent  string `json:"user_agent"`
	Body       string `json:"body"`
	DurationMS int64  `json:"duration_ms"`
	CreatedAt  string `json:"created_at"`
}

// AuditLogListResponse 审计日志列表
type AuditLogListResponse struct {
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
	Total    int64               `json:"total"`
	Modules  []string            `json:"modules"`
	List     []*AuditLogResponse `json:"list"`
}
