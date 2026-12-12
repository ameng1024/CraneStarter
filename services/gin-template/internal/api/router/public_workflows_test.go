package router

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/api/handler"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/membership"
	"aurvis.cn/crane-starter/gin-template/internal/messagecenter"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/points"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
	"aurvis.cn/crane-starter/gin-template/internal/testhttp"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/database"
	"aurvis.cn/crane-starter/gin-template/pkg/logger"
)

func TestPublicClientRoutes(t *testing.T) {
	require.NoError(t, logger.Init("release"))
	db := testdb.Open(t, &model.User{}, &model.AppVersionPolicy{}, &model.DictType{}, &model.DictItem{}, &model.SiteAsset{}, &model.Feedback{}, &model.Plan{})
	require.NoError(t, database.SeedDictionaries(db))
	require.NoError(t, db.Create(&model.AppVersionPolicy{ID: "android", Platform: "android", Enabled: true, MinVersion: "1.2.0", LatestVersion: "1.4.0"}).Error)
	score := points.New(db)
	feedback := service.NewFeedbackService(repository.NewFeedbackRepository(db), repository.NewUserRepository(db))
	catalog := service.NewDictionaryService(repository.NewDictionaryRepository(db))
	sites := service.NewSiteAssetService(repository.NewSiteAssetRepository(db))
	versions := service.NewAppVersionService(repository.NewAppVersionRepository(db))
	h := handler.NewHandler(nil, nil, nil, nil, nil, sites, versions, feedback, nil, nil,
		membership.New(db, nil, score), nil, nil, catalog, nil, nil, score).WithSessionDB(db)
	engine := gin.New()
	Setup(engine, h, &config.Config{}, nil, messagecenter.New(db, nil, nil))
	api := testhttp.API{T: t, Handler: engine}
	for _, tc := range []struct{ path, status string }{{"/health", "ok"}, {"/ready", "ready"}} {
		var data struct{ Status string }
		api.JSON("GET", tc.path, nil, &data)
		require.Equal(t, tc.status, data.Status)
	}
	// Same response shapes as the Android browser on a newly seeded instance.
	var dict dto.PublicDictResponse
	api.JSON("GET", "/api/v1/dicts/feedback_type", nil, &dict)
	require.Equal(t, "反馈类型", dict.Name)
	require.Len(t, dict.Items, 5)
	require.Equal(t, "功能建议", dict.Items[0].Value)
	api.Reject("GET", "/api/v1/dicts/nonexistent", nil, 404)
	var placement dto.SitePlacementResponse
	api.JSON("GET", "/api/v1/site/placements/home_banner", nil, &placement)
	require.Equal(t, "home_banner", placement.Position)
	require.Equal(t, []*dto.SiteAssetResponse{}, placement.Banner)
	require.Equal(t, []*dto.SiteAssetResponse{}, placement.UG)
	api.Reject("GET", "/api/v1/site/placements/INVALID", nil, 400)
	var plans struct{ List []membership.PlanView }
	api.JSON("GET", "/api/v1/membership/plans?channel=apple", nil, &plans)
	require.Equal(t, []membership.PlanView{}, plans.List)
	for _, tc := range []struct {
		version       string
		force, update bool
	}{
		{"1.1.9", true, true}, {"1.2.0", false, true}, {"1.4.0", false, false}, {"1.5.0", false, false},
	} {
		t.Run("android-"+tc.version, func(t *testing.T) {
			var policy dto.AppUpdateCheckResponse
			client := testhttp.API{T: t, Handler: engine}
			client.JSON("GET", "/api/v1/app/version/check?platform=android&version="+tc.version, nil, &policy)
			require.True(t, policy.Configured)
			require.Equal(t, tc.version, policy.CurrentVersion)
			require.Equal(t, tc.force, policy.ForceUpdate)
			require.Equal(t, tc.update, policy.HasUpdate)
		})
	}
	api.Reject("GET", "/api/v1/app/version/check?platform=android&version=invalid", nil, 400)
	var ticket dto.CreateFeedbackResponse
	req := dto.CreateFeedbackRequest{Kind: dict.Items[0].Value, Content: "增加离线阅读的功能", Source: "android"}
	api.JSON("POST", "/api/v1/feedback", req, &ticket)
	require.NotEmpty(t, ticket.ID)
	saved, err := feedback.Get(t.Context(), ticket.ID)
	require.NoError(t, err)
	require.Equal(t, req.Content, saved.Content)
	require.Equal(t, model.FeedbackStatusPending, saved.Status)
	api.Reject("POST", "/api/v1/feedback", gin.H{"kind": "其他", "content": "短"}, 400)
	api.Reject("POST", "/api/v1/feedback", gin.H{"kind": "其他", "content": 42}, 400)
}
