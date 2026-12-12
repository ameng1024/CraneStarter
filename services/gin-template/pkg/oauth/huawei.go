package oauth

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const ProviderHuawei = "huawei"

type HuaweiClient struct {
	clientID, secret string
	client           *http.Client
}

func NewHuaweiClient(id, secret string) *HuaweiClient {
	client := newHTTPClient()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &HuaweiClient{id, secret, client}
}

func (*HuaweiClient) Name() string { return ProviderHuawei }

func (c *HuaweiClient) Exchange(ctx context.Context, cred Credentials) (*Identity, error) {
	if c.clientID == "" || c.secret == "" {
		return nil, ErrNotConfigured
	}
	if strings.TrimSpace(cred.Code) == "" {
		return nil, ErrDenied
	}
	ctx, cancel := context.WithTimeout(ctx, oauthTimeout)
	defer cancel()
	var token struct {
		Access string `json:"access_token"`
	}
	err := c.post(ctx, "https://oauth-login.cloud.huawei.com/oauth2/v3/token", url.Values{
		"grant_type": {"authorization_code"}, "code": {cred.Code}, "client_id": {c.clientID}, "client_secret": {c.secret},
	}, &token)
	if err != nil {
		return nil, err
	}
	if token.Access == "" {
		return nil, ErrDenied
	}
	var info struct {
		ClientID string      `json:"client_id"`
		OpenID   string      `json:"open_id"`
		UnionID  string      `json:"union_id"`
		Expires  json.Number `json:"expire_in"`
	}
	err = c.post(ctx, "https://oauth-api.cloud.huawei.com/rest.php?nsp_fmt=JSON&nsp_svc=huawei.oauth2.user.getTokenInfo",
		url.Values{"access_token": {token.Access}, "open_id": {"OPENID"}}, &info)
	if err != nil {
		return nil, err
	}
	remaining, err := info.Expires.Int64()
	if err != nil || remaining <= 0 || info.ClientID != c.clientID || strings.TrimSpace(info.OpenID) == "" {
		return nil, ErrDenied
	}
	return &Identity{Provider: ProviderHuawei, OpenID: info.OpenID, UnionID: info.UnionID}, nil
}

func (c *HuaweiClient) post(ctx context.Context, endpoint string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return ErrUnavailable
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.client.Do(req)
	if err != nil {
		return ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == 400 || resp.StatusCode == 401 {
		return ErrDenied
	}
	if resp.StatusCode != 200 {
		return ErrUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil || len(data) > maxResponseBytes || json.Unmarshal(data, out) != nil {
		return ErrUnavailable
	}
	return nil
}
