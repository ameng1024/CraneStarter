package dto

// OAuthLoginRequest 第三方登录第一步：客户端 SDK 授权完成后带回的凭据。
// 微信和华为传一次性授权码 code；QQ 的 SDK 直接给 access_token 和 open_id。
type OAuthLoginRequest struct {
	Provider    string `json:"provider" binding:"required,oneof=wechat qq huawei apple"`
	Code        string `json:"code" binding:"omitempty,max=1024"`
	AccessToken string `json:"access_token" binding:"omitempty,max=512"`
	OpenID      string `json:"open_id" binding:"omitempty,max=128"`
}

// OAuthLoginResponse 这个第三方身份已经绑过手机号时直接带登录态；
// 第一次登录时 bind_required 为 true，只带一张限时 ticket，客户端拿它去走「绑定手机号」。
type OAuthLoginResponse struct {
	BindRequired bool   `json:"bind_required"`
	Ticket       string `json:"ticket,omitempty"`
	Provider     string `json:"provider"`
	// Nickname 第三方平台上的昵称，绑定页展示用；平台没给时为空
	Nickname string `json:"nickname,omitempty"`
	LoginResponse
}

// OAuthSendCodeRequest 第三方登录绑定手机号前发短信验证码。
// ticket 证明这个第三方身份已经核实过，没有它任何人都能借这个接口发短信。
type OAuthSendCodeRequest struct {
	Ticket string `json:"ticket" binding:"required"`
	Phone  string `json:"phone" binding:"required,len=11,numeric"`
}

// OAuthBindRequest 用短信验证码把第三方身份绑到一个手机号上，绑完即登录。
type OAuthBindRequest struct {
	Ticket string `json:"ticket" binding:"required"`
	Phone  string `json:"phone" binding:"required,len=11,numeric"`
	Code   string `json:"code" binding:"required,len=6,numeric"`
	Agree  bool   `json:"agree"`
}
