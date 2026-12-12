package database

import (
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

func TestProductionSchemaRestart(t *testing.T) {
	if os.Getenv("CRANE_TEST_POSTGRES_DSN") == "" {
		t.Skip("requires PostgreSQL partial indexes")
	}
	t.Setenv("SEED_ADMIN_PASSWORD", uuid.NewString())
	db := testdb.Open(t)
	pool, err := db.DB()
	require.NoError(t, err)
	pool.SetMaxOpenConns(5)
	cfg := &config.Config{}
	require.NoError(t, migrate(db, cfg))
	count := func(m any) int64 {
		var n int64
		require.NoError(t, db.Model(m).Count(&n).Error)
		return n
	}
	require.Zero(t, count(&model.Feedback{}))
	require.Positive(t, count(&model.AppVersionPolicy{}))
	require.NoError(t, db.Exec("CREATE UNIQUE INDEX idx_article_categories_name ON article_categories (name)").Error)
	require.NoError(t, db.Where("name = ?", "产品动态").Delete(&model.ArticleCategory{}).Error)
	for i := 0; i < 2; i++ {
		require.NoError(t, migrate(db, cfg))
		require.EqualValues(t, 2, count(&model.ArticleCategory{}))
		require.Zero(t, count(&model.Feedback{}))
	}
	require.NoError(t, db.Create(&model.ArticleCategory{ID: uuid.NewString(), Name: "产品动态"}).Error)
	require.Error(t, db.Create(&model.ArticleCategory{ID: uuid.NewString(), Name: "产品动态"}).Error)
	cfg.SeedDemo = true
	require.NoError(t, migrate(db, cfg))
	require.Positive(t, count(&model.Feedback{}))
}
