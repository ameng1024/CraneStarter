package wire

import (
	"github.com/google/wire"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/api/handler"
	"aurvis.cn/crane-starter/gin-template/internal/membership"
	"aurvis.cn/crane-starter/gin-template/internal/points"
	"aurvis.cn/crane-starter/gin-template/internal/presence"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/storage"
)

// HandlerSet Handler 层 Provider 集合
var HandlerSet = wire.NewSet(
	ProvideHandler,
)

// ProvideHandler 提供主 Handler
func ProvideHandler(db *gorm.DB,
	userService service.UserService,
	authService service.AuthService,
	oauthService service.OAuthService,
	accountService service.AccountService,
	articleService service.ArticleService,
	siteAssetService service.SiteAssetService,
	appVersionService service.AppVersionService,
	feedbackService service.FeedbackService,
	uploader storage.Uploader,
	presenceService *presence.Service,
	membershipService *membership.Service,
	rbacService service.RBACService,
	auditService service.AuditService,
	dictionaryService service.DictionaryService,
	mediaService service.MediaService,
	dashboardService service.DashboardService,
	pointsService *points.Service,
) *handler.Handler {
	return handler.NewHandler(userService, authService, oauthService, accountService, articleService, siteAssetService, appVersionService, feedbackService, uploader, presenceService, membershipService,
		rbacService, auditService, dictionaryService, mediaService, dashboardService, pointsService).WithSessionDB(db)
}
