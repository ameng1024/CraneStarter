package database

import (
	"fmt"
	"net/url"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	applogger "aurvis.cn/crane-starter/gin-template/pkg/logger"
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

	var logLevel gormlogger.LogLevel
	if cfg.Server.Mode == "release" {
		logLevel = gormlogger.Error
	} else {
		logLevel = gormlogger.Info
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(logLevel),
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
		&model.Message{},
		&model.MessageReceipt{},
		&model.MessageDelivery{},
		&model.Entitlement{},
		&model.Plan{},
		&model.UserEntitlement{},
		&model.MembershipOrder{},
		&model.EntitlementLog{},
		&model.VoucherCard{},
		&model.AppleNotification{},
		&model.Role{},
		&model.RolePermission{},
		&model.AuditLog{},
		&model.DictType{},
		&model.DictItem{},
		&model.MediaAsset{},
		&model.PointsRule{},
		&model.PointsAccount{},
		&model.PointsTransaction{},
		&model.RefundRecord{},
		&model.ReconcileBatch{},
		&model.ReconcileItem{},
	); err != nil {
		return nil, err
	}

	// 渠道交易号唯一：同一笔微信 / 支付宝 / 苹果交易只能对应一条订单，防止重复发放权益。
	// 空交易号（未支付订单）不参与唯一约束，用部分索引。
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_membership_orders_channel_trade
		ON membership_orders (channel, channel_trade_no)
		WHERE channel_trade_no <> ''`).Error; err != nil {
		return nil, err
	}

	// 种子数据只影响「首次部署的初始内容」，失败不应把整个服务启崩：
	// 账号密码登录不依赖它们，线上更不能因为一条 seed 报错就全站 502。
	seeds := []struct {
		name string
		run  func(*gorm.DB) error
	}{
		{"default-account", SeedDefaultAccount},
		{"system-accounts", EnsureSystemAccounts},
		{"article-categories", SeedArticleCategories},
		{"app-version-policies", SeedAppVersionPolicies},
		{"feedbacks", SeedFeedbacks},
		{"rbac-roles", SeedRBACRoles},
		{"dictionaries", SeedDictionaries},
	}
	for _, seed := range seeds {
		if err := seed.run(db); err != nil {
			applogger.Warn("Seed data failed, continue startup",
				zap.String("seed", seed.name), zap.Error(err))
		}
	}

	return db, nil
}
