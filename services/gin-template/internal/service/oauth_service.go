package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/logger"
	"aurvis.cn/crane-starter/gin-template/pkg/oauth"
)

var (
	ErrOAuthNotConfigured = errors.New("oauth provider not configured")
	ErrOAuthDenied        = errors.New("oauth credentials rejected")
	ErrOAuthUnavailable   = errors.New("oauth provider unavailable")
	ErrOAuthTicketInvalid = errors.New("oauth ticket invalid or expired")
	ErrOAuthPhoneRequired = errors.New("phone binding required")
	ErrOAuthAlreadyBound  = errors.New("oauth identity already bound to another account")
)

const (
	// oauthTicketTTL 从第一次第三方登录到绑定完手机号的时限
	oauthTicketTTL = 10 * time.Minute
	// oauthTicketAudience ticket 的签发者和受众。它和登录 Token 用不同的密钥签名，彼此不能冒用。
	oauthTicketAudience = "crane-oauth-bind"

	nicknameMaxLength = 50
	avatarMaxLength   = 500
)

// OAuthService 第三方登录（微信、QQ、华为）。
//
// 身份核实分两步：客户端 SDK 授权后带回凭据，服务端拿凭据向平台换 openid；
// 这个 openid 绑过手机号就直接发 Token，没绑过就发一张限时 ticket，
// 客户端再用 ticket + 短信验证码完成绑定。要求绑定手机号是国内上线的合规要求，
// 也保证用户换了第三方账号还能靠手机号找回。
type OAuthService interface {
	LinkAccount(ctx context.Context, userID string, req *dto.OAuthLoginRequest) error
	Login(ctx context.Context, req *dto.OAuthLoginRequest, ip string) (*dto.OAuthLoginResponse, error)
	SendBindCode(ctx context.Context, req *dto.OAuthSendCodeRequest, ip string) (*dto.SendPhoneCodeResponse, error)
	Bind(ctx context.Context, req *dto.OAuthBindRequest, ip string) (*dto.LoginResponse, error)
}

type oauthService struct {
	userRepo    repository.UserRepository
	accountRepo repository.AccountRepository
	phoneCodes  *PhoneCodeService
	cfg         *config.Config
	providers   map[string]oauth.Provider
}

// NewOAuthService 创建第三方登录服务，渠道按配置里的凭据决定是否可用。
func NewOAuthService(
	userRepo repository.UserRepository,
	accountRepo repository.AccountRepository,
	phoneCodes *PhoneCodeService,
	cfg *config.Config,
) OAuthService {
	return newOAuthService(userRepo, accountRepo, phoneCodes, cfg, map[string]oauth.Provider{
		oauth.ProviderWeChat: oauth.NewWeChatClient(cfg.OAuth.WeChat.AppID, cfg.OAuth.WeChat.AppSecret),
		oauth.ProviderApple:  oauth.NewAppleClient(),
		oauth.ProviderHuawei: oauth.NewHuaweiClient(cfg.OAuth.Huawei.ClientID, cfg.OAuth.Huawei.ClientSecret),
		oauth.ProviderQQ:     oauth.NewQQClient(cfg.OAuth.QQ.AppID),
	})
}

func newOAuthService(
	userRepo repository.UserRepository,
	accountRepo repository.AccountRepository,
	phoneCodes *PhoneCodeService,
	cfg *config.Config,
	providers map[string]oauth.Provider,
) OAuthService {
	return &oauthService{
		userRepo:    userRepo,
		accountRepo: accountRepo,
		phoneCodes:  phoneCodes,
		cfg:         cfg,
		providers:   providers,
	}
}

func (s *oauthService) LinkAccount(ctx context.Context, userID string, req *dto.OAuthLoginRequest) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil || user.Disabled {
		return ErrAccountDisabled
	}
	if user.Phone == "" {
		return ErrOAuthPhoneRequired
	}
	provider := s.providers[req.Provider]
	if provider == nil {
		return ErrOAuthNotConfigured
	}
	identity, err := provider.Exchange(ctx, oauth.Credentials{
		Code: req.Code, AccessToken: req.AccessToken, OpenID: req.OpenID,
	})
	if err != nil {
		return translateOAuthError(err)
	}
	binding, err := s.findBinding(ctx, identity)
	if err != nil {
		return err
	}
	if binding != nil {
		if binding.UserID == userID {
			return nil
		}
		return ErrOAuthAlreadyBound
	}
	own, err := s.accountRepo.GetBinding(ctx, userID, identity.Provider)
	if err != nil {
		return err
	}
	if own != nil {
		return ErrBindingExists
	}
	return s.accountRepo.CreateOAuthBinding(ctx, oauthBinding(&model.UserBinding{ID: uuid.New().String()}, userID, identity))
}

func (s *oauthService) Login(ctx context.Context, req *dto.OAuthLoginRequest, ip string) (*dto.OAuthLoginResponse, error) {
	provider := s.providers[req.Provider]
	if provider == nil {
		return nil, ErrOAuthNotConfigured
	}

	identity, err := provider.Exchange(ctx, oauth.Credentials{
		Code:        req.Code,
		AccessToken: req.AccessToken,
		OpenID:      req.OpenID,
	})
	if err != nil {
		return nil, translateOAuthError(err)
	}

	binding, err := s.findBinding(ctx, identity)
	if err != nil {
		return nil, err
	}

	// 这个身份已经绑过手机号：直接登录
	if binding != nil {
		user, err := s.userRepo.GetByID(ctx, binding.UserID)
		if err != nil {
			return nil, err
		}
		if user != nil {
			login, err := s.signIn(ctx, user, ip)
			if err != nil {
				return nil, err
			}
			return &dto.OAuthLoginResponse{
				Provider:      identity.Provider,
				Nickname:      login.Nickname,
				LoginResponse: *login,
			}, nil
		}
		// 绑定指向的账号已经不存在：按第一次登录处理，绑定时把这一行挪到新账号名下
	}

	ticket, err := s.signTicket(identity)
	if err != nil {
		return nil, err
	}
	return &dto.OAuthLoginResponse{
		BindRequired: true,
		Ticket:       ticket,
		Provider:     identity.Provider,
		Nickname:     identity.Nickname,
	}, nil
}

func (s *oauthService) SendBindCode(ctx context.Context, req *dto.OAuthSendCodeRequest, ip string) (*dto.SendPhoneCodeResponse, error) {
	if _, err := s.parseTicket(req.Ticket); err != nil {
		return nil, err
	}
	phone := normalizePhone(req.Phone)
	if !isPhone(phone) {
		return nil, ErrInvalidPhone
	}
	// ticket 只证明第三方身份有效；这个手机号有没有注册过都要能收到短信，
	// 所以不走 /auth/phone/code 的 login 场景（那个场景对未注册手机号不发短信）。
	return s.phoneCodes.Send(ctx, phone, PhoneSceneOAuthBind, ip)
}

// Bind 用短信验证码把第三方身份绑到手机号上。
//
//	身份已经绑过账号 → 必须是同一个手机号，不会悄悄把两个账号合并；
//	手机号已经有账号 → 把第三方身份绑到这个账号上；
//	两边都是新的     → 新建账号。
func (s *oauthService) Bind(ctx context.Context, req *dto.OAuthBindRequest, ip string) (*dto.LoginResponse, error) {
	if !req.Agree {
		return nil, ErrAgreementRequired
	}
	identity, err := s.parseTicket(req.Ticket)
	if err != nil {
		return nil, err
	}
	phone := normalizePhone(req.Phone)
	if !isPhone(phone) {
		return nil, ErrInvalidPhone
	}
	// 先只校验不消费：绑定失败时验证码不该被白白用掉
	codeRecord, err := s.phoneCodes.Verify(ctx, phone, PhoneSceneOAuthBind, req.Code)
	if err != nil {
		return nil, err
	}

	binding, err := s.findBinding(ctx, identity)
	if err != nil {
		return nil, err
	}

	var user *model.User
	if binding != nil {
		user, err = s.userRepo.GetByID(ctx, binding.UserID)
		if err != nil {
			return nil, err
		}
		if user != nil {
			owner, err := s.userRepo.GetByPhone(ctx, phone)
			if err != nil {
				return nil, err
			}
			// 手机号属于别的账号，或者这个账号已经绑了另一个手机号：都不能替用户决定合并
			if (owner != nil && owner.ID != user.ID) || (user.Phone != "" && user.Phone != phone) {
				return nil, ErrOAuthAlreadyBound
			}
		}
	}
	if user == nil {
		owner, err := s.userRepo.GetByPhone(ctx, phone)
		if err != nil {
			return nil, err
		}
		if owner != nil {
			user = owner
		} else {
			// 两边都是新的：新建账号，昵称优先用第三方平台上的
			var phoneBinding *model.UserBinding
			user, phoneBinding = newPhoneAccount(phone, clipRunes(identity.Nickname, nicknameMaxLength))
			if err := s.userRepo.Create(ctx, user); err != nil {
				return nil, err
			}
			if s.accountRepo != nil {
				if err := s.accountRepo.SaveBinding(ctx, phoneBinding); err != nil {
					logger.Warn("create phone binding failed",
						zap.String("user_id", user.ID),
						zap.Error(err),
					)
				}
			}
		}
	}
	if user.Disabled {
		return nil, ErrAccountDisabled
	}

	if user.Phone == "" {
		user.Phone = phone
		if err := s.userRepo.Update(ctx, user); err != nil {
			return nil, err
		}
		s.savePhoneBinding(ctx, user.ID, phone)
	}
	if err := s.saveIdentityBinding(ctx, user.ID, identity, binding); err != nil {
		return nil, err
	}
	if err := s.phoneCodes.MarkUsed(ctx, codeRecord); err != nil {
		logger.Warn("mark oauth bind code used failed", zap.Error(err))
	}

	logger.Info("oauth identity bound",
		zap.String("provider", identity.Provider),
		zap.String("user_id", user.ID),
		zap.String("phone", maskPhone(phone)),
		zap.String("ip", ip),
	)
	return s.signIn(ctx, user, ip)
}

func (s *oauthService) signIn(ctx context.Context, user *model.User, ip string) (*dto.LoginResponse, error) {
	if user.Disabled {
		return nil, ErrAccountDisabled
	}
	return issueLoginToken(ctx, s.userRepo, s.cfg, user, ip)
}

// findBinding 按第三方身份找绑定。先比 openid；微信开放平台同一主体下
// Android、iOS 的 openid 各不相同，所以再按 unionid 找一次。
func (s *oauthService) findBinding(ctx context.Context, identity *oauth.Identity) (*model.UserBinding, error) {
	if s.accountRepo == nil {
		return nil, nil
	}
	binding, err := s.accountRepo.GetBindingByOpenID(ctx, identity.Provider, identity.OpenID)
	if err != nil || binding != nil || identity.UnionID == "" {
		return binding, err
	}
	return s.accountRepo.GetBindingByUnionID(ctx, identity.Provider, identity.UnionID)
}

// saveIdentityBinding 把第三方身份落到 userID 名下。
// 身份那一行如果挂在已经注销的账号上就挪过来；用户名下已有同渠道的行
// （比如账户中心联调时模拟出来的）就复用它，一个用户一个渠道只留一行。
func (s *oauthService) saveIdentityBinding(ctx context.Context, userID string, identity *oauth.Identity, binding *model.UserBinding) error {
	if s.accountRepo == nil {
		return nil
	}
	own, err := s.accountRepo.GetBinding(ctx, userID, identity.Provider)
	if err != nil {
		return err
	}
	if binding == nil {
		binding = own
	} else if own != nil && own.ID != binding.ID {
		if err := s.accountRepo.DeleteBinding(ctx, userID, identity.Provider); err != nil {
			return err
		}
	}
	if binding == nil {
		binding = &model.UserBinding{ID: uuid.New().String()}
	}

	return s.accountRepo.SaveBinding(ctx, oauthBinding(binding, userID, identity))
}

func oauthBinding(binding *model.UserBinding, userID string, identity *oauth.Identity) *model.UserBinding {
	binding.UserID = userID
	binding.Provider = identity.Provider
	binding.OpenID = identity.OpenID
	binding.UnionID = identity.UnionID
	// Account 是账户中心展示用的「账号」，第三方账号没有可读的号，退而用昵称
	binding.Account = identity.Nickname
	if binding.Account == "" {
		binding.Account = identity.OpenID
	}
	binding.Account = clipRunes(binding.Account, 100)
	binding.Nickname = clipRunes(identity.Nickname, 100)
	binding.Avatar = clipRunes(identity.Avatar, avatarMaxLength)
	binding.BoundAt = time.Now()
	return binding
}

// savePhoneBinding 手机号绑定是账户中心「已绑定手机号」的数据源。
// 手机号登录本身只依赖 users.phone，所以写失败只记日志。
func (s *oauthService) savePhoneBinding(ctx context.Context, userID, phone string) {
	if s.accountRepo == nil {
		return
	}
	binding, err := s.accountRepo.GetBinding(ctx, userID, model.BindingProviderPhone)
	if err != nil {
		logger.Warn("load phone binding failed", zap.String("user_id", userID), zap.Error(err))
		return
	}
	if binding == nil {
		binding = &model.UserBinding{ID: uuid.New().String(), UserID: userID, Provider: model.BindingProviderPhone}
	}
	binding.OpenID = phone
	binding.Account = phone
	binding.Nickname = phone
	binding.BoundAt = time.Now()
	if err := s.accountRepo.SaveBinding(ctx, binding); err != nil {
		logger.Warn("create phone binding failed", zap.String("user_id", userID), zap.Error(err))
	}
}

// oauthTicketClaims 第一次第三方登录后、绑定手机号之前，用 ticket 记住已经核实的身份。
// 不落库：签名里带着身份和过期时间，多实例部署也不用共享存储。
type oauthTicketClaims struct {
	Provider string `json:"provider"`
	OpenID   string `json:"open_id"`
	UnionID  string `json:"union_id,omitempty"`
	Nickname string `json:"nickname,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
	jwt.RegisteredClaims
}

// ticketKey 和登录 Token 的签名密钥不同，ticket 就算被当成 Bearer Token 也过不了登录校验，反过来也一样。
func (s *oauthService) ticketKey() []byte {
	sum := sha256.Sum256([]byte(s.cfg.JWT.Secret + ":oauth-ticket")) // pragma: allowlist secret
	return sum[:]
}

func (s *oauthService) signTicket(identity *oauth.Identity) (string, error) {
	now := time.Now()
	claims := oauthTicketClaims{
		Provider: identity.Provider,
		OpenID:   identity.OpenID,
		UnionID:  identity.UnionID,
		Nickname: clipRunes(identity.Nickname, 100),
		Avatar:   clipRunes(identity.Avatar, avatarMaxLength),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    oauthTicketAudience,
			Audience:  jwt.ClaimStrings{oauthTicketAudience},
			ExpiresAt: jwt.NewNumericDate(now.Add(oauthTicketTTL)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.ticketKey())
}

// parseTicket 验签并检查有效期。过期、篡改、不是 ticket 的 Token 一律视为无效。
func (s *oauthService) parseTicket(ticket string) (*oauth.Identity, error) {
	if ticket == "" {
		return nil, ErrOAuthTicketInvalid
	}
	parsed, err := jwt.ParseWithClaims(ticket, &oauthTicketClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrOAuthTicketInvalid
		}
		return s.ticketKey(), nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(oauthTicketAudience),
		jwt.WithAudience(oauthTicketAudience),
	)
	if err != nil || !parsed.Valid {
		return nil, ErrOAuthTicketInvalid
	}
	claims, ok := parsed.Claims.(*oauthTicketClaims)
	if !ok || claims.OpenID == "" {
		return nil, ErrOAuthTicketInvalid
	}
	return &oauth.Identity{
		Provider: claims.Provider,
		OpenID:   claims.OpenID,
		UnionID:  claims.UnionID,
		Nickname: claims.Nickname,
		Avatar:   claims.Avatar,
	}, nil
}

// translateOAuthError 把 pkg/oauth 的错误换成服务层的；调用方取消请求时原样返回。
// 平台不可用时把细节写进日志，接口上只给用户一句笼统的话。
func translateOAuthError(err error) error {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return err
	case errors.Is(err, oauth.ErrNotConfigured):
		return ErrOAuthNotConfigured
	case errors.Is(err, oauth.ErrDenied):
		return ErrOAuthDenied
	case errors.Is(err, oauth.ErrUnavailable):
		logger.Warn("oauth provider unavailable", zap.Error(err))
		return ErrOAuthUnavailable
	default:
		return err
	}
}

// clipRunes 按字符截断，不会把一个汉字切成两半；超长时补省略号。
func clipRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	if max <= 1 {
		return string(runes[:max])
	}
	return string(runes[:max-1]) + "…"
}
