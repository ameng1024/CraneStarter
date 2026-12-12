package database

import (
	"fmt"
	"net/url"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

	if err := migrate(db, cfg); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return db, nil
}

func migrate(db *gorm.DB, cfg *config.Config) error {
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
		&model.ScheduledJob{},
		&model.JobRun{},
		&model.AlertPolicy{},
		&model.AlertEvent{},
		&model.MessageTemplate{},
		&model.TicketReply{},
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
		return err
	}
	// Keep pre-upgrade conversations in the correct queue, including after an interrupted migration.
	if err := db.Exec(`UPDATE feedbacks SET waiting_user = recent.staff
 FROM (SELECT DISTINCT ON (feedback_id) feedback_id, staff FROM ticket_replies ORDER BY feedback_id, id DESC) AS recent
 WHERE feedbacks.id = recent.feedback_id AND feedbacks.status = 'pending'
 AND feedbacks.waiting_user <> recent.staff`).Error; err != nil {
		return err
	}

	notice := []model.MessageTemplate{model.DefaultTicketTemplate(), model.ClosedTicketTemplate()}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&notice).Error; err != nil {
		return err
	}

	// 建好仅覆盖有效分类的唯一索引后再移除旧的全表索引。
	if !db.Migrator().HasIndex(&model.ArticleCategory{}, "idx_active_article_category") {
		return fmt.Errorf("active article category index missing")
	}
	if err := db.Exec("DROP INDEX IF EXISTS idx_article_categories_name").Error; err != nil {
		return err
	}

	// 保留历史账单版本，只允许同一天同一渠道有一个生效版本。
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`UPDATE reconcile_batches b SET archived_at = NOW()
			WHERE b.archived_at IS NULL AND EXISTS (
				SELECT 1 FROM reconcile_batches newer
				WHERE newer.channel = b.channel AND newer.bill_date = b.bill_date
				  AND newer.archived_at IS NULL AND newer.id > b.id
			)`).Error; err != nil {
			return err
		}
		return tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_current_bill ON reconcile_batches (channel, bill_date) WHERE archived_at IS NULL").Error
	}); err != nil {
		return err
	}

	// 手机号注册的用户没有邮箱：邮箱唯一约束改成「非空才唯一」的部分索引，
	// 否则第二个手机号用户的空邮箱会撞唯一键。
	// 旧版本 users.email 上有全量唯一索引，先拆掉再建部分索引（幂等）。
	if err := db.Exec(`DROP INDEX IF EXISTS idx_users_email`).Error; err != nil {
		return err
	}
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_unique
		ON users (email) WHERE email <> ''`).Error; err != nil {
		return err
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
		return err
	}
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone_unique
		ON users (phone) WHERE phone <> ''`).Error; err != nil {
		return err
	}

	// 第三方登录靠 (渠道, openid) 反查账号，同一个第三方身份只能绑到一个用户。
	// 手机号绑定和联调时模拟出来的绑定也在这张表里，所以只约束微信 / QQ 两种渠道的行。
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_user_bindings_provider_openid
		ON user_bindings (provider, open_id)
		WHERE open_id <> '' AND provider IN ('wechat', 'qq')`).Error; err != nil {
		return err
	}
	// 老库已有微信和 QQ 的部分索引，新增独立索引使升级也能生效。
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_user_bindings_huawei_openid
 ON user_bindings (open_id) WHERE open_id <> '' AND provider = 'huawei'`).Error; err != nil {
		return err
	}
	// 微信开放平台同一主体下 Android、iOS 的 openid 不同、unionid 相同，按 unionid 也要能找到同一个账号。
	if err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_user_bindings_unionid
		ON user_bindings (provider, union_id)
		WHERE union_id <> ''`).Error; err != nil {
		return err
	}

	// 渠道交易号唯一：同一笔微信 / 支付宝 / 苹果交易只能对应一条订单，防止重复发放权益。
	// 空交易号（未支付订单）不参与唯一约束，用部分索引。
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_membership_orders_channel_trade
		ON membership_orders (channel, channel_trade_no)
		WHERE channel_trade_no <> ''`).Error; err != nil {
		return err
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
		{"rbac-roles", SeedRBACRoles},
		{"dictionaries", SeedDictionaries},
	}
	if cfg.SeedDemo {
		if err := SeedFeedbacks(db); err != nil {
			applogger.Warn("Demo feedback seed failed", zap.Error(err))
		}
	}
	for _, seed := range seeds {
		if err := seed.run(db); err != nil {
			applogger.Warn("Seed data failed, continue startup",
				zap.String("seed", seed.name), zap.Error(err))
		}
	}

	return nil
}
