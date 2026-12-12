package oauth

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type huaweiTransport func(*http.Request) (*http.Response, error)

func (f huaweiTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestHuaweiExchange(t *testing.T) {
	c := NewHuaweiClient("123", "example")
	for _, tc := range []struct {
		name, body string
		valid      bool
	}{
		{"ok", `{"client_id":"123","open_id":"platform-id","union_id":"union","expire_in":600}`, true},
		{"expired", `{"client_id":"123","open_id":"platform-id","expire_in":0}`, false},
		{"different app", `{"client_id":"234","open_id":"platform-id","expire_in":600}`, false},
		{"no identity", `{"client_id":"123","expire_in":600}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c.client.Transport = huaweiTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				require.Equal(t, "POST", r.Method)
				require.NoError(t, r.ParseForm())
				body := tc.body
				if calls == 1 {
					require.Equal(t, "oauth-login.cloud.huawei.com", r.URL.Host)
					require.Equal(t, "auth code", r.PostForm.Get("code"))
					body = `{"access_token":"test"}`
				} else {
					require.Equal(t, "oauth-api.cloud.huawei.com", r.URL.Host)
					require.Equal(t, "test", r.PostForm.Get("access_token"))
					require.Equal(t, "OPENID", r.PostForm.Get("open_id"))
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			identity, err := c.Exchange(context.Background(), Credentials{Code: "auth code"})
			require.Equal(t, 2, calls)
			if !tc.valid {
				require.ErrorIs(t, err, ErrDenied)
				return
			}
			require.NoError(t, err)
			require.Equal(t, &Identity{Provider: "huawei", OpenID: "platform-id", UnionID: "union"}, identity)
		})
	}
}
