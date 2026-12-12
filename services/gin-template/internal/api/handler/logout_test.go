package handler

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/jwt"
)

func TestLogoutOnlyRevokesCurrentSession(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.RevokedSession{}))
	users := new(MockUserService)
	users.On("ValidateSession", mock.Anything, "one", 1).Return(nil)
	h := &Handler{userService: users, sessionDB: db}
	cfg := new(config.Config)
	cfg.JWT.Secret = "session-test"
	a, err := jwt.GenerateToken("one", "user", "user", 1, cfg.JWT.Secret, 600)
	require.NoError(t, err)
	b, err := jwt.GenerateToken("one", "user", "user", 1, cfg.JWT.Secret, 600)
	require.NoError(t, err)
	require.NotEqual(t, a, b)
	r := gin.New()
	r.POST("/logout", middleware.Auth(cfg, nil), h.Logout)
	ok := func(c *gin.Context) { c.Status(204) }
	r.POST("/profile", middleware.Auth(cfg, h.CheckSession), ok)
	r.POST("/feedback", middleware.OptionalAuth(cfg, h.CheckSession), ok)
	check := func(path, token string, want int) {
		t.Helper()
		req := httptest.NewRequest("POST", path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if want == 204 {
			require.Equal(t, want, w.Code)
			return
		}
		require.Equal(t, 200, w.Code)
		var body struct {
			Code int `json:"code"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		require.Equal(t, want, body.Code)
	}
	check("/profile", a, 204)
	check("/logout", a, 0)
	check("/logout", a, 0)
	check("/profile", a, 401)
	check("/feedback", a, 401)
	check("/profile", b, 204)
}
