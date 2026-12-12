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
		&model.RevokedSession{},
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

	// 手机号注册的用户没有邮箱：邮箱唯一约束改成「非空才唯一」的部分索引，
	// 否则第二个手机号用户的空邮箱会撞唯一键。
	// 旧版本 users.email 上有全量唯一索引，先拆掉再建部分索引（幂等）。
	if err := db.Exec(`DROP INDEX IF EXISTS idx_users_email`).Error; err != nil {
		return nil, err
	}
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_unique
		ON users (email) WHERE email <> ''`).Error; err != nil {
		return nil, err
	}
	// 历史库的手机号只存在 user_bindings 里，先回填到 users.phone，手机号登录才能命中。
	if err := db.Exec(`UPDATE users u SET phone = b.account
		FROM (
			SELECT DISTINCT ON (account) user_id, account
			FROM user_bindings
			WHERE provider = 'phone' AND account <> ''
			ORDER BY account, bound_at
		) b
		WHERE b.user_id = u.id AND u.phone = ''`).Error; err != nil {
		return nil, err
	}
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone_unique
		ON users (phone) WHERE phone <> ''`).Error; err != nil {
		return nil, err
	}

	// 第三方登录靠 (渠道, openid) 反查账号，同一个第三方身份只能绑到一个用户。
	// 手机号绑定和联调时模拟出来的绑定也在这张表里，所以只约束微信 / QQ 两种渠道的行。
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_user_bindings_provider_openid
		ON user_bindings (provider, open_id)
		WHERE open_id <> '' AND provider IN ('wechat', 'qq')`).Error; err != nil {
		return nil, err
	}
	// 微信开放平台同一主体下 Android、iOS 的 openid 不同、unionid 相同，按 unionid 也要能找到同一个账号。
	if err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_user_bindings_unionid
		ON user_bindings (provider, union_id)
		WHERE union_id <> ''`).Error; err != nil {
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
