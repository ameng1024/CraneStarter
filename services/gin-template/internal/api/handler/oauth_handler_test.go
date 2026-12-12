package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/service"
)

// fakeOAuthService 记收入参，按预设返回
type fakeOAuthService struct {
	service.OAuthService
	loginResp *dto.OAuthLoginResponse
	loginErr  error
	sendResp  *dto.SendPhoneCodeResponse
	sendErr   error
	bindResp  *dto.LoginResponse
	bindErr   error

	loginReq *dto.OAuthLoginRequest
	sendReq  *dto.OAuthSendCodeRequest
	bindReq  *dto.OAuthBindRequest
}

func (s *fakeOAuthService) Login(_ context.Context, req *dto.OAuthLoginRequest, _ string) (*dto.OAuthLoginResponse, error) {
	s.loginReq = req
	return s.loginResp, s.loginErr
}

func (s *fakeOAuthService) SendBindCode(_ context.Context, req *dto.OAuthSendCodeRequest, _ string) (*dto.SendPhoneCodeResponse, error) {
	s.sendReq = req
	return s.sendResp, s.sendErr
}

func (s *fakeOAuthService) Bind(_ context.Context, req *dto.OAuthBindRequest, _ string) (*dto.LoginResponse, error) {
	s.bindReq = req
	return s.bindResp, s.bindErr
}

// newOAuthTestRouter 只挂第三方登录的三条路由，带上和线上一致的参数校验
func newOAuthTestRouter(fake *fakeOAuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewHandler(nil, nil, fake, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	_, r := gin.CreateTestContext(httptest.NewRecorder())
	r.POST("/oauth/login", middleware.Validation(&dto.OAuthLoginRequest{}), h.OAuthLogin)
	r.POST("/oauth/phone/code", middleware.Validation(&dto.OAuthSendCodeRequest{}), h.OAuthSendCode)
	r.POST("/oauth/bind", middleware.Validation(&dto.OAuthBindRequest{}), h.OAuthBind)
	return r
}

// postJSON 发请求并拆开响应信封，依次返回业务码、提示和 data（出错时 data 为空）
func postJSON(t *testing.T, r *gin.Engine, path, body string) (float64, string, map[string]any) {
	t.Helper()
	w := httptest.NewRecorder()
	req, err := http.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	// 业务错误也走 HTTP 200，真正的结果在信封的 code 里
	require.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())
	var resp struct {
		Code    int            `json:"code"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp), "body: %s", w.Body.String())
	return float64(resp.Code), resp.Message, resp.Data
}

func TestOAuthLoginReturnsTicketWhenPhoneNotBound(t *testing.T) {
	fake := &fakeOAuthService{loginResp: &dto.OAuthLoginResponse{
		BindRequired: true, Ticket: "ticket-1", Provider: "wechat", Nickname: "小明",
	}}

	code, _, data := postJSON(t, newOAuthTestRouter(fake), "/oauth/login", `{"provider":"wechat","code":"code-1"}`)

	assert.Equal(t, float64(0), code)
	assert.Equal(t, true, data["bind_required"])
	assert.Equal(t, "ticket-1", data["ticket"])
	assert.Equal(t, "小明", data["nickname"])
	// 还没登录，不带 Token
	assert.Equal(t, "", data["token"])
	require.NotNil(t, fake.loginReq)
	assert.Equal(t, "wechat", fake.loginReq.Provider)
	assert.Equal(t, "code-1", fake.loginReq.Code)
}

func TestOAuthLoginReturnsSessionWhenBound(t *testing.T) {
	fake := &fakeOAuthService{loginResp: &dto.OAuthLoginResponse{
		Provider: "wechat",
		Nickname: "账号昵称",
		LoginResponse: dto.LoginResponse{
			Token: "token-1", UserID: "u-1", Username: "user_u-1", Nickname: "账号昵称", Phone: "13800138000", Role: "user",
		},
	}}

	code, _, data := postJSON(t, newOAuthTestRouter(fake), "/oauth/login", `{"provider":"qq","access_token":"at-1","open_id":"o-1"}`)

	assert.Equal(t, float64(0), code)
	assert.Equal(t, false, data["bind_required"])
	assert.Equal(t, "token-1", data["token"])
	assert.Equal(t, "u-1", data["user_id"])
	assert.Equal(t, "13800138000", data["phone"])
	// 登录后的昵称以账号资料为准
	assert.Equal(t, "账号昵称", data["nickname"])
	require.NotNil(t, fake.loginReq)
	assert.Equal(t, "qq", fake.loginReq.Provider)
	assert.Equal(t, "at-1", fake.loginReq.AccessToken)
	assert.Equal(t, "o-1", fake.loginReq.OpenID)
}

func TestOAuthLoginErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode int
		wantMsg  string
	}{
		{"not configured", service.ErrOAuthNotConfigured, http.StatusServiceUnavailable, "该登录方式暂未开放"},
		{"denied", service.ErrOAuthDenied, http.StatusBadRequest, "授权已失效，请重新授权"},
		{"unavailable", service.ErrOAuthUnavailable, http.StatusServiceUnavailable, "第三方登录暂时不可用，请稍后再试或换一种方式登录"},
		{"unknown", errors.New("boom"), http.StatusInternalServerError, "internal server error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeOAuthService{loginErr: tt.err}

			code, msg, data := postJSON(t, newOAuthTestRouter(fake), "/oauth/login", `{"provider":"wechat","code":"c"}`)

			assert.Equal(t, float64(tt.wantCode), code)
			assert.Equal(t, tt.wantMsg, msg)
			assert.Empty(t, data)
		})
	}
}

func TestOAuthLoginRejectsUnsupportedProvider(t *testing.T) {
	fake := &fakeOAuthService{}

	code, _, _ := postJSON(t, newOAuthTestRouter(fake), "/oauth/login", `{"provider":"alipay","code":"c"}`)

	assert.Equal(t, float64(http.StatusBadRequest), code)
	assert.Nil(t, fake.loginReq, "参数不合法时不该去调平台")
}

func TestOAuthSendCode(t *testing.T) {
	t.Run("passes ticket and phone to the service", func(t *testing.T) {
		fake := &fakeOAuthService{sendResp: &dto.SendPhoneCodeResponse{ExpiresIn: 300, Cooldown: 60, DebugCode: "123456"}}

		code, _, data := postJSON(t, newOAuthTestRouter(fake), "/oauth/phone/code", `{"ticket":"ticket-1","phone":"13800138000"}`)

		assert.Equal(t, float64(0), code)
		assert.Equal(t, "123456", data["debug_code"])
		require.NotNil(t, fake.sendReq)
		assert.Equal(t, "ticket-1", fake.sendReq.Ticket)
		assert.Equal(t, "13800138000", fake.sendReq.Phone)
	})

	tests := []struct {
		name     string
		err      error
		wantCode int
		wantMsg  string
	}{
		{"expired ticket", service.ErrOAuthTicketInvalid, http.StatusBadRequest, "授权信息已过期，请重新登录"},
		{"cooldown", service.ErrCodeTooFrequent, http.StatusBadRequest, "验证码发送过于频繁，请 60 秒后再试"},
		{"sms not configured", service.ErrSMSNotConfigured, http.StatusServiceUnavailable, "短信服务未配置，暂时无法发送验证码"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeOAuthService{sendErr: tt.err}

			code, msg, _ := postJSON(t, newOAuthTestRouter(fake), "/oauth/phone/code", `{"ticket":"ticket-1","phone":"13800138000"}`)

			assert.Equal(t, float64(tt.wantCode), code)
			assert.Equal(t, tt.wantMsg, msg)
		})
	}
}

func TestOAuthBind(t *testing.T) {
	t.Run("binds and signs in", func(t *testing.T) {
		fake := &fakeOAuthService{bindResp: &dto.LoginResponse{
			Token: "token-1", UserID: "u-1", Username: "user_u-1", Nickname: "小明", Phone: "13800138000", Role: "user",
		}}

		code, _, data := postJSON(t, newOAuthTestRouter(fake), "/oauth/bind",
			`{"ticket":"ticket-1","phone":"13800138000","code":"123456","agree":true}`)

		assert.Equal(t, float64(0), code)
		assert.Equal(t, "token-1", data["token"])
		assert.Equal(t, "u-1", data["user_id"])
		require.NotNil(t, fake.bindReq)
		assert.Equal(t, "ticket-1", fake.bindReq.Ticket)
		assert.Equal(t, "13800138000", fake.bindReq.Phone)
		assert.Equal(t, "123456", fake.bindReq.Code)
		assert.True(t, fake.bindReq.Agree)
	})

	t.Run("agreement is off unless the user agreed", func(t *testing.T) {
		fake := &fakeOAuthService{bindErr: service.ErrAgreementRequired}

		code, msg, _ := postJSON(t, newOAuthTestRouter(fake), "/oauth/bind",
			`{"ticket":"ticket-1","phone":"13800138000","code":"123456"}`)

		assert.Equal(t, float64(http.StatusBadRequest), code)
		assert.Equal(t, "请先阅读并同意用户协议与隐私政策", msg)
		require.NotNil(t, fake.bindReq)
		assert.False(t, fake.bindReq.Agree)
	})

	tests := []struct {
		name     string
		err      error
		wantCode int
		wantMsg  string
	}{
		{"refuses to merge accounts", service.ErrOAuthAlreadyBound, http.StatusBadRequest, "该第三方账号已绑定了其他手机号，无法合并账号"},
		{"expired ticket", service.ErrOAuthTicketInvalid, http.StatusBadRequest, "授权信息已过期，请重新登录"},
		{"wrong code", service.ErrCodeInvalid, http.StatusBadRequest, "验证码错误或已过期，请重新获取"},
		{"disabled", service.ErrAccountDisabled, http.StatusForbidden, "账号已被禁用，请联系管理员"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeOAuthService{bindErr: tt.err}

			code, msg, _ := postJSON(t, newOAuthTestRouter(fake), "/oauth/bind",
				`{"ticket":"ticket-1","phone":"13800138000","code":"123456","agree":true}`)

			assert.Equal(t, float64(tt.wantCode), code)
			assert.Equal(t, tt.wantMsg, msg)
		})
	}

	t.Run("rejects malformed input", func(t *testing.T) {
		fake := &fakeOAuthService{}

		code, _, _ := postJSON(t, newOAuthTestRouter(fake), "/oauth/bind",
			`{"ticket":"ticket-1","phone":"1380013800","code":"12ab","agree":true}`)

		assert.Equal(t, float64(http.StatusBadRequest), code)
		assert.Nil(t, fake.bindReq)
	})
}

func TestHuaweiLoginReturnsBindingStep(t *testing.T) {
	fake := &fakeOAuthService{loginResp: &dto.OAuthLoginResponse{Provider: "huawei", BindRequired: true, Ticket: "sample"}}
	code, _, data := postJSON(t, newOAuthTestRouter(fake), "/oauth/login", `{"provider":"huawei","code":"sample-code"}`)
	require.Zero(t, code)
	require.Equal(t, "huawei", fake.loginReq.Provider)
	require.Equal(t, "sample-code", fake.loginReq.Code)
	require.Equal(t, true, data["bind_required"])
}
