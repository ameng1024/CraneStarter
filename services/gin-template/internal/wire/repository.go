package wire

import (
	"github.com/google/wire"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/messagecenter"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
)

// RepositorySet 仓储层 Provider 集合
var RepositorySet = wire.NewSet(
	ProvideUserRepository,
	ProvideEmailCodeRepository,
	ProvideVerifyCodeRepository,
	ProvideAccountRepository,
	ProvideArticleRepository,
	ProvideSiteAssetRepository,
	ProvideAppVersionRepository,
	ProvideFeedbackRepository,
	ProvideRoleRepository,
	ProvideAuditRepository,
	ProvideDictionaryRepository,
	ProvideMediaRepository,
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
	return repository.NewTicketRepository(db, messagecenter.NotifyTicketClosed)
}

// ProvideRoleRepository 提供角色权限仓储
func ProvideRoleRepository(db *gorm.DB) repository.RoleRepository {
	return repository.NewRoleRepository(db)
}

// ProvideAuditRepository 提供审计日志仓储
func ProvideAuditRepository(db *gorm.DB) repository.AuditRepository {
	return repository.NewAuditRepository(db)
}

// ProvideDictionaryRepository 提供数据字典仓储
func ProvideDictionaryRepository(db *gorm.DB) repository.DictionaryRepository {
	return repository.NewDictionaryRepository(db)
}

// ProvideMediaRepository 提供媒体素材仓储
func ProvideMediaRepository(db *gorm.DB) repository.MediaRepository {
	return repository.NewMediaRepository(db)
}

// ProvideVerifyCodeRepository 提供手机验证码仓储
func ProvideVerifyCodeRepository(db *gorm.DB) repository.VerifyCodeRepository {
	return repository.NewVerifyCodeRepository(db)
}
