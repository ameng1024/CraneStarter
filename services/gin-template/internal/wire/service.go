package wire

import (
	"github.com/google/wire"

	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/mail"
)

// ServiceSet 服务层 Provider 集合
var ServiceSet = wire.NewSet(
	ProvideUserService,
	ProvideAuthService,
	ProvideAccountService,
	ProvideArticleService,
	ProvideSiteAssetService,
	ProvideAppVersionService,
	ProvideFeedbackService,
)

// ProvideUserService 提供用户服务
func ProvideUserService(
	userRepo repository.UserRepository,
	cfg *config.Config,
) service.UserService {
	return service.NewUserService(userRepo, cfg)
}

// ProvideAuthService 提供官网注册 / 找回密码服务
func ProvideAuthService(
	userRepo repository.UserRepository,
	codeRepo repository.EmailCodeRepository,
	cfg *config.Config,
	mailer mail.Sender,
) service.AuthService {
	return service.NewAuthService(userRepo, codeRepo, cfg, mailer)
}

// ProvideAccountService 提供账户中心服务
func ProvideAccountService(
	userRepo repository.UserRepository,
	accountRepo repository.AccountRepository,
	cfg *config.Config,
) service.AccountService {
	return service.NewAccountService(userRepo, accountRepo, cfg)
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
