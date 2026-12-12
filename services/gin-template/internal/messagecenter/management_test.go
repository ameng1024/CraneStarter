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

func TestReviewDeliveryExactlyOnce(t *testing.T) {
	db := testdb.Open(t, &model.Message{}, &model.MessageDelivery{})
	s := New(db, nil, nil)
	g := gin.New()
	s.management(g.Group("/admin"))
	api := testhttp.API{T: t, Handler: g}
	require.NoError(t, db.Create(&model.Message{ID: "m", Title: "测试"}).Error)
	for _, ch := range []string{"email", "sms"} {
		status := "unknown"
		if ch == "sms" {
			status = "submitted"
		}
		require.NoError(t, db.Create(&model.MessageDelivery{MessageID: "m", UserID: "u", Channel: ch, Status: status, Reason: "渠道待确认"}).Error)
	}
	var res struct {
		Total int
		Items []map[string]any
	}
	api.JSON("GET", "/admin/deliveries?review=true", nil, &res)
	require.Equal(t, 1, res.Total)
	require.Equal(t, "渠道待确认", res.Items[0]["reason"])
	var counts map[string]int
	api.JSON("GET", "/admin/deliveries/summary", nil, &counts)
	require.Equal(t, 1, counts["unverified"])
	req := gin.H{"message_id": "m", "user_id": "u", "channel": "sms", "result": "received"}
	api.Reject("POST", "/admin/deliveries/verify", req, 400)
	req["channel"] = "email"
	api.JSON("POST", "/admin/deliveries/verify", req, nil)
	api.Reject("POST", "/admin/deliveries/verify", req, 400)
	api.JSON("GET", "/admin/deliveries/summary", nil, &counts)
	require.Zero(t, counts["unverified"])
	var row model.MessageDelivery
	require.NoError(t, db.Where("channel=?", "email").First(&row).Error)
	require.Equal(t, "unknown", row.Status)
	require.Equal(t, "received", row.Verification)
	require.NotNil(t, row.VerifiedAt)
}

func TestAutomaticCloseMessage(t *testing.T) {
	db := testdb.Open(t, &model.MessageTemplate{}, &model.Message{}, &model.MessageReceipt{}, &model.MessageDelivery{})
	owner := "u"
	feedback := model.Feedback{ID: "f", HandledBy: "staff", AdminNote: "仅供内部"}
	require.NoError(t, NotifyTicketClosed(db, &feedback))
	feedback.UserID = &owner
	require.NoError(t, NotifyTicketClosed(db, &feedback))
	s := New(db, nil, nil)
	var msg model.Message
	require.NoError(t, db.First(&msg).Error)
	detail, err := s.inboxDetail(t.Context(), owner, msg.ID)
	require.NoError(t, err)
	require.Equal(t, "f", detail.TicketID)
	require.NotContains(t, detail.Content, feedback.AdminNote)
	var n int64
	require.NoError(t, db.Model(&model.Message{}).Count(&n).Error)
	require.EqualValues(t, 1, n)
	require.NoError(t, db.Model(&model.MessageDelivery{}).Count(&n).Error)
	require.Zero(t, n)
}
