package wire

import (
	"github.com/google/wire"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/repository"
)

// RepositorySet 仓储层 Provider 集合
var RepositorySet = wire.NewSet(
	ProvideUserRepository,
	ProvideEmailCodeRepository,
	ProvideAccountRepository,
	ProvideArticleRepository,
	ProvideSiteAssetRepository,
	ProvideAppVersionRepository,
	ProvideFeedbackRepository,
)

// ProvideUserRepository 提供用户仓储
func ProvideUserRepository(db *gorm.DB) repository.UserRepository {
	return repository.NewUserRepository(db)
}

// ProvideEmailCodeRepository 提供邮箱验证码仓储
func ProvideEmailCodeRepository(db *gorm.DB) repository.EmailCodeRepository {
	return repository.NewEmailCodeRepository(db)
}

// ProvideAccountRepository 提供账户中心仓储
func ProvideAccountRepository(db *gorm.DB) repository.AccountRepository {
	return repository.NewAccountRepository(db)
}

// ProvideArticleRepository 提供文章仓储
func ProvideArticleRepository(db *gorm.DB) repository.ArticleRepository {
	return repository.NewArticleRepository(db)
}

// ProvideSiteAssetRepository 提供站点素材仓储
func ProvideSiteAssetRepository(db *gorm.DB) repository.SiteAssetRepository {
	return repository.NewSiteAssetRepository(db)
}

// ProvideAppVersionRepository 提供 App 版本策略仓储
func ProvideAppVersionRepository(db *gorm.DB) repository.AppVersionRepository {
	return repository.NewAppVersionRepository(db)
}

// ProvideFeedbackRepository 提供意见反馈仓储
func ProvideFeedbackRepository(db *gorm.DB) repository.FeedbackRepository {
	return repository.NewFeedbackRepository(db)
}
