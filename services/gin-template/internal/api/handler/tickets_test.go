package handler

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
	"aurvis.cn/crane-starter/gin-template/internal/testhttp"
)

func TestTicketConversation(t *testing.T) {
	db := testdb.Open(t, &model.Feedback{}, &model.TicketReply{}, &model.Message{}, &model.MessageReceipt{}, &model.MessageDelivery{}, &model.MessageTemplate{})
	tpl := model.DefaultTicketTemplate()
	tpl.Email = true
	tpl.Title = "工单进展"
	require.NoError(t, db.Create(&tpl).Error)
	owner := "owner"
	for _, row := range []model.Feedback{
		{ID: "t", UserID: &owner, Status: "pending", Content: "意见反馈测试文本", AdminNote: "内部备注", Contact: "contact"},
		{ID: "guest", Status: "pending"},
	} {
		require.NoError(t, db.Create(&row).Error)
	}
	h := (&Handler{}).WithSessionDB(db)
	g := gin.New()
	as := func(user string) gin.HandlerFunc { return func(c *gin.Context) { c.Set("userID", user) } }
	h.RegisterTickets(g.Group("/tickets", as(owner)), g.Group("/staff", as("admin")))
	h.RegisterTickets(g.Group("/other", as("other")), g.Group("/alt", as("admin")))
	api := testhttp.API{T: t, Handler: g}
	var list struct{ Items []map[string]any }
	api.JSON("GET", "/tickets", nil, &list)
	require.Len(t, list.Items, 1)
	require.NotContains(t, list.Items[0], "admin_note")
	require.NotContains(t, list.Items[0], "contact")
	msg := gin.H{"content": "客服答复"}
	api.Reject("POST", "/staff/guest/replies", msg, 400)
	api.Reject("POST", "/other/t/replies", msg, 404)
	api.Reject("POST", "/staff/t/replies", gin.H{"content": " "}, 400)
	api.JSON("POST", "/staff/t/replies", msg, nil)
	api.JSON("POST", "/tickets/t/replies", gin.H{"content": "追加说明", "staff": true}, nil)
	var replies []model.TicketReply
	api.JSON("GET", "/tickets/t/replies", nil, &replies)
	require.Len(t, replies, 2)
	require.True(t, replies[0].Staff)
	require.False(t, replies[1].Staff)
	api.Reject("GET", "/other/t/replies", nil, 404)
	var receipts []model.MessageReceipt
	require.NoError(t, db.Find(&receipts).Error)
	require.Len(t, receipts, 1)
	require.Equal(t, owner, receipts[0].UserID)
	var delivery model.MessageDelivery
	require.NoError(t, db.First(&delivery).Error)
	require.Equal(t, "pending", delivery.Status)
	require.Equal(t, "email", delivery.Channel)
	require.Equal(t, owner, delivery.UserID)
	var published model.Message
	require.NoError(t, db.First(&published).Error)
	require.Equal(t, tpl.Title, published.Title)
	require.NotContains(t, published.Content, "客服答复")
	require.NoError(t, db.Model(&model.Feedback{}).Where("id = ?", "t").Update("status", "done").Error)
	api.Reject("POST", "/tickets/t/replies", msg, 400)
	api.Reject("POST", "/staff/t/replies", msg, 400)
	api.JSON("GET", "/staff/t/replies", nil, &replies)
	require.Len(t, replies, 2)
}
