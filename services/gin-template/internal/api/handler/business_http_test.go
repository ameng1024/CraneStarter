package handler

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
	"aurvis.cn/crane-starter/gin-template/internal/testhttp"
)

// Bind the actual request DTOs to handlers with a deterministic actor and isolated repositories.
func businessRoutes(t *testing.T) (*gin.Engine, testhttp.API) {
	t.Helper()
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("userID", "editor"); c.Set("username", "编辑") })
	return r, testhttp.API{T: t, Handler: r}
}

func TestArticleEditorHTTP(t *testing.T) {
	db := testdb.Open(t, &model.User{}, &model.ArticleCategory{}, &model.Article{})
	require.NoError(t, db.Create(&model.User{ID: "editor", Username: "writer"}).Error)
	h := &Handler{articleService: service.NewArticleService(repository.NewArticleRepository(db), repository.NewUserRepository(db))}
	r, api := businessRoutes(t)
	r.POST("/categories", middleware.Validation(&dto.CategoryRequest{}), h.CreateArticleCategory)
	r.PUT("/categories/:id", middleware.Validation(&dto.UpdateCategoryRequest{}), h.UpdateArticleCategory)
	r.GET("/categories", h.ListArticleCategories)
	r.DELETE("/categories/:id", middleware.Validation(&dto.CategoryIDRequest{}), h.DeleteArticleCategory)
	r.POST("/articles", middleware.Validation(&dto.CreateArticleRequest{}), h.CreateArticle)
	r.PUT("/articles/:id", middleware.Validation(&dto.UpdateArticleRequest{}), h.UpdateArticle)
	r.GET("/articles", middleware.Validation(&dto.ListArticlesRequest{}), h.ListArticles)
	r.GET("/articles/:id", middleware.Validation(&dto.ArticleIDRequest{}), h.GetArticle)
	r.DELETE("/articles/:id", middleware.Validation(&dto.ArticleIDRequest{}), h.DeleteArticle)
	var category dto.CategoryResponse
	api.JSON("POST", "/categories", gin.H{"name": "教程"}, &category)
	require.NotEmpty(t, category.ID)
	api.Reject("POST", "/categories", gin.H{"name": "教程"}, 400)
	categoryPath := "/categories/" + category.ID
	api.JSON("PUT", categoryPath, gin.H{"name": "使用指南"}, nil)
	var article dto.ArticleResponse
	api.Reject("POST", "/articles", gin.H{"title": "草稿", "category_id": "missing"}, 400)
	api.JSON("POST", "/articles", gin.H{"title": "文章", "category_id": category.ID, "content": "正文"}, &article)
	require.Equal(t, "writer", article.AuthorName)
	require.Equal(t, "使用指南", article.CategoryName)
	api.Reject("DELETE", categoryPath, nil, 400)
	path := "/articles/" + article.ID
	api.JSON("PUT", path, gin.H{"status": "published"}, nil)
	var public dto.ArticleResponse
	api.JSON("GET", path, nil, &public)
	require.NotEmpty(t, public.PublishedAt)
	require.Equal(t, "正文", public.Content)
	var page dto.ArticleListResponse
	api.JSON("GET", "/articles?page_size=1&status=published", nil, &page)
	require.Len(t, page.List, 1)
	require.Equal(t, article.ID, page.List[0].ID)
	var cats []dto.CategoryResponse
	api.JSON("GET", "/categories", nil, &cats)
	require.Len(t, cats, 1)
	require.EqualValues(t, 1, cats[0].ArticleCount)
	api.JSON("DELETE", path, nil, nil)
	api.Reject("GET", path, nil, 404)
	api.JSON("DELETE", categoryPath, nil, nil)
}

func TestFeedbackHTTPReportsAlreadyHandled(t *testing.T) {
	db := testdb.Open(t, &model.User{}, &model.Feedback{})
	h := &Handler{feedbackService: service.NewFeedbackService(repository.NewFeedbackRepository(db), repository.NewUserRepository(db))}
	r, api := businessRoutes(t)
	r.POST("/feedback", middleware.Validation(&dto.CreateFeedbackRequest{}), h.CreateFeedback)
	r.GET("/feedbacks", middleware.Validation(&dto.ListFeedbacksRequest{}), h.ListFeedbacks)
	r.GET("/feedbacks/:id", middleware.Validation(&dto.FeedbackIDRequest{}), h.GetFeedback)
	r.PATCH("/feedbacks/:id", middleware.Validation(&dto.HandleFeedbackRequest{}), h.HandleFeedback)
	var ticket dto.CreateFeedbackResponse
	api.JSON("POST", "/feedback", gin.H{"kind": "功能建议", "content": "希望增加夜间模式", "source": "android"}, &ticket)
	path := "/feedbacks/" + ticket.ID
	api.JSON("PATCH", path, gin.H{"status": "done", "admin_note": "已排期"}, nil)
	api.Reject("PATCH", path, gin.H{"status": "done", "admin_note": "覆盖"}, 409)
	var detail dto.FeedbackResponse
	api.JSON("GET", path, nil, &detail)
	require.Equal(t, "已排期", detail.AdminNote)
	require.Equal(t, "编辑", detail.HandledBy)
	var page dto.FeedbackListResponse
	api.JSON("GET", "/feedbacks?source=android&status=done", nil, &page)
	require.Len(t, page.List, 1)
	require.Equal(t, ticket.ID, page.List[0].ID)
	require.EqualValues(t, 1, page.DoneCount)
	api.Reject("GET", "/feedbacks/missing", nil, 404)
}

func TestProfilePreferencesHTTP(t *testing.T) {
	db := testdb.Open(t, &model.User{}, &model.UserNotificationSetting{}, &model.UserBinding{})
	require.NoError(t, db.Create(&model.User{ID: "editor", Username: "writer"}).Error)
	h := &Handler{accountService: service.NewAccountService(repository.NewUserRepository(db), repository.NewAccountRepository(db), nil, nil)}
	r, api := businessRoutes(t)
	r.GET("/profile", h.GetProfile)
	r.PUT("/profile", middleware.Validation(&dto.UpdateProfileRequest{}), h.UpdateProfile)
	r.GET("/overview", h.GetAccountOverview)
	r.GET("/bindings", h.ListBindings)
	r.GET("/notifications", h.ListNotifications)
	r.PUT("/notifications", middleware.Validation(&dto.UpdateNotificationRequest{}), h.UpdateNotifications)
	api.Reject("PUT", "/profile", gin.H{"nickname": "  "}, 400)
	api.JSON("PUT", "/profile", gin.H{"nickname": " 读者 "}, nil)
	var profile dto.ProfileResponse
	api.JSON("GET", "/profile", nil, &profile)
	require.Equal(t, "读者", profile.Nickname)
	var bindings []dto.BindingItem
	api.JSON("GET", "/bindings", nil, &bindings)
	require.NotEmpty(t, bindings)
	var prefs []dto.NotificationItem
	api.JSON("GET", "/notifications", nil, &prefs)
	require.Len(t, prefs, 3)
	api.JSON("PUT", "/notifications", gin.H{"items": []gin.H{{"key": "user-message", "enabled": false}}}, nil)
	api.Reject("PUT", "/notifications", gin.H{"items": []gin.H{{"key": "unknown", "enabled": true}}}, 400)
	var overview dto.AccountOverviewResponse
	api.JSON("GET", "/overview", nil, &overview)
	require.Equal(t, profile.Nickname, overview.Profile.Nickname)
	require.Len(t, overview.Notifications, 3)
	require.Equal(t, "user-message", overview.Notifications[0].Key)
	require.False(t, overview.Notifications[0].Enabled)
}

func TestAdminSiteEditsPropagateToPlacement(t *testing.T) {
	db := testdb.Open(t, &model.SiteAsset{}, &model.MediaAsset{})
	h := &Handler{siteAssetService: service.NewSiteAssetService(repository.NewSiteAssetRepository(db)), media: service.NewMediaService(repository.NewMediaRepository(db))}
	r, api := businessRoutes(t)
	r.GET("/media", middleware.Validation(&dto.ListMediaRequest{}), h.ListMedia)
	r.DELETE("/media/:id", middleware.Validation(&dto.MediaIDRequest{}), h.DeleteMedia)
	r.GET("/assets", middleware.Validation(&dto.ListSiteAssetsRequest{}), h.ListSiteAssets)
	r.POST("/assets", middleware.Validation(&dto.CreateSiteAssetRequest{}), h.CreateSiteAsset)
	r.PUT("/assets/:id", middleware.Validation(&dto.UpdateSiteAssetRequest{}), h.UpdateSiteAsset)
	r.DELETE("/assets/:id", middleware.Validation(&dto.SiteAssetIDRequest{}), h.DeleteSiteAsset)
	r.GET("/placements/:position", middleware.Validation(&dto.SitePlacementRequest{}), h.GetSitePlacement)
	require.NoError(t, h.media.Record(t.Context(), &dto.MediaAssetResponse{Kind: "image", Name: "海报", URL: "/uploads/banner.png", Size: 128}))
	var media dto.ListMediaResponse
	api.JSON("GET", "/media?kind=image", nil, &media)
	require.Len(t, media.List, 1)
	var asset dto.SiteAssetResponse
	req := dto.CreateSiteAssetRequest{Position: "home_banner", Type: "banner", Title: "活动"}
	api.Reject("POST", "/assets", req, 400)
	req.Image = media.List[0].URL
	api.JSON("POST", "/assets", req, &asset)
	var home dto.SitePlacementResponse
	api.JSON("GET", "/placements/home_banner", nil, &home)
	require.Len(t, home.Banner, 1)
	require.Equal(t, req.Image, home.Banner[0].Image)
	api.JSON("PUT", "/assets/"+asset.ID, gin.H{"status": "disabled"}, nil)
	var page dto.SiteAssetListResponse
	api.JSON("GET", "/assets?status=disabled", nil, &page)
	require.Len(t, page.List, 1)
	require.Equal(t, asset.ID, page.List[0].ID)
	api.JSON("GET", "/placements/home_banner", nil, &home)
	require.Empty(t, home.Banner)
	api.JSON("DELETE", "/assets/"+asset.ID, nil, nil)
	api.Reject("DELETE", "/assets/"+asset.ID, nil, 404)
	api.JSON("DELETE", "/media/"+media.List[0].ID, nil, nil)
	api.Reject("DELETE", "/media/"+media.List[0].ID, nil, 404)
}
