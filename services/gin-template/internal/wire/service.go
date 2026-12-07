package wire

import (
	"github.com/google/wire"

	"github.com/d60-Lab/gin-template/internal/repository"
	"github.com/d60-Lab/gin-template/internal/service"
	"github.com/d60-Lab/gin-template/pkg/config"
)

// ServiceSet 服务层 Provider 集合
var ServiceSet = wire.NewSet(
	ProvideUserService,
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
