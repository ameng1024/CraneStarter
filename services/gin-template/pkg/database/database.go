package database

import (
	"fmt"
	"net/url"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/d60-Lab/gin-template/internal/model"
	"github.com/d60-Lab/gin-template/pkg/config"
)

// InitDB 初始化数据库连接
func InitDB(cfg *config.Config) (*gorm.DB, error) {
	// 用 URL 形式拼 DSN：key/value 形式在密码为空时会被 pgx 误解析
	dsn := (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.Database.Username, cfg.Database.Password),
		Host:     fmt.Sprintf("%s:%d", cfg.Database.Host, cfg.Database.Port),
		Path:     "/" + cfg.Database.Database,
		RawQuery: "sslmode=disable",
	}).String()

	var logLevel logger.LogLevel
	if cfg.Server.Mode == "release" {
		logLevel = logger.Error
	} else {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// 设置连接池
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.Database.ConnMaxLifetime) * time.Second)

	// 自动迁移
	if err := db.AutoMigrate(
		&model.User{},
		&model.UserBinding{},
		&model.UserNotificationSetting{},
		&model.VerifyCode{},
		&model.EmailVerifyCode{},
		&model.ArticleCategory{},
		&model.Article{},
		&model.SiteAsset{},
		&model.AppVersionPolicy{},
		&model.Feedback{},
	); err != nil {
		return nil, err
	}

	if err := SeedDefaultAccount(db); err != nil {
		return nil, err
	}

	if err := EnsureSystemAccounts(db); err != nil {
		return nil, err
	}

	if err := SeedArticleCategories(db); err != nil {
		return nil, err
	}

	if err := SeedAppVersionPolicies(db); err != nil {
		return nil, err
	}

	if err := SeedFeedbacks(db); err != nil {
		return nil, err
	}

	return db, nil
}
