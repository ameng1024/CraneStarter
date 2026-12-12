package messagecenter

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testhttp"
)

func TestPublicationReadCountsTrackIndividualAndBulkReads(t *testing.T) {
	s, _, _ := fixture(t)
	author := fixtureUser(t, s, "editor")
	reader := fixtureUser(t, s, "reader")
	r := gin.New()
	s.Register(r.Group("/messages", func(c *gin.Context) { c.Set("userID", reader.ID) }), r.Group("/publications", func(c *gin.Context) { c.Set("userID", author.ID) }))
	api := testhttp.API{T: t, Handler: r}
	var available channels
	api.JSON("GET", "/publications/channels", nil, &available)
	require.True(t, available.Email)
	require.True(t, available.SMS)
	publish := func(title string) string {
		t.Helper()
		req := publishRequest{ID: uuid.NewString(), Kind: kindMessage, Audience: audienceSelected, Title: title, Content: " 正文 ", UserIDs: []string{reader.ID}}
		var result publishResult
		api.JSON("POST", "/publications", req, &result)
		require.Equal(t, req.ID, result.ID)
		require.EqualValues(t, 1, result.RecipientCount)
		api.Reject("POST", "/publications", req, 409)
		return result.ID
	}
	first := publish("第一条")
	publish("第二条")
	var summary inboxResult
	api.JSON("GET", "/messages?summary=true&page_size=1", nil, &summary)
	require.EqualValues(t, 2, summary.Total)
	require.EqualValues(t, 2, summary.Unread)
	require.Len(t, summary.Items, 1)
	require.Empty(t, summary.Items[0].Content)
	var detail inboxMessage
	api.JSON("GET", "/messages/"+first, nil, &detail)
	require.Equal(t, "正文", detail.Content)
	require.Nil(t, detail.ReadAt)
	api.JSON("PATCH", "/messages/"+first+"/read", nil, nil)
	api.JSON("PATCH", "/messages/"+first+"/read", nil, nil)
	var unread inboxResult
	api.JSON("GET", "/messages?status=unread", nil, &unread)
	require.EqualValues(t, 1, unread.Unread)
	require.Len(t, unread.Items, 1)
	require.Equal(t, "第二条", unread.Items[0].Title)
	api.JSON("PATCH", "/messages/read-all", nil, nil)
	var read inboxResult
	api.JSON("GET", "/messages?status=read", nil, &read)
	require.Zero(t, read.Unread)
	require.Len(t, read.Items, 2)
	for _, item := range read.Items {
		require.NotNil(t, item.ReadAt)
	}
	var sent publishedResult
	api.JSON("GET", "/publications", nil, &sent)
	require.EqualValues(t, 2, sent.Total)
	require.Len(t, sent.Items, 2)
	for _, item := range sent.Items {
		require.EqualValues(t, 1, item.ReadCount)
		require.EqualValues(t, 1, item.RecipientCount)
	}
	api.Reject("GET", "/messages?status=unexpected", nil, 400)
	api.Reject("GET", "/messages/bad-id", nil, 400)
	api.Reject("GET", "/messages/"+uuid.NewString(), nil, 404)
	api.Reject("PATCH", "/messages/bad-id/read", nil, 400)
	api.Reject("PATCH", "/messages/"+uuid.NewString()+"/read", nil, 404)
	api.Reject("GET", "/publications?page_size=51", nil, 400)
	api.Reject("POST", "/publications", gin.H{}, 400)
}

func TestInvalidPublicationDoesNotEnqueueDeliveries(t *testing.T) {
	s, _, _ := fixture(t)
	u := fixtureUser(t, s, "author")
	for _, tc := range []struct {
		name                  string
		audience, kind, title string
		ids                   []string
	}{
		{"empty selected", audienceSelected, kindMessage, "欢迎", nil},
		{"all requires announcement", audienceAll, kindMessage, "欢迎", nil},
		{"mixed recipients", audienceAll, kindAnnouncement, "欢迎", []string{u.ID}},
		{"blank title", audienceAll, kindAnnouncement, "  ", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.publish(t.Context(), u.ID, publishRequest{ID: uuid.NewString(), Kind: tc.kind, Audience: tc.audience, UserIDs: tc.ids, Title: tc.title, Content: "正文", Channels: channels{Email: true}})
			require.Error(t, err)
		})
	}
	sent, err := s.published(t.Context(), pagination{})
	require.NoError(t, err)
	require.Zero(t, sent.Total)
	var count int64
	require.NoError(t, s.db.Model(&model.MessageDelivery{}).Count(&count).Error)
	require.Zero(t, count)
}
