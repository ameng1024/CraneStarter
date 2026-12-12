package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testhttp"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

type recordedOperations chan *model.AuditLog

func (ch recordedOperations) Record(ctx context.Context, entry *model.AuditLog) error {
	select {
	case ch <- entry:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestAuditPreservesSubmittedDataAndBusinessStatus(t *testing.T) {
	events := make(recordedOperations, 1)
	engine := gin.New()
	engine.Use(Audit(events), func(c *gin.Context) {
		c.Set("userID", "staff")
		c.Set("username", "editor")
		c.Set("userRole", model.RoleSystem)
	})
	engine.POST("/api/v1/content/articles", func(c *gin.Context) {
		var request struct {
			Title string `json:"title"`
		}
		if err := c.ShouldBindJSON(&request); err != nil {
			response.BadRequest(c, err.Error())
			return
		}
		response.Success(c, request)
	})
	engine.PATCH("/api/v1/system/dicts/status", func(c *gin.Context) { response.BadRequest(c, "状态无效") })
	engine.DELETE("/api/v1/system/media/item", func(c *gin.Context) { c.Status(http.StatusNotFound) })
	next := func() *model.AuditLog {
		t.Helper()
		select {
		case event := <-events:
			return event
		case <-time.After(4 * time.Second):
			t.Fatal("missing operation log")
			return nil
		}
	}
	api := testhttp.API{T: t, Handler: engine}
	var saved struct{ Title string }
	api.JSON("POST", "/api/v1/content/articles", gin.H{"title": "稿件", "tags": []string{"新闻", "产品"}}, &saved)
	require.Equal(t, "稿件", saved.Title)
	created := next()
	require.Equal(t, "editor", created.ActorName)
	require.Equal(t, "content", created.Module)
	require.Equal(t, model.AuditActionCreate, created.Action)
	require.Equal(t, 200, created.StatusCode)
	require.JSONEq(t, `{"title":"稿件","tags":["新闻","产品"]}`, created.Body)
	api.Reject("PATCH", "/api/v1/system/dicts/status", gin.H{"status": "unknown"}, 400)
	invalid := next()
	require.Equal(t, 400, invalid.StatusCode)
	require.Equal(t, model.AuditActionUpdate, invalid.Action)
	require.Equal(t, "system.dict", invalid.Module)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest("DELETE", "/api/v1/system/media/item", nil))
	removed := next()
	require.Equal(t, http.StatusNotFound, removed.StatusCode)
	require.Equal(t, model.AuditActionDelete, removed.Action)
	require.Equal(t, "system.media", removed.Module)
	require.Empty(t, removed.Body)
}

func TestValidationBindsPathQueryAndJSON(t *testing.T) {
	type edit struct {
		ID    string `uri:"id" validate:"required"`
		Page  int    `form:"page" validate:"min=1"`
		Email string `json:"email" binding:"omitempty,email"`
		Age   int    `json:"age"`
	}
	r := gin.New()
	r.PATCH("/edit/:id", Validation(&edit{}), func(c *gin.Context) {
		response.Success(c, MustGetRequest[edit](c))
	})
	api := testhttp.API{T: t, Handler: r}
	var data edit
	api.JSON("PATCH", "/edit/entry?page=3", gin.H{"email": "test@example.test", "age": 30}, &data)
	require.Equal(t, edit{ID: "entry", Page: 3, Email: "test@example.test", Age: 30}, data)
	var next edit
	api.JSON("PATCH", "/edit/other?page=1", nil, &next)
	require.Equal(t, edit{ID: "other", Page: 1}, next)
	api.Reject("PATCH", "/edit/other?page=0", nil, 400)
	for _, tc := range []struct{ body, detail string }{
		{`{"email":"wrong"}`, "邮箱格式不正确"},
		{`{"age":"wrong"}`, "类型错误"},
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest("PATCH", "/edit/other?page=1", strings.NewReader(tc.body)))
		var envelope response.Response
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope))
		require.Equal(t, 400, envelope.Code)
		require.Contains(t, envelope.Message, tc.detail)
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	_, err := GetRequest[edit](c)
	require.Error(t, err)
	c.Set(ValidatedRequestKey, new(int))
	_, err = GetRequest[edit](c)
	require.Error(t, err)
}
