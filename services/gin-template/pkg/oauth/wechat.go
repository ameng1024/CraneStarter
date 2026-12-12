package oauth

import (
	"context"
	"net/http"
	"net/url"
)

const weChatBaseURL = "https://api.weixin.qq.com"

// WeChatClient 微信开放平台移动应用。客户端 SDK 授权后带回一次性授权码，
// 服务端拿它和 AppSecret 换 openid，所以 AppSecret 不能出现在客户端。
type WeChatClient struct {
	AppID     string
	AppSecret string
	// BaseURL 微信接口地址，测试时换成本地服务
	BaseURL string
	Client  *http.Client
}

func NewWeChatClient(appID, appSecret string) *WeChatClient {
	return &WeChatClient{
		AppID:     appID,
		AppSecret: appSecret,
		BaseURL:   weChatBaseURL,
		Client:    newHTTPClient(),
	}
}

func (c *WeChatClient) Name() string { return ProviderWeChat }

func (c *WeChatClient) Configured() bool { return c.AppID != "" && c.AppSecret != "" }

func (c *WeChatClient) Exchange(ctx context.Context, cred Credentials) (*Identity, error) {
	if !c.Configured() {
		return nil, ErrNotConfigured
	}
	if cred.Code == "" {
		return nil, ErrDenied
	}

	var token struct {
		AccessToken string `json:"access_token"`
		OpenID      string `json:"openid"`
		UnionID     string `json:"unionid"`
		ErrCode     int    `json:"errcode"`
	}
	err := c.get(ctx, "/sns/oauth2/access_token", url.Values{
		"appid":      {c.AppID},
		"secret":     {c.AppSecret},
		"code":       {cred.Code},
		"grant_type": {"authorization_code"},
	}, &token)
	if err != nil {
		return nil, err
	}
	// 授权码只能用一次，用过或过期时微信回 errcode
	if token.ErrCode != 0 || token.OpenID == "" {
		return nil, ErrDenied
	}

	identity := &Identity{
		Provider: ProviderWeChat,
		OpenID:   token.OpenID,
		UnionID:  token.UnionID,
	}

	// 昵称和头像只是给绑定页展示用，拿不到不影响登录
	var info struct {
		Nickname   string `json:"nickname"`
		HeadImgURL string `json:"headimgurl"`
		ErrCode    int    `json:"errcode"`
	}
	err = c.get(ctx, "/sns/userinfo", url.Values{
		"access_token": {token.AccessToken},
		"openid":       {token.OpenID},
	}, &info)
	if err == nil && info.ErrCode == 0 {
		identity.Nickname = info.Nickname
		identity.Avatar = info.HeadImgURL
	}
	return identity, nil
}

func (c *WeChatClient) get(ctx context.Context, path string, query url.Values, out any) error {
	return getJSON(ctx, c.Client, c.BaseURL+path+"?"+query.Encode(), out)
}
