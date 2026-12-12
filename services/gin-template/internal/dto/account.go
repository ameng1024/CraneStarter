package dto

// ProfileTag 标签
type ProfileTag struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// ProfileResponse 当前登录用户的完整资料
type ProfileResponse struct {
	ID        string       `json:"id"`
	Username  string       `json:"username"`
	Role      string       `json:"role"`
	Nickname  string       `json:"nickname"`
	Email     string       `json:"email"`
	Phone     string       `json:"phone"`
	Avatar    string       `json:"avatar"`
	Signature string       `json:"signature"`
	Title     string       `json:"title"`
	Team      string       `json:"team"`
	Province  string       `json:"province"`
	City      string       `json:"city"`
	Address   string       `json:"address"`
	Tags      []ProfileTag `json:"tags"`
	CreatedAt string       `json:"created_at"`
	UpdatedAt string       `json:"updated_at"`
}

// UpdateProfileRequest 更新个人资料
type UpdateProfileRequest struct {
	Nickname  *string       `json:"nickname" binding:"omitempty,min=1,max=50"`
	Email     *string       `json:"email" binding:"omitempty,email"`
	Signature *string       `json:"signature" binding:"omitempty,max=255"`
	Title     *string       `json:"title" binding:"omitempty,max=50"`
	Team      *string       `json:"team" binding:"omitempty,max=50"`
	Province  *string       `json:"province" binding:"omitempty,max=50"`
	City      *string       `json:"city" binding:"omitempty,max=50"`
	Address   *string       `json:"address" binding:"omitempty,max=255"`
	Avatar    *string       `json:"avatar" binding:"omitempty,max=500"`
	Tags      *[]ProfileTag `json:"tags" binding:"omitempty,dive"`
}

type SendAccountEmailCodeRequest struct {
	Email string `json:"email" binding:"required,email,max=100"`
}

type BindAccountEmailRequest struct {
	Email string `json:"email" binding:"required,email,max=100"`
	Code  string `json:"code" binding:"required,len=6,numeric"`
}

// ChangePasswordRequest 修改密码
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=64"`
}

// DeleteAccountRequest 注销账号：需要输入用户名确认 + 当前密码
type DeleteAccountRequest struct {
	ConfirmName string `json:"confirm_name" binding:"required,min=1,max=50"`
	Password    string `json:"password" binding:"required,min=1,max=64"`
}

// PasswordStrengthResponse 密码强度
type PasswordStrengthResponse struct {
	Strength string `json:"strength"`
}

// BindingItem 单个绑定渠道状态
type BindingItem struct {
	Provider    string `json:"provider"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Bound       bool   `json:"bound"`
	Account     string `json:"account"`
	Nickname    string `json:"nickname"`
	Avatar      string `json:"avatar"`
	BoundAt     string `json:"bound_at"`
}

// BindProviderRequest 绑定请求
type BindProviderRequest struct {
	Provider string `json:"provider" binding:"required,oneof=phone"`
	Code     string `json:"code" binding:"omitempty"`
	Phone    string `json:"phone" binding:"omitempty"`
	Nickname string `json:"nickname" binding:"omitempty"`
}

// SendCodeRequest 发送手机验证码
type SendCodeRequest struct {
	Phone string `json:"phone" binding:"required,len=11,numeric"`
}

// SendCodeResponse 验证码下发结果（开发环境回传验证码，便于联调）
type SendCodeResponse struct {
	Phone     string `json:"phone"`
	Code      string `json:"code"`
	ExpiresIn int    `json:"expires_in"`
}

// NotificationItem 通知项
type NotificationItem struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	Enabled bool   `json:"enabled"`
}

// UpdateNotificationRequest 批量更新通知开关
type UpdateNotificationRequest struct {
	Items []NotificationItem `json:"items" binding:"required,min=1,dive"`
}

// AccountOverviewResponse 个人中心左侧概览
type AccountOverviewResponse struct {
	Profile       ProfileResponse    `json:"profile"`
	Bindings      []BindingItem      `json:"bindings"`
	Notifications []NotificationItem `json:"notifications"`
	Security      SecurityOverview   `json:"security"`
}

// SecurityOverview 安全概览
type SecurityOverview struct {
	PasswordStrength string `json:"password_strength"`
	PhoneBound       bool   `json:"phone_bound"`
	Phone            string `json:"phone"`
	Email            string `json:"email"`
	LastLoginAt      string `json:"last_login_at"`
	LastLoginIP      string `json:"last_login_ip"`
}
