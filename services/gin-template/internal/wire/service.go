package wire

import (
	"github.com/google/wire"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/membership"
	"aurvis.cn/crane-starter/gin-template/internal/messagecenter"
	"aurvis.cn/crane-starter/gin-template/internal/points"
	"aurvis.cn/crane-starter/gin-template/internal/presence"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/mail"
	"aurvis.cn/crane-starter/gin-template/pkg/sms"
)

// ServiceSet 服务层 Provider 集合
var ServiceSet = wire.NewSet(
	ProvideUserService,
	ProvidePhoneCodeService,
	ProvideAuthService,
	ProvideOAuthService,
	ProvideAccountService,
	ProvideArticleService,
	ProvideSiteAssetService,
	ProvideAppVersionService,
	ProvideFeedbackService,
	ProvideMessageCenter,
	ProvideMembership,
	ProvidePoints,
	ProvideRBACService,
	ProvideAuditService,
	ProvideDictionaryService,
	ProvideMediaService,
	ProvideDashboardService,
)

// ProvideMembership 提供会员权益服务
func ProvideMembership(db *gorm.DB, cfg *config.Config, pointsService *points.Service) *membership.Service {
	return membership.New(db, cfg, pointsService)
}

// ProvidePoints 提供积分服务
func ProvidePoints(db *gorm.DB) *points.Service {
	return points.New(db)
}

func ProvideMessageCenter(db *gorm.DB, mailer mail.Sender, cfg *config.Config) *messagecenter.Service {
	return messagecenter.New(db, mailer, sms.New(cfg.SMS))
}

// ProvideUserService 提供用户服务
func ProvideUserService(
	userRepo repository.UserRepository,
	cfg *config.Config,
) service.UserService {
	return service.NewUserService(userRepo, cfg)
}

// ProvidePhoneCodeService 提供统一的手机验证码服务
func ProvidePhoneCodeService(
	repo repository.VerifyCodeRepository,
	sender sms.CodeSender,
	cfg *config.Config,
) *service.PhoneCodeService {
	return service.NewPhoneCodeService(repo, sender, cfg)
}

// ProvideAuthService 提供官网注册 / 找回密码 / 手机号登录服务
func ProvideAuthService(
	userRepo repository.UserRepository,
	accountRepo repository.AccountRepository,
	codeRepo repository.EmailCodeRepository,
	phoneCodes *service.PhoneCodeService,
	cfg *config.Config,
	mailer mail.Sender,
) service.AuthService {
	return service.NewAuthService(userRepo, accountRepo, codeRepo, phoneCodes, cfg, mailer)
}

// ProvideOAuthService 提供第三方登录（微信 / QQ）服务
func ProvideOAuthService(
	userRepo repository.UserRepository,
	accountRepo repository.AccountRepository,
	phoneCodes *service.PhoneCodeService,
	cfg *config.Config,
) service.OAuthService {
	return service.NewOAuthService(userRepo, accountRepo, phoneCodes, cfg)
}

// ProvideAccountService 提供账户中心服务
func ProvideAccountService(
	userRepo repository.UserRepository,
	accountRepo repository.AccountRepository,
	phoneCodes *service.PhoneCodeService,
	cfg *config.Config,
) service.AccountService {
	return service.NewAccountService(userRepo, accountRepo, phoneCodes, cfg)
}

// ProvideArticleService 提供文章管理服务
func ProvideArticleService(
	articleRepo repository.ArticleRepository,
	userRepo repository.UserRepository,
) service.ArticleService {
	return service.NewArticleService(articleRepo, userRepo)
}

// ProvideSiteAssetService 提供站点素材服务
func ProvideSiteAssetService(repo repository.SiteAssetRepository) service.SiteAssetService {
	return service.NewSiteAssetService(repo)
}

// ProvideAppVersionService 提供 App 版本策略服务
func ProvideAppVersionService(repo repository.AppVersionRepository) service.AppVersionService {
	return service.NewAppVersionService(repo)
}

// ProvideFeedbackService 提供意见反馈服务
func ProvideFeedbackService(
	feedbackRepo repository.FeedbackRepository,
	userRepo repository.UserRepository,
) service.FeedbackService {
	return service.NewFeedbackService(feedbackRepo, userRepo)
}

// ProvideRBACService 提供角色权限服务
func ProvideRBACService(repo repository.RoleRepository) service.RBACService {
	return service.NewRBACService(repo)
}

// ProvideAuditService 提供操作审计服务
func ProvideAuditService(repo repository.AuditRepository) service.AuditService {
	return service.NewAuditService(repo)
}

// ProvideDictionaryService 提供数据字典服务
func ProvideDictionaryService(repo repository.DictionaryRepository) service.DictionaryService {
	return service.NewDictionaryService(repo)
}

// ProvideMediaService 提供媒体素材库服务
func ProvideMediaService(repo repository.MediaRepository) service.MediaService {
	return service.NewMediaService(repo)
}

// ProvideDashboardService 提供业务看板服务
func ProvideDashboardService(db *gorm.DB, presenceService *presence.Service) service.DashboardService {
	return service.NewDashboardService(db, presenceService)
}
