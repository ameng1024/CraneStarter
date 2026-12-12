package service

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	corejwt "aurvis.cn/crane-starter/gin-template/pkg/jwt"
	"aurvis.cn/crane-starter/gin-template/pkg/oauth"
)

// fakeOAuthUserRepo 内存版用户仓储；第三方登录只会用到其中几个方法，其余返回空。
type fakeOAuthUserRepo struct {
	users map[string]*model.User
}

func (r *fakeOAuthUserRepo) Create(_ context.Context, user *model.User) error {
	if r.users == nil {
		r.users = map[string]*model.User{}
	}
	r.users[user.ID] = user
	return nil
}

func (r *fakeOAuthUserRepo) GetByID(_ context.Context, id string) (*model.User, error) {
	return r.users[id], nil
}

func (r *fakeOAuthUserRepo) GetByPhone(_ context.Context, phone string) (*model.User, error) {
	for _, user := range r.users {
		if user.Phone == phone {
			return user, nil
		}
	}
	return nil, nil
}

func (r *fakeOAuthUserRepo) Update(_ context.Context, _ *model.User) error { return nil }

func (r *fakeOAuthUserRepo) UpdateFields(_ context.Context, _ *model.User, _ ...string) error {
	return nil
}

func (r *fakeOAuthUserRepo) Delete(_ context.Context, id string) error {
	delete(r.users, id)
	return nil
}

func (r *fakeOAuthUserRepo) GetByIDs(_ context.Context, _ []string) ([]*model.User, error) {
	return nil, nil
}
func (r *fakeOAuthUserRepo) GetByUsername(_ context.Context, _ string) (*model.User, error) {
	return nil, nil
}
func (r *fakeOAuthUserRepo) GetByEmail(_ context.Context, _ string) (*model.User, error) {
	return nil, nil
}
func (r *fakeOAuthUserRepo) List(_ context.Context, _, _ int) ([]*model.User, error) {
	return nil, nil
}
func (r *fakeOAuthUserRepo) Search(_ context.Context, _ repository.ListFilter) ([]*model.User, error) {
	return nil, nil
}
func (r *fakeOAuthUserRepo) CountSearch(_ context.Context, _ repository.ListFilter) (int64, error) {
	return 0, nil
}
func (r *fakeOAuthUserRepo) CountByRole(_ context.Context, _ string) (int64, error) { return 0, nil }

// fakeOAuthAccountRepo 内存版账户中心仓储，只管绑定。
type fakeOAuthAccountRepo struct {
	repository.AccountRepository
	bindings []*model.UserBinding
}

func (r *fakeOAuthAccountRepo) CreateOAuthBinding(ctx context.Context, binding *model.UserBinding) error {
	return r.SaveBinding(ctx, binding)
}

func (r *fakeOAuthAccountRepo) ListBindings(_ context.Context, userID string) ([]*model.UserBinding, error) {
	var owned []*model.UserBinding
	for _, binding := range r.bindings {
		if binding.UserID == userID {
			owned = append(owned, binding)
		}
	}
	return owned, nil
}

func (r *fakeOAuthAccountRepo) GetBinding(_ context.Context, userID, provider string) (*model.UserBinding, error) {
	for _, binding := range r.bindings {
		if binding.UserID == userID && binding.Provider == provider {
			return binding, nil
		}
	}
	return nil, nil
}

func (r *fakeOAuthAccountRepo) GetBindingByAccount(_ context.Context, provider, account string) (*model.UserBinding, error) {
	for _, binding := range r.bindings {
		if binding.Provider == provider && binding.Account == account {
			return binding, nil
		}
	}
	return nil, nil
}

func (r *fakeOAuthAccountRepo) GetBindingByOpenID(_ context.Context, provider, openID string) (*model.UserBinding, error) {
	for _, binding := range r.bindings {
		if binding.Provider == provider && binding.OpenID == openID {
			return binding, nil
		}
	}
	return nil, nil
}

func (r *fakeOAuthAccountRepo) GetBindingByUnionID(_ context.Context, provider, unionID string) (*model.UserBinding, error) {
	for _, binding := range r.bindings {
		if binding.Provider == provider && binding.UnionID == unionID {
			return binding, nil
		}
	}
	return nil, nil
}

// SaveBinding 存一份副本，服务层之后改自己手里的指针不会影响已存下的行。
func (r *fakeOAuthAccountRepo) SaveBinding(_ context.Context, binding *model.UserBinding) error {
	stored := *binding
	for i, existing := range r.bindings {
		if existing.ID == binding.ID {
			r.bindings[i] = &stored
			return nil
		}
	}
	r.bindings = append(r.bindings, &stored)
	return nil
}

func (r *fakeOAuthAccountRepo) DeleteBinding(_ context.Context, userID, provider string) error {
	kept := r.bindings[:0]
	for _, binding := range r.bindings {
		if binding.UserID != userID || binding.Provider != provider {
			kept = append(kept, binding)
		}
	}
	r.bindings = kept
	return nil
}

func (r *fakeOAuthAccountRepo) ListNotifications(_ context.Context, _ string) ([]*model.UserNotificationSetting, error) {
	return nil, nil
}

func (r *fakeOAuthAccountRepo) SaveNotifications(_ context.Context, _ []model.UserNotificationSetting) error {
	return nil
}

// fakeOAuthProvider 假的第三方平台：直接给出身份或错误。
type fakeOAuthProvider struct {
	identity *oauth.Identity
	err      error
}

func (p *fakeOAuthProvider) Name() string { return oauth.ProviderWeChat }

func (p *fakeOAuthProvider) Exchange(context.Context, oauth.Credentials) (*oauth.Identity, error) {
	if p.err != nil {
		return nil, p.err
	}
	return p.identity, nil
}

var weChatIdentity = &oauth.Identity{
	Provider: oauth.ProviderWeChat,
	OpenID:   "o-android",
	UnionID:  "u-1",
	Nickname: "小明",
	Avatar:   "https://img.example.com/a.png",
}

func newTestOAuthService(t *testing.T, provider oauth.Provider) (*oauthService, *fakeOAuthUserRepo, *fakeOAuthAccountRepo) {
	t.Helper()
	userRepo := &fakeOAuthUserRepo{}
	accountRepo := &fakeOAuthAccountRepo{}
	// 开发环境下短信通道没配置时验证码直接回显，测试里据此拿到验证码
	phoneCodes, _ := newTestPhoneCodes("debug", &fakeCodeSender{})
	cfg := &config.Config{}
	cfg.Server.Mode = "debug"
	cfg.JWT.Secret = "test-secret"
	cfg.JWT.Expire = 3600
	svc := newOAuthService(userRepo, accountRepo, phoneCodes, cfg, map[string]oauth.Provider{
		oauth.ProviderWeChat: provider,
	})
	return svc.(*oauthService), userRepo, accountRepo
}

func seedOAuthUser(t *testing.T, repo *fakeOAuthUserRepo, id, phone string) *model.User {
	t.Helper()
	user := &model.User{ID: id, Username: "user_" + id, Phone: phone, Role: model.RoleUser, Nickname: "昵称" + id}
	require.NoError(t, repo.Create(context.Background(), user))
	return user
}

func oauthLogin(t *testing.T, svc *oauthService) *dto.OAuthLoginResponse {
	t.Helper()
	resp, err := svc.Login(context.Background(), &dto.OAuthLoginRequest{Provider: oauth.ProviderWeChat, Code: "code-1"}, "127.0.0.1")
	require.NoError(t, err)
	return resp
}

// issueBindCode 走一遍「第一次登录 → 发验证码」，返回 ticket 和回显的验证码。
func issueBindCode(t *testing.T, svc *oauthService, phone string) (string, string) {
	t.Helper()
	login := oauthLogin(t, svc)
	require.True(t, login.BindRequired)
	sent, err := svc.SendBindCode(context.Background(), &dto.OAuthSendCodeRequest{Ticket: login.Ticket, Phone: phone}, "127.0.0.1")
	require.NoError(t, err)
	require.NotEmpty(t, sent.DebugCode)
	return login.Ticket, sent.DebugCode
}

func TestOAuthLoginBoundIdentityIssuesToken(t *testing.T) {
	provider := &fakeOAuthProvider{identity: weChatIdentity}
	svc, userRepo, accountRepo := newTestOAuthService(t, provider)
	user := seedOAuthUser(t, userRepo, "u-1", "13800138000")
	require.NoError(t, accountRepo.SaveBinding(context.Background(), &model.UserBinding{
		ID: "b-1", UserID: user.ID, Provider: oauth.ProviderWeChat,
		OpenID: weChatIdentity.OpenID, UnionID: weChatIdentity.UnionID, Nickname: "微信里的名字",
	}))

	resp := oauthLogin(t, svc)

	assert.False(t, resp.BindRequired)
	assert.Empty(t, resp.Ticket)
	assert.Equal(t, user.ID, resp.UserID)
	assert.NotEmpty(t, resp.Token)
	// 已有账号以账号资料为准，不会被第三方昵称覆盖
	assert.Equal(t, "昵称u-1", resp.Nickname)
	assert.Equal(t, "13800138000", resp.Phone)
}

func TestOAuthLoginFindsAccountByUnionID(t *testing.T) {
	provider := &fakeOAuthProvider{identity: weChatIdentity}
	svc, userRepo, accountRepo := newTestOAuthService(t, provider)
	// 同一个微信开放平台主体下，iOS 应用登录时写下的 openid 和 Android 的不一样
	user := seedOAuthUser(t, userRepo, "u-1", "13800138000")
	require.NoError(t, accountRepo.SaveBinding(context.Background(), &model.UserBinding{
		ID: "b-ios", UserID: user.ID, Provider: oauth.ProviderWeChat,
		OpenID: "o-ios", UnionID: "u-1",
	}))

	resp := oauthLogin(t, svc)

	assert.False(t, resp.BindRequired)
	assert.Equal(t, user.ID, resp.UserID)
}

func TestOAuthLoginUnknownIdentityReturnsTicket(t *testing.T) {
	provider := &fakeOAuthProvider{identity: weChatIdentity}
	svc, _, _ := newTestOAuthService(t, provider)

	resp := oauthLogin(t, svc)

	assert.True(t, resp.BindRequired)
	assert.Equal(t, oauth.ProviderWeChat, resp.Provider)
	assert.Equal(t, "小明", resp.Nickname)
	assert.Empty(t, resp.Token)
	// ticket 能还原出核实过的身份
	identity, err := svc.parseTicket(resp.Ticket)
	require.NoError(t, err)
	assert.Equal(t, weChatIdentity, identity)
}

func TestOAuthLoginErrors(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*testing.T, *fakeOAuthUserRepo, *fakeOAuthAccountRepo) *fakeOAuthProvider
		wantErr error
	}{
		{
			name: "provider rejected the credentials",
			prepare: func(*testing.T, *fakeOAuthUserRepo, *fakeOAuthAccountRepo) *fakeOAuthProvider {
				return &fakeOAuthProvider{err: oauth.ErrDenied}
			},
			wantErr: ErrOAuthDenied,
		},
		{
			name: "provider not configured",
			prepare: func(*testing.T, *fakeOAuthUserRepo, *fakeOAuthAccountRepo) *fakeOAuthProvider {
				return &fakeOAuthProvider{err: oauth.ErrNotConfigured}
			},
			wantErr: ErrOAuthNotConfigured,
		},
		{
			name: "provider unreachable",
			prepare: func(*testing.T, *fakeOAuthUserRepo, *fakeOAuthAccountRepo) *fakeOAuthProvider {
				return &fakeOAuthProvider{err: oauth.ErrUnavailable}
			},
			wantErr: ErrOAuthUnavailable,
		},
		{
			name: "bound account is disabled",
			prepare: func(t *testing.T, userRepo *fakeOAuthUserRepo, accountRepo *fakeOAuthAccountRepo) *fakeOAuthProvider {
				user := seedOAuthUser(t, userRepo, "u-1", "13800138000")
				user.Disabled = true
				require.NoError(t, accountRepo.SaveBinding(context.Background(), &model.UserBinding{
					ID: "b-1", UserID: user.ID, Provider: oauth.ProviderWeChat, OpenID: weChatIdentity.OpenID,
				}))
				return &fakeOAuthProvider{identity: weChatIdentity}
			},
			wantErr: ErrAccountDisabled,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, userRepo, accountRepo := newTestOAuthService(t, nil)
			svc.providers[oauth.ProviderWeChat] = tt.prepare(t, userRepo, accountRepo)

			_, err := svc.Login(context.Background(), &dto.OAuthLoginRequest{Provider: oauth.ProviderWeChat, Code: "c"}, "")

			require.ErrorIs(t, err, tt.wantErr)
		})
	}

	svc, _, _ := newTestOAuthService(t, &fakeOAuthProvider{identity: weChatIdentity})
	_, err := svc.Login(context.Background(), &dto.OAuthLoginRequest{Provider: "alipay"}, "")
	require.ErrorIs(t, err, ErrOAuthNotConfigured)
}

func TestOAuthSendCodeNeedsValidTicket(t *testing.T) {
	svc, _, _ := newTestOAuthService(t, &fakeOAuthProvider{identity: weChatIdentity})

	_, err := svc.SendBindCode(context.Background(), &dto.OAuthSendCodeRequest{Ticket: "not-a-ticket", Phone: "13800138000"}, "")
	require.ErrorIs(t, err, ErrOAuthTicketInvalid)

	ticket, code := issueBindCode(t, svc, "13800138000")
	assert.NotEmpty(t, ticket)
	assert.Len(t, code, 6)

	_, err = svc.SendBindCode(context.Background(), &dto.OAuthSendCodeRequest{Ticket: ticket, Phone: "12345"}, "")
	require.ErrorIs(t, err, ErrInvalidPhone)
}

func TestOAuthBindFirstLoginCreatesAccount(t *testing.T) {
	svc, userRepo, accountRepo := newTestOAuthService(t, &fakeOAuthProvider{identity: weChatIdentity})
	ticket, code := issueBindCode(t, svc, "13800138000")

	resp, err := svc.Bind(context.Background(), &dto.OAuthBindRequest{
		Ticket: ticket, Phone: "13800138000", Code: code, Agree: true,
	}, "127.0.0.1")

	require.NoError(t, err)
	assert.NotEmpty(t, resp.Token)
	assert.Equal(t, model.RoleUser, resp.Role)
	// 微信给了昵称，新账号就用它
	assert.Equal(t, "小明", resp.Nickname)
	assert.Equal(t, "13800138000", resp.Phone)

	user := userRepo.users[resp.UserID]
	require.NotNil(t, user)
	assert.Equal(t, "13800138000", user.Phone)
	assert.Empty(t, user.Password)

	owned, err := accountRepo.ListBindings(context.Background(), user.ID)
	require.NoError(t, err)
	require.Len(t, owned, 2)
	var phoneBinding, weChatBinding *model.UserBinding
	for _, binding := range owned {
		switch binding.Provider {
		case model.BindingProviderPhone:
			phoneBinding = binding
		case oauth.ProviderWeChat:
			weChatBinding = binding
		}
	}
	require.NotNil(t, phoneBinding)
	assert.Equal(t, "13800138000", phoneBinding.OpenID)
	require.NotNil(t, weChatBinding)
	assert.Equal(t, "o-android", weChatBinding.OpenID)
	assert.Equal(t, "u-1", weChatBinding.UnionID)
	assert.Equal(t, "小明", weChatBinding.Account)

	// 验证码是一次性的，同一张 ticket 配同一个验证码不能再用
	_, err = svc.Bind(context.Background(), &dto.OAuthBindRequest{
		Ticket: ticket, Phone: "13800138000", Code: code, Agree: true,
	}, "")
	require.ErrorIs(t, err, ErrCodeInvalid)

	// 绑定之后再登录就不需要绑定步骤了
	assert.False(t, oauthLogin(t, svc).BindRequired)
}

func TestOAuthBindAttachesToExistingPhoneUser(t *testing.T) {
	svc, userRepo, accountRepo := newTestOAuthService(t, &fakeOAuthProvider{identity: weChatIdentity})
	user := seedOAuthUser(t, userRepo, "u-1", "13800138000")
	ticket, code := issueBindCode(t, svc, "13800138000")

	resp, err := svc.Bind(context.Background(), &dto.OAuthBindRequest{
		Ticket: ticket, Phone: "13800138000", Code: code, Agree: true,
	}, "")

	require.NoError(t, err)
	assert.Equal(t, user.ID, resp.UserID)
	// 已有账号的昵称不会因为绑了第三方账号而被改掉
	assert.Equal(t, "昵称u-1", resp.Nickname)
	assert.Len(t, userRepo.users, 1)
	binding, err := accountRepo.GetBinding(context.Background(), user.ID, oauth.ProviderWeChat)
	require.NoError(t, err)
	require.NotNil(t, binding)
	assert.Equal(t, "o-android", binding.OpenID)
}

// ticket 签发之后、绑定之前，同一个第三方身份又在别的设备上完成了绑定
// （比如 Android、iOS 同时登录）。这时身份已经有了归属，再拿 ticket 来绑手机号，
// 只有手机号和归属一致才放行，不会替用户把两个账号合并。
func TestOAuthBindAfterIdentityGotBoundElsewhere(t *testing.T) {
	tests := []struct {
		name string
		// 身份所属账号 A 原有的手机号；为空表示还没绑
		identityHas string
		// 这次要绑的手机号
		targetPhone string
		// 这个手机号是否已经属于另一个账号 B
		targetOwned bool
		// 期望登录成的账号；为空表示应当被拒绝
		wantUserID string
	}{
		{name: "same phone as the identity account", identityHas: "13800138002", targetPhone: "13800138002", wantUserID: "a"},
		{name: "identity account has no phone yet", identityHas: "", targetPhone: "13800138002", wantUserID: "a"},
		{name: "identity account already has another phone", identityHas: "13800138001", targetPhone: "13800138002", targetOwned: true},
		{name: "target phone belongs to another account", identityHas: "", targetPhone: "13800138002", targetOwned: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, userRepo, accountRepo := newTestOAuthService(t, &fakeOAuthProvider{identity: weChatIdentity})
			a := seedOAuthUser(t, userRepo, "a", tt.identityHas)
			if tt.targetOwned {
				seedOAuthUser(t, userRepo, "b", tt.targetPhone)
			}
			ticket, code := issueBindCode(t, svc, tt.targetPhone)
			// 签发 ticket 之后，这个身份才绑到账号 A 上
			require.NoError(t, accountRepo.SaveBinding(context.Background(), &model.UserBinding{
				ID: "b-a", UserID: a.ID, Provider: oauth.ProviderWeChat, OpenID: weChatIdentity.OpenID,
			}))

			resp, err := svc.Bind(context.Background(), &dto.OAuthBindRequest{
				Ticket: ticket, Phone: tt.targetPhone, Code: code, Agree: true,
			}, "")

			if tt.wantUserID == "" {
				require.ErrorIs(t, err, ErrOAuthAlreadyBound)
				// 被拒绝后谁都没被改动
				assert.Equal(t, tt.identityHas, a.Phone)
				binding, err := accountRepo.GetBinding(context.Background(), "b", oauth.ProviderWeChat)
				require.NoError(t, err)
				assert.Nil(t, binding)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantUserID, resp.UserID)
			assert.Equal(t, tt.targetPhone, a.Phone)
		})
	}
}

func TestOAuthBindValidatesInput(t *testing.T) {
	svc, userRepo, _ := newTestOAuthService(t, &fakeOAuthProvider{identity: weChatIdentity})
	seedOAuthUser(t, userRepo, "u-1", "13800138000")
	ticket, code := issueBindCode(t, svc, "13800138000")
	bind := func(req *dto.OAuthBindRequest) error {
		_, err := svc.Bind(context.Background(), req, "")
		return err
	}

	require.ErrorIs(t, bind(&dto.OAuthBindRequest{Ticket: ticket, Phone: "13800138000", Code: code}), ErrAgreementRequired)
	require.ErrorIs(t, bind(&dto.OAuthBindRequest{Ticket: ticket, Phone: "13800138000", Code: "000000", Agree: true}), ErrCodeInvalid)
	require.ErrorIs(t, bind(&dto.OAuthBindRequest{Ticket: "tampered", Phone: "13800138000", Code: code, Agree: true}), ErrOAuthTicketInvalid)

	// 过期的 ticket
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, oauthTicketClaims{
		Provider: oauth.ProviderWeChat,
		OpenID:   weChatIdentity.OpenID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    oauthTicketAudience,
			Audience:  jwt.ClaimStrings{oauthTicketAudience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
			NotBefore: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}).SignedString(svc.ticketKey())
	require.NoError(t, err)
	require.ErrorIs(t, bind(&dto.OAuthBindRequest{Ticket: expired, Phone: "13800138000", Code: code, Agree: true}), ErrOAuthTicketInvalid)

	// 登录 Token 不能当 ticket 用，即使它是用同一个 JWT 密钥签的
	sessionToken, err := corejwt.GenerateToken("u-1", "user_u-1", model.RoleUser, 0, "test-secret", 3600)
	require.NoError(t, err)
	require.ErrorIs(t, bind(&dto.OAuthBindRequest{Ticket: sessionToken, Phone: "13800138000", Code: code, Agree: true}), ErrOAuthTicketInvalid)

	// 上面的尝试都没有消费验证码，用正确的验证码仍然能绑上
	resp, err := svc.Bind(context.Background(), &dto.OAuthBindRequest{
		Ticket: ticket, Phone: "13800138000", Code: code, Agree: true,
	}, "")
	require.NoError(t, err)
	assert.Equal(t, "u-1", resp.UserID)
}

func TestOAuthBindReusesSimulatedBindingRow(t *testing.T) {
	svc, userRepo, accountRepo := newTestOAuthService(t, &fakeOAuthProvider{identity: weChatIdentity})
	user := seedOAuthUser(t, userRepo, "u-1", "13800138000")
	// 账户中心联调时模拟出来的微信绑定：openid 是随手生成的，不是真实身份
	require.NoError(t, accountRepo.SaveBinding(context.Background(), &model.UserBinding{
		ID: "simulated", UserID: user.ID, Provider: oauth.ProviderWeChat, OpenID: "simulated-openid",
	}))
	ticket, code := issueBindCode(t, svc, "13800138000")

	_, err := svc.Bind(context.Background(), &dto.OAuthBindRequest{
		Ticket: ticket, Phone: "13800138000", Code: code, Agree: true,
	}, "")

	require.NoError(t, err)
	// 一个用户一个渠道只留一行，而且现在是真实身份
	owned, err := accountRepo.ListBindings(context.Background(), user.ID)
	require.NoError(t, err)
	var weChatRows int
	for _, binding := range owned {
		if binding.Provider == oauth.ProviderWeChat {
			weChatRows++
			assert.Equal(t, "o-android", binding.OpenID)
		}
	}
	assert.Equal(t, 1, weChatRows)
}

func TestOAuthBindTakesOverOrphanedBinding(t *testing.T) {
	svc, _, accountRepo := newTestOAuthService(t, &fakeOAuthProvider{identity: weChatIdentity})
	// 这个微信身份原来绑的账号已经注销：绑定应该落到新账号上，而不是报「已绑定」
	require.NoError(t, accountRepo.SaveBinding(context.Background(), &model.UserBinding{
		ID: "b-orphan", UserID: "gone", Provider: oauth.ProviderWeChat, OpenID: weChatIdentity.OpenID,
	}))
	ticket, code := issueBindCode(t, svc, "13800138000")

	resp, err := svc.Bind(context.Background(), &dto.OAuthBindRequest{
		Ticket: ticket, Phone: "13800138000", Code: code, Agree: true,
	}, "")

	require.NoError(t, err)
	assert.NotEqual(t, "gone", resp.UserID)
	binding, err := accountRepo.GetBinding(context.Background(), resp.UserID, oauth.ProviderWeChat)
	require.NoError(t, err)
	require.NotNil(t, binding)
	assert.Equal(t, "b-orphan", binding.ID)
	orphan, err := accountRepo.GetBinding(context.Background(), "gone", oauth.ProviderWeChat)
	require.NoError(t, err)
	assert.Nil(t, orphan)
}

func TestClipRunes(t *testing.T) {
	assert.Equal(t, "小明", clipRunes("小明", 5))
	assert.Equal(t, "小明…", clipRunes("小明和小红", 3))
	assert.Equal(t, 5, len([]rune(clipRunes("字一二三四五六七八九十", 5))))
	assert.Equal(t, "", clipRunes("", 5))
}

func TestLinkOAuthAccountChecksOwnership(t *testing.T) {
	ctx := context.Background()
	provider := &fakeOAuthProvider{identity: weChatIdentity}
	svc, users, bindings := newTestOAuthService(t, provider)
	seedOAuthUser(t, users, "a", "13800000000")
	seedOAuthUser(t, users, "b", "13900000000")
	seedOAuthUser(t, users, "email-only", "")
	req := &dto.OAuthLoginRequest{Provider: oauth.ProviderWeChat, Code: "verified-code"}

	require.ErrorIs(t, svc.LinkAccount(ctx, "email-only", req), ErrOAuthPhoneRequired)
	require.NoError(t, svc.LinkAccount(ctx, "a", req))
	require.NoError(t, svc.LinkAccount(ctx, "a", req))
	require.ErrorIs(t, svc.LinkAccount(ctx, "b", req), ErrOAuthAlreadyBound)
	require.Len(t, bindings.bindings, 1)
	assert.Equal(t, "a", bindings.bindings[0].UserID)
	assert.Equal(t, weChatIdentity.OpenID, bindings.bindings[0].OpenID)

	other := *weChatIdentity
	other.OpenID = "different-openid"
	other.UnionID = ""
	provider.identity = &other
	require.ErrorIs(t, svc.LinkAccount(ctx, "a", req), ErrBindingExists)
	require.Len(t, bindings.bindings, 1)
}

func TestHuaweiFirstLoginThenReturn(t *testing.T) {
	ctx := context.Background()
	provider := &fakeOAuthProvider{identity: &oauth.Identity{Provider: oauth.ProviderHuawei, OpenID: "sample-huawei-id", UnionID: "sample-union"}}
	svc, _, _ := newTestOAuthService(t, provider)
	svc.providers[oauth.ProviderHuawei] = provider
	first, err := svc.Login(ctx, &dto.OAuthLoginRequest{Provider: "huawei", Code: "sample1"}, "127.0.0.1")
	require.NoError(t, err)
	require.True(t, first.BindRequired)
	require.Empty(t, first.Token)
	const phone = "13800138000"
	sms, err := svc.SendBindCode(ctx, &dto.OAuthSendCodeRequest{Ticket: first.Ticket, Phone: phone}, "127.0.0.1")
	require.NoError(t, err)
	bound, err := svc.Bind(ctx, &dto.OAuthBindRequest{Ticket: first.Ticket, Phone: phone, Code: sms.DebugCode, Agree: true}, "127.0.0.1")
	require.NoError(t, err)
	require.NotEmpty(t, bound.Token)
	again, err := svc.Login(ctx, &dto.OAuthLoginRequest{Provider: "huawei", Code: "sample2"}, "127.0.0.1")
	require.NoError(t, err)
	require.False(t, again.BindRequired)
	require.Equal(t, bound.UserID, again.UserID)
	require.NotEmpty(t, again.Token)
}
