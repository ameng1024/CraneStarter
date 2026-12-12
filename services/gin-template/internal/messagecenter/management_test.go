package messagecenter

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
	"aurvis.cn/crane-starter/gin-template/internal/testhttp"
)

func TestTemplatesAndDeliveryHistory(t *testing.T) {
	db := testdb.Open(t, &model.MessageTemplate{}, &model.Message{}, &model.MessageDelivery{})
	svc := New(db, nil, nil)
	g := gin.New()
	svc.management(g.Group("/admin"))
	api := testhttp.API{T: t, Handler: g}
	req := gin.H{"name": "模板", "title": "示例", "content": "示例正文", "email": true}
	var saved model.MessageTemplate
	api.JSON("POST", "/admin/templates", req, &saved)
	api.Reject("POST", "/admin/templates", req, 400)
	req["email"] = false
	api.JSON("PUT", "/admin/templates/"+saved.ID, req, nil)
	var templates []model.MessageTemplate
	api.JSON("GET", "/admin/templates", nil, &templates)
	require.Len(t, templates, 1)
	require.False(t, templates[0].Email)
	api.JSON("DELETE", "/admin/templates/"+saved.ID, nil, nil)
	api.JSON("GET", "/admin/templates", nil, &templates)
	require.Empty(t, templates)
	require.NoError(t, db.Create(&model.Message{ID: "m", Title: "通知"}).Error)
	for _, channel := range []string{"email", "sms"} {
		require.NoError(t, db.Create(&model.MessageDelivery{MessageID: "m", UserID: "u", Channel: channel, Status: "submitted", ProviderID: "private"}).Error)
	}
	var log struct {
		Total  int
		Items  []map[string]any
		Counts []deliveryCount
	}
	api.JSON("GET", "/admin/deliveries?channel=email", nil, &log)
	require.Equal(t, 1, log.Total)
	require.Len(t, log.Counts, 2)
	require.Len(t, log.Items, 1)
	require.NotContains(t, log.Items[0], "provider_id")
	require.Equal(t, "通知", log.Items[0]["title"])
}
