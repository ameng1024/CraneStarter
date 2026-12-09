package dto

// RegisterRequest 官网注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=6,max=20,username"`
	Email    string `json:"email" binding:"required,email,max=100"`
	Password string `json:"password" binding:"required,min=8,max=64"`
	Nickname string `json:"nickname" binding:"omitempty,max=24"`
	Agree    bool   `json:"agree"`
}

// SendEmailCodeRequest 发送邮箱验证码请求
// Scene 目前只有 reset（找回密码），保留字段方便以后扩展注册验证、改邮箱等场景。
type SendEmailCodeRequest struct {
	Email string `json:"email" binding:"required,email,max=100"`
	Scene string `json:"scene" binding:"omitempty,oneof=reset"`
}

// SendEmailCodeResponse 发送结果
// DebugCode 只在非 release 环境、且没有配置 SMTP 时返回，方便本地联调。
type SendEmailCodeResponse struct {
	ExpiresIn int    `json:"expires_in"`
	Cooldown  int    `json:"cooldown"`
	DebugCode string `json:"debug_code,omitempty"`
}

// ResetPasswordRequest 通过邮箱验证码重置密码
type ResetPasswordRequest struct {
	Email    string `json:"email" binding:"required,email,max=100"`
	Code     string `json:"code" binding:"required,len=6,numeric"`
	Password string `json:"password" binding:"required,min=8,max=64"`
}
