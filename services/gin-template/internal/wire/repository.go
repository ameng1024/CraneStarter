package wire

import (
	"github.com/google/wire"
	"gorm.io/gorm"

	"github.com/d60-Lab/gin-template/internal/repository"
)

// RepositorySet 仓储层 Provider 集合
var RepositorySet = wire.NewSet(
	ProvideUserRepository,
	ProvideAccountRepository,
	ProvideArticleRepository,
	ProvideSiteAssetRepository,
)

// ProvideUserRepository 提供用户仓储
func ProvideUserRepository(db *gorm.DB) repository.UserRepository {
	return repository.NewUserRepository(db)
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
