package dto

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string `json:"username" binding:"required,username"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=64"`
	Age      int    `json:"age" binding:"omitempty,gte=0,lte=130"`
	Role     string `json:"role" binding:"omitempty,max=20"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	ID string `uri:"id" binding:"required"`
	// 宽松校验：仅限制长度上限，具体规则在 service 层判断，
	// 这样历史遗留的短用户名（如 admin）在不修改时可以原样保存。
	Username *string `json:"username" binding:"omitempty,max=20"`
	Email    *string `json:"email" binding:"omitempty,email"`
	Age      *int    `json:"age" binding:"omitempty,gte=0,lte=130"`
	Role     *string `json:"role" binding:"omitempty,max=20"`
}

// GetUserRequest 获取用户请求
type GetUserRequest struct {
	ID string `uri:"id" binding:"required"`
}

// DeleteUserRequest 删除用户请求
type DeleteUserRequest struct {
	ID string `uri:"id" binding:"required"`
}

// ListUsersRequest 用户列表请求
type ListUsersRequest struct {
	Page     int    `form:"page" binding:"omitempty,gte=1"`
	PageSize int    `form:"page_size" binding:"omitempty,gte=1,lte=100"`
	Keyword  string `form:"keyword" binding:"omitempty,max=50"`
	// Role 按角色筛选；空表示全部
	Role string `form:"role" binding:"omitempty,max=20"`
	// Sort 排序字段，默认 created_at；last_login_at 会把从未登录的排在最后
	Sort  string `form:"sort" binding:"omitempty,oneof=created_at last_login_at username"`
	Order string `form:"order" binding:"omitempty,oneof=asc desc"`
}

// SetDefaults 设置默认值
func (r *ListUsersRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.PageSize < 1 || r.PageSize > 100 {
		r.PageSize = 10
	}
	if r.Sort == "" {
		r.Sort = "created_at"
	}
	if r.Order == "" {
		r.Order = "desc"
	}
}

// LoginRequest 登录请求
// Type=account 时使用 username + password；Type=mobile 时使用 phone + code。
type LoginRequest struct {
	Type string `json:"type" binding:"omitempty,oneof=account mobile"`
	// Audience=admin（默认）只允许系统账号；Audience=web 允许普通用户登录官网
	Audience string `json:"audience" binding:"omitempty,oneof=admin web"`
	Username string `json:"username" binding:"omitempty,max=50"`
	Password string `json:"password" binding:"omitempty,max=64"`
	Phone    string `json:"phone" binding:"omitempty,len=11,numeric"`
	Code     string `json:"code" binding:"omitempty,len=6,numeric"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token    string `json:"token"`
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
}

// UserResponse 用户响应
type UserResponse struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	Nickname    string `json:"nickname"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Avatar      string `json:"avatar"`
	Role        string `json:"role"`
	Age         int    `json:"age"`
	Disabled    bool   `json:"disabled"`
	LastLoginAt string `json:"last_login_at"`
	LastLoginIP string `json:"last_login_ip"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// ResetUserPasswordRequest 管理员重置某个用户的密码
type ResetUserPasswordRequest struct {
	ID       string `uri:"id" binding:"required"`
	Password string `json:"password" binding:"required,min=8,max=64"`
}

// SetUserStatusRequest 启用 / 禁用账号
type SetUserStatusRequest struct {
	ID       string `uri:"id" binding:"required"`
	Disabled bool   `json:"disabled"`
}

// LogoutAllRequest 强制下线：让该用户已签发的 token 全部失效
type LogoutAllRequest struct {
	ID string `uri:"id" binding:"required"`
}

// UserListResponse 用户列表（含分页与角色统计）
type UserListResponse struct {
	Page        int             `json:"page"`
	PageSize    int             `json:"page_size"`
	Total       int64           `json:"total"`
	SystemCount int64           `json:"system_count"`
	NormalCount int64           `json:"normal_count"`
	List        []*UserResponse `json:"list"`
}
