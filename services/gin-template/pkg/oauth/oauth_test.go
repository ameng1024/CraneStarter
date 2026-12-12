package oauth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newFakePlatform 起一个假的第三方平台，返回它的地址和它收到的请求。
func newFakePlatform(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *http.Client) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server, server.Client()
}

func TestWeChatExchange(t *testing.T) {
	var tokenQuery, infoQuery url.Values
	server, client := newFakePlatform(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sns/oauth2/access_token":
			tokenQuery = r.URL.Query()
			_, _ = w.Write([]byte(`{"access_token":"at-1","openid":"o-1","unionid":"u-1","scope":"snsapi_userinfo"}`))
		case "/sns/userinfo":
			infoQuery = r.URL.Query()
			_, _ = w.Write([]byte(`{"openid":"o-1","nickname":"小明","headimgurl":"https://img.example.com/a.png"}`))
		default:
			http.NotFound(w, r)
		}
	})
	wechat := &WeChatClient{AppID: "wx-app", AppSecret: "wx-secret", BaseURL: server.URL, Client: client}

	got, err := wechat.Exchange(context.Background(), Credentials{Code: "code-1"})

	require.NoError(t, err)
	assert.Equal(t, &Identity{
		Provider: ProviderWeChat,
		OpenID:   "o-1",
		UnionID:  "u-1",
		Nickname: "小明",
		Avatar:   "https://img.example.com/a.png",
	}, got)
	// 换 openid 时带的是应用的 AppID、AppSecret 和客户端给的授权码
	assert.Equal(t, "wx-app", tokenQuery.Get("appid"))
	assert.Equal(t, "wx-secret", tokenQuery.Get("secret"))
	assert.Equal(t, "code-1", tokenQuery.Get("code"))
	assert.Equal(t, "authorization_code", tokenQuery.Get("grant_type"))
	assert.Equal(t, "at-1", infoQuery.Get("access_token"))
}

func TestWeChatRejectsUsedCode(t *testing.T) {
	server, client := newFakePlatform(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"errcode":40029,"errmsg":"invalid code"}`))
	})
	wechat := &WeChatClient{AppID: "wx-app", AppSecret: "wx-secret", BaseURL: server.URL, Client: client}

	_, err := wechat.Exchange(context.Background(), Credentials{Code: "used"})

	require.ErrorIs(t, err, ErrDenied)
}

func TestWeChatStillLogsWithoutUserInfo(t *testing.T) {
	server, client := newFakePlatform(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sns/oauth2/access_token" {
			_, _ = w.Write([]byte(`{"access_token":"at-1","openid":"o-1"}`))
			return
		}
		// 没有 snsapi_userinfo 权限时，用户信息接口会报错，不能因此挡住登录
		_, _ = w.Write([]byte(`{"errcode":48001,"errmsg":"api unauthorized"}`))
	})
	wechat := &WeChatClient{AppID: "wx-app", AppSecret: "wx-secret", BaseURL: server.URL, Client: client}

	got, err := wechat.Exchange(context.Background(), Credentials{Code: "code-1"})

	require.NoError(t, err)
	assert.Equal(t, "o-1", got.OpenID)
	assert.Empty(t, got.Nickname)
}

func TestWeChatUnavailableAndUnconfigured(t *testing.T) {
	server, client := newFakePlatform(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	})
	wechat := &WeChatClient{AppID: "wx-app", AppSecret: "wx-secret", BaseURL: server.URL, Client: client}
	_, err := wechat.Exchange(context.Background(), Credentials{Code: "code-1"})
	assert.ErrorIs(t, err, ErrUnavailable)

	unconfigured := &WeChatClient{BaseURL: server.URL, Client: client}
	_, err = unconfigured.Exchange(context.Background(), Credentials{Code: "code-1"})
	assert.ErrorIs(t, err, ErrNotConfigured)

	_, err = wechat.Exchange(context.Background(), Credentials{})
	assert.ErrorIs(t, err, ErrDenied)
}

func TestWeChatErrorDoesNotLeakSecret(t *testing.T) {
	server, client := newFakePlatform(t, func(http.ResponseWriter, *http.Request) {})
	// 关掉服务，得到一个连不上的地址
	server.Close()
	wechat := &WeChatClient{AppID: "wx-app", AppSecret: "wx-secret", BaseURL: server.URL, Client: client}

	_, err := wechat.Exchange(context.Background(), Credentials{Code: "the-code"})

	require.ErrorIs(t, err, ErrUnavailable)
	// 这个错误会进日志，不能把请求地址里的 AppSecret 和授权码带出去
	assert.NotContains(t, err.Error(), "wx-secret")
	assert.NotContains(t, err.Error(), "the-code")
}

func TestQQExchange(t *testing.T) {
	var meQuery, infoQuery url.Values
	server, client := newFakePlatform(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth2.0/me":
			meQuery = r.URL.Query()
			_, _ = w.Write([]byte(`{"client_id":"101-app","openid":"qq-o-1"}`))
		case "/user/get_user_info":
			infoQuery = r.URL.Query()
			_, _ = w.Write([]byte(`{"ret":0,"nickname":"阿强","figureurl_qq_1":"https://q.qlogo.cn/1.png","figureurl_qq_2":"https://q.qlogo.cn/2.png"}`))
		default:
			http.NotFound(w, r)
		}
	})
	qq := &QQClient{AppID: "101-app", BaseURL: server.URL, Client: client}

	got, err := qq.Exchange(context.Background(), Credentials{AccessToken: "tok-1", OpenID: "qq-o-1"})

	require.NoError(t, err)
	assert.Equal(t, &Identity{
		Provider: ProviderQQ,
		OpenID:   "qq-o-1",
		Nickname: "阿强",
		Avatar:   "https://q.qlogo.cn/2.png",
	}, got)
	assert.Equal(t, "tok-1", meQuery.Get("access_token"))
	assert.Equal(t, "json", meQuery.Get("fmt"))
	assert.Equal(t, "1", meQuery.Get("unionid"))
	assert.Equal(t, "101-app", infoQuery.Get("oauth_consumer_key"))
}

func TestQQRejectsForeignAndMismatchedTokens(t *testing.T) {
	tests := []struct {
		name    string
		meBody  string
		appID   string
		cred    Credentials
		wantErr error
	}{
		{
			name:    "token issued to another app",
			meBody:  `{"client_id":"101-other","openid":"qq-o-1"}`,
			appID:   "101-app",
			cred:    Credentials{AccessToken: "tok-1", OpenID: "qq-o-1"},
			wantErr: ErrDenied,
		},
		{
			name:    "client claims someone else's openid",
			meBody:  `{"client_id":"101-app","openid":"qq-o-1"}`,
			appID:   "101-app",
			cred:    Credentials{AccessToken: "tok-1", OpenID: "qq-o-victim"},
			wantErr: ErrDenied,
		},
		{
			name:    "expired token answered as jsonp",
			meBody:  `callback( {"error":100016,"error_description":"access_token check failed"} );`,
			appID:   "101-app",
			cred:    Credentials{AccessToken: "tok-1"},
			wantErr: ErrDenied,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, client := newFakePlatform(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(tt.meBody))
			})
			qq := &QQClient{AppID: tt.appID, BaseURL: server.URL, Client: client}

			_, err := qq.Exchange(context.Background(), tt.cred)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestQQAcceptsJSONPWrappedAnswer(t *testing.T) {
	server, client := newFakePlatform(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth2.0/me" {
			_, _ = w.Write([]byte(`callback( {"client_id":"101-app","openid":"qq-o-1"} );`))
			return
		}
		_, _ = w.Write([]byte(`{"ret":100030,"msg":"no permission"}`))
	})
	qq := &QQClient{AppID: "101-app", BaseURL: server.URL, Client: client}

	got, err := qq.Exchange(context.Background(), Credentials{AccessToken: "tok-1"})

	require.NoError(t, err)
	assert.Equal(t, "qq-o-1", got.OpenID)
	// 用户信息接口没权限时不算失败，只是拿不到昵称
	assert.Empty(t, got.Nickname)
}

func TestQQUnconfigured(t *testing.T) {
	qq := NewQQClient("")
	_, err := qq.Exchange(context.Background(), Credentials{AccessToken: "tok-1"})
	assert.ErrorIs(t, err, ErrNotConfigured)

	qq = NewQQClient("101-app")
	_, err = qq.Exchange(context.Background(), Credentials{})
	assert.True(t, errors.Is(err, ErrDenied))
}
