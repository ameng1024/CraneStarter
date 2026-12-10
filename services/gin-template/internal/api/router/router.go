package router

import (
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"aurvis.cn/crane-starter/gin-template/internal/api/handler"
	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/hostmonitor"
	"aurvis.cn/crane-starter/gin-template/internal/messagecenter"
	_ "aurvis.cn/crane-starter/gin-template/openapi" // swagger docs
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// Setup 设置路由
func Setup(r *gin.Engine, h *handler.Handler, cfg *config.Config, monitor *hostmonitor.Monitor, messages *messagecenter.Service) {
	// 全局中间件
	r.Use(middleware.CORS())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(gzip.Gzip(gzip.DefaultCompression))

	// 可选的 Sentry 中间件
	if cfg.Sentry.Enabled {
		r.Use(middleware.Sentry())
	}

	// 可选的 OpenTelemetry 中间件
	if cfg.Tracing.Enabled {
		r.Use(middleware.Tracing(cfg.Tracing.ServiceName))
	}

	// 可选的 Pprof 性能分析
	if cfg.Pprof.Enabled {
		middleware.Pprof(r)
	}

	// Swagger 文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 用户上传的头像等静态资源
	r.Static("/uploads", "./uploads")

	// 健康检查
	r.GET("/health", h.HealthCheck)

	// API 版本分组
	v1 := r.Group("/api/v1")
	{
		// 认证相关
		auth := v1.Group("/auth")
		{
			auth.POST("/login", middleware.Validation(&dto.LoginRequest{}), h.Login)
			auth.POST("/sms-code", middleware.Validation(&dto.SendCodeRequest{}), h.SendLoginCode)
			// 官网注册与找回密码（公开）
			auth.POST("/register", middleware.Validation(&dto.RegisterRequest{}), h.Register)
			auth.POST("/password/code", middleware.Validation(&dto.SendEmailCodeRequest{}), h.SendResetCode)
			auth.POST("/password/reset", middleware.Validation(&dto.ResetPasswordRequest{}), h.ResetPassword)
			auth.POST("/logout", middleware.Auth(cfg, h.CheckSession), h.Logout)
		}

		// 文件上传（对象存储）
		v1.POST("/upload", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly(), h.UploadFile)

		// App 版本检查（公开，启动时调用）
		v1.GET("/app/version/check", middleware.Validation(&dto.CheckAppVersionRequest{}), h.CheckAppVersion)

		// 站点展位素材（App 端公开读取）
		v1.GET("/site/placements/:position", middleware.Validation(&dto.SitePlacementRequest{}), h.GetSitePlacement)

		// 意见反馈（游客可提交；登录用户自动关联账号）
		v1.POST("/feedback", middleware.OptionalAuth(cfg, h.CheckSession), middleware.Validation(&dto.CreateFeedbackRequest{}), h.CreateFeedback)

		// 用户模块（后台管理能力，仅系统账号可操作）
		users := v1.Group("/users")
		{
			users.POST("", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly(), middleware.Validation(&dto.CreateUserRequest{}), h.CreateUser)
			users.GET("", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly(), middleware.Validation(&dto.ListUsersRequest{}), h.ListUsers)
			// 用户详情与资料修改都只允许系统账号，避免普通用户查看他人资料或改写他人邮箱（配合找回密码可劫持账号）
			users.GET("/:id", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly(), middleware.Validation(&dto.GetUserRequest{}), h.GetUser)
			users.PUT("/:id", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly(), middleware.Validation(&dto.UpdateUserRequest{}), h.UpdateUser)
			users.DELETE("/:id", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly(), middleware.Validation(&dto.DeleteUserRequest{}), h.DeleteUser)
			// 运维动作：重置密码 / 启停账号 / 强制下线，均要求系统账号
			users.POST("/:id/password", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly(), middleware.Validation(&dto.ResetUserPasswordRequest{}), h.ResetUserPassword)
			users.PATCH("/:id/status", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly(), middleware.Validation(&dto.SetUserStatusRequest{}), h.SetUserStatus)
			users.POST("/:id/logout-all", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly(), middleware.Validation(&dto.LogoutAllRequest{}), h.LogoutUser)
		}

		// 在线状态：客户端心跳 + 后台在线列表
		// 用户侧只认自己的设备；后台侧需要系统账号
		presenceUser := v1.Group("/presence", middleware.Auth(cfg, h.CheckSession))
		presenceAdmin := v1.Group("/presence/admin", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly())
		if p := h.Presence(); p != nil {
			p.Register(presenceUser, presenceAdmin)
		}

		messages.Register(
			v1.Group("/messages", middleware.Auth(cfg, h.CheckSession)),
			v1.Group("/system/messages", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly()),
		)

		// 会员权益：公开付费墙与支付回调 + 登录用户 + 管理端
		if m := h.Membership(); m != nil {
			m.Register(
				v1.Group("/membership"),
				v1.Group("/membership", middleware.Auth(cfg, h.CheckSession)),
				v1.Group("/system/membership", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly()),
			)
		}

		// 账户中心（管理端个人中心 / 个人设置）
		account := v1.Group("/account", middleware.Auth(cfg, h.CheckSession))
		{
			account.GET("/profile", h.GetProfile)
			account.PUT("/profile", middleware.Validation(&dto.UpdateProfileRequest{}), h.UpdateProfile)
			account.GET("/overview", h.GetAccountOverview)

			account.GET("/bindings", h.ListBindings)
			account.POST("/bindings", middleware.Validation(&dto.BindProviderRequest{}), h.BindProvider)
			account.DELETE("/bindings/:provider", h.UnbindProvider)
			account.POST("/bindings/phone/code", middleware.Validation(&dto.SendCodeRequest{}), h.SendBindCode)

			account.PUT("/password", middleware.Validation(&dto.ChangePasswordRequest{}), h.ChangePassword)

			// 注销账号（单独页面调用，不在导航里露出）
			account.POST("/delete", middleware.Validation(&dto.DeleteAccountRequest{}), h.DeleteAccount)

			account.GET("/notifications", h.ListNotifications)
			account.PUT("/notifications", middleware.Validation(&dto.UpdateNotificationRequest{}), h.UpdateNotifications)

			account.POST("/avatar", h.UploadAvatar)
		}

		// 内容管理（CMS 文章 / 分类，仅系统账号）
		content := v1.Group("/content", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly())
		{
			content.GET("/articles", middleware.Validation(&dto.ListArticlesRequest{}), h.ListArticles)
			content.POST("/articles", middleware.Validation(&dto.CreateArticleRequest{}), h.CreateArticle)
			content.GET("/articles/:id", middleware.Validation(&dto.ArticleIDRequest{}), h.GetArticle)
			content.PUT("/articles/:id", middleware.Validation(&dto.UpdateArticleRequest{}), h.UpdateArticle)
			content.DELETE("/articles/:id", middleware.Validation(&dto.ArticleIDRequest{}), h.DeleteArticle)

			content.GET("/categories", h.ListArticleCategories)
			content.POST("/categories", middleware.Validation(&dto.CategoryRequest{}), h.CreateArticleCategory)
			content.PUT("/categories/:id", middleware.Validation(&dto.UpdateCategoryRequest{}), h.UpdateArticleCategory)
			content.DELETE("/categories/:id", middleware.Validation(&dto.CategoryIDRequest{}), h.DeleteArticleCategory)
		}

		// 站点管理（Banner / UG 运营位，仅系统账号）
		// 系统配置（App 版本与强制更新）
		system := v1.Group("/system", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly())
		{
			system.GET("/overview", func(c *gin.Context) {
				c.Header("Cache-Control", "no-store")
				response.Success(c, monitor.Overview())
			})
			system.GET("/app-versions", h.ListAppVersionPolicies)
			system.PUT("/app-versions/:platform", middleware.Validation(&dto.UpdateAppVersionPolicyRequest{}), h.UpdateAppVersionPolicy)

			system.GET("/feedbacks", middleware.Validation(&dto.ListFeedbacksRequest{}), h.ListFeedbacks)
			system.GET("/feedbacks/:id", middleware.Validation(&dto.FeedbackIDRequest{}), h.GetFeedback)
			system.PATCH("/feedbacks/:id", middleware.Validation(&dto.HandleFeedbackRequest{}), h.HandleFeedback)
		}

		site := v1.Group("/site", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly())
		{
			site.GET("/assets", middleware.Validation(&dto.ListSiteAssetsRequest{}), h.ListSiteAssets)
			site.POST("/assets", middleware.Validation(&dto.CreateSiteAssetRequest{}), h.CreateSiteAsset)
			site.PUT("/assets/:id", middleware.Validation(&dto.UpdateSiteAssetRequest{}), h.UpdateSiteAsset)
			site.DELETE("/assets/:id", middleware.Validation(&dto.SiteAssetIDRequest{}), h.DeleteSiteAsset)
		}

		// AI 能力（试点：自然语言生成后台界面，仅系统账号）
		aiGroup := v1.Group("/ai", middleware.Auth(cfg, h.CheckSession), middleware.AdminOnly())
		{
			aiGroup.POST("/chat", middleware.Validation(&dto.AIChatRequest{}), h.AIChat)
		}
	}
}
