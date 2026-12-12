package oauth

import (
	"context"
	"net/http"
	"net/url"
)

const qqBaseURL = "https://graph.qq.com"

// QQClient QQ 互联移动应用。QQ 的 SDK 在客户端就拿到了 access_token 和 openid，
// 服务端要做的是向 QQ 确认这个 token 是发给本应用的、对应的 openid 和客户端说的一致。
// 这一步只需要 AppID。
type QQClient struct {
	AppID string
	// BaseURL QQ 互联接口地址，测试时换成本地服务
	BaseURL string
	Client  *http.Client
}

func NewQQClient(appID string) *QQClient {
	return &QQClient{
		AppID:   appID,
		BaseURL: qqBaseURL,
		Client:  newHTTPClient(),
	}
}

func (c *QQClient) Name() string { return ProviderQQ }

func (c *QQClient) Configured() bool { return c.AppID != "" }

func (c *QQClient) Exchange(ctx context.Context, cred Credentials) (*Identity, error) {
	if !c.Configured() {
		return nil, ErrNotConfigured
	}
	if cred.AccessToken == "" {
		return nil, ErrDenied
	}

	var me struct {
		ClientID string `json:"client_id"`
		OpenID   string `json:"openid"`
		UnionID  string `json:"unionid"`
		Error    int    `json:"error"`
	}
	err := c.get(ctx, "/oauth2.0/me", url.Values{
		"access_token": {cred.AccessToken},
		"unionid":      {"1"},
		"fmt":          {"json"},
	}, &me)
	if err != nil {
		return nil, err
	}
	// token 必须是发给本应用的；客户端带回的 openid 也要和 QQ 说的一致，
	// 否则拿着自己的 token 冒充别人的 openid 就能登录了。
	if me.Error != 0 || me.OpenID == "" || me.ClientID != c.AppID {
		return nil, ErrDenied
	}
	if cred.OpenID != "" && cred.OpenID != me.OpenID {
		return nil, ErrDenied
	}

	identity := &Identity{
		Provider: ProviderQQ,
		OpenID:   me.OpenID,
		UnionID:  me.UnionID,
	}

	// 昵称和头像只是给绑定页展示用，拿不到不影响登录
	var info struct {
		Ret          int    `json:"ret"`
		Nickname     string `json:"nickname"`
		FigureURLQQ1 string `json:"figureurl_qq_1"`
		FigureURLQQ2 string `json:"figureurl_qq_2"`
	}
	err = c.get(ctx, "/user/get_user_info", url.Values{
		"access_token":       {cred.AccessToken},
		"oauth_consumer_key": {c.AppID},
		"openid":             {me.OpenID},
	}, &info)
	if err == nil && info.Ret == 0 {
		identity.Nickname = info.Nickname
		identity.Avatar = info.FigureURLQQ2
		if identity.Avatar == "" {
			identity.Avatar = info.FigureURLQQ1
		}
	}
	return identity, nil
}

func (c *QQClient) get(ctx context.Context, path string, query url.Values, out any) error {
	return getJSON(ctx, c.Client, c.BaseURL+path+"?"+query.Encode(), out)
}
