// Package testdb isolates each integration test in a private PostgreSQL schema.
// Without CRANE_TEST_POSTGRES_DSN, portable tests use an in-memory SQLite database.
package testdb

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(t *testing.T, models ...any) *gorm.DB {
	t.Helper()
	var driver gorm.Dialector = sqlite.Open(":memory:")
	schema := "qa_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	dsn := os.Getenv("CRANE_TEST_POSTGRES_DSN")
	if dsn != "" {
		driver = postgres.New(postgres.Config{Conn: openPostgres(t, dsn, schema)})
	}
	db, err := gorm.Open(driver, &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	// A single connection also catches code escaping an ongoing order transaction.
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	if dsn != "" {
		require.NoError(t, db.Exec("CREATE SCHEMA "+schema).Error)
		t.Cleanup(func() { require.NoError(t, db.Exec("DROP SCHEMA "+schema+" CASCADE").Error) })
	}
	require.NoError(t, db.AutoMigrate(models...))
	return db
}

// openPostgres 把 schema 作为连接参数交给每一条连接，不拼进连接串。
func openPostgres(t *testing.T, dsn, schema string) *sql.DB {
	t.Helper()
	cfg, err := pgx.ParseConfig(dsn)
	require.NoError(t, err)
	cfg.RuntimeParams["search_path"] = schema
	return stdlib.OpenDB(*cfg)
}
