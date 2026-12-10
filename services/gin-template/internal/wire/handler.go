package wire

import (
	"github.com/google/wire"

	"aurvis.cn/crane-starter/gin-template/internal/api/handler"
	"aurvis.cn/crane-starter/gin-template/internal/membership"
	"aurvis.cn/crane-starter/gin-template/internal/presence"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/storage"
)

// HandlerSet Handler 层 Provider 集合
var HandlerSet = wire.NewSet(
	ProvideHandler,
)

// ProvideHandler 提供主 Handler
func ProvideHandler(
	userService service.UserService,
	authService service.AuthService,
	accountService service.AccountService,
	articleService service.ArticleService,
	siteAssetService service.SiteAssetService,
	appVersionService service.AppVersionService,
	feedbackService service.FeedbackService,
	uploader storage.Uploader,
	presenceService *presence.Service,
	membershipService *membership.Service,
) *handler.Handler {
	return handler.NewHandler(userService, authService, accountService, articleService, siteAssetService, appVersionService, feedbackService, uploader, presenceService, membershipService)
}
