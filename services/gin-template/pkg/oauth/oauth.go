package oauth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	// oauthTimeout 平台接口的超时。登录时用户在等结果，请求不能一直挂着。
	oauthTimeout = 8 * time.Second
	// maxResponseBytes 平台的响应都是几百字节的 JSON，超过这个大小说明回的不是预期内容。
	maxResponseBytes = 1 << 20
)

const (
	ProviderWeChat = "wechat"
	ProviderQQ     = "qq"
)

var (
	// ErrNotConfigured 服务端没有配置这个渠道的凭据
	ErrNotConfigured = errors.New("oauth provider not configured")
	// ErrDenied 平台不认客户端带来的凭据：过期、用过或者伪造的
	ErrDenied = errors.New("oauth credentials rejected")
	// ErrUnavailable 平台请求失败，比如网络不通，或者回了看不懂的内容
	ErrUnavailable = errors.New("oauth provider unavailable")
)

// Identity 平台确认过的第三方身份。
// OpenID 只在单个应用内唯一；UnionID 只有微信开放平台同一个主体下的应用之间一致，其它渠道为空。
type Identity struct {
	Provider string
	OpenID   string
	UnionID  string
	Nickname string
	Avatar   string
}

// Credentials 客户端 SDK 授权后带回的凭据。
// 微信带回的是一次性授权码 code；QQ 的 SDK 直接给出 access_token 和 openid。
type Credentials struct {
	Code        string
	AccessToken string
	OpenID      string
}

// Provider 一个第三方登录渠道。
type Provider interface {
	Name() string
	// Exchange 用客户端带回的凭据向平台换取身份。凭据无效时返回 ErrDenied。
	Exchange(ctx context.Context, cred Credentials) (*Identity, error)
}

// newHTTPClient 第三方接口都在外网，超时设得比平台接口的常规耗时宽一些。
func newHTTPClient() *http.Client {
	return &http.Client{Timeout: oauthTimeout}
}

// getJSON 请求 rawURL 并把 JSON 响应解到 out。
// QQ 的一些接口会在 JSON 外面包一层 JSONP（callback( {...} );），这里一并兼容。
// 任何失败都归到 ErrUnavailable：请求地址里带着 AppSecret 和授权码，
// 对外只报「平台不可用」，细节里也不能带上完整地址。
func getJSON(ctx context.Context, client *http.Client, rawURL string, out any) error {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		// 解析失败的错误里会带上原始地址
		return fmt.Errorf("%w: invalid request", ErrUnavailable)
	}

	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// http 客户端的错误里带着完整 URL，含 appsecret 和授权码，只能记底层原因
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: read response: %v", ErrUnavailable, err)
	}

	// 取第一个 { 到最后一个 } 之间的内容，纯 JSON 和 JSONP 包着的都能解
	payload := bytes.TrimSpace(body)
	start := bytes.IndexByte(payload, '{')
	end := bytes.LastIndexByte(payload, '}')
	if start < 0 || end < start {
		return fmt.Errorf("%w: unexpected response", ErrUnavailable)
	}
	if err := json.Unmarshal(payload[start:end+1], out); err != nil {
		return fmt.Errorf("%w: unexpected response: %v", ErrUnavailable, err)
	}
	return nil
}
