package wire

import (
	"github.com/google/wire"

	"github.com/d60-Lab/gin-template/internal/api/handler"
	"github.com/d60-Lab/gin-template/internal/presence"
	"github.com/d60-Lab/gin-template/internal/service"
	"github.com/d60-Lab/gin-template/pkg/storage"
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
) *handler.Handler {
	return handler.NewHandler(userService, authService, accountService, articleService, siteAssetService, appVersionService, feedbackService, uploader, presenceService)
}
