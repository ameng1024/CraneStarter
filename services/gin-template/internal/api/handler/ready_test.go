package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/testdb"
)

func TestReadySeparatesDatabaseFailureFromLiveness(t *testing.T) {
	db := testdb.Open(t)
	h := &Handler{sessionDB: db}
	r := gin.New()
	r.GET("/ready", h.Ready)
	r.GET("/health", h.HealthCheck)
	check := func(code int) {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
		require.Equal(t, code, rec.Code)
	}
	check(http.StatusOK)
	if db.Dialector.Name() == "sqlite" {
		pool, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, pool.Close())
	} else {
		h.sessionDB = nil
	}
	check(http.StatusServiceUnavailable)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	require.Equal(t, http.StatusOK, rec.Code)
}
