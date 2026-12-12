package wire

import (
	"log/slog"
	"time"

	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/presence"
	"aurvis.cn/crane-starter/gin-template/pkg/cache"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/database"
	"aurvis.cn/crane-starter/gin-template/pkg/mail"
	"aurvis.cn/crane-starter/gin-template/pkg/sms"
	"aurvis.cn/crane-starter/gin-template/pkg/storage"
)

// 在线状态参数：客户端 30s 一次心跳，TTL 90s（3 倍）容忍两次丢包。
const (
	presenceTTL          = 90 * time.Second
	presenceMinHeartbeat = 10 * time.Second
	presenceMaxScan      = 5000
)

// InfraSet 基础设施 Provider 集合
var InfraSet = wire.NewSet(
	ProvideConfig,
	ProvideDatabase,
	ProvideRedis,
	ProvidePresenceService,
	ProvideStorage,
	ProvideMailer,
	ProvideCodeSender,
)

// ProvideConfig 提供配置
func ProvideConfig() (*config.Config, error) {
	return config.Load()
}

// ProvideDatabase 提供数据库连接
func ProvideDatabase(cfg *config.Config) (*gorm.DB, error) {
	return database.InitDB(cfg)
}

// ProvideRedis 提供 Redis 客户端（只有在线状态在用）
func ProvideRedis(cfg *config.Config) *redis.Client {
	return cache.NewRedis(cfg)
}

// ProvidePresenceService 提供在线状态服务
func ProvidePresenceService(rdb *redis.Client) *presence.Service {
	store := presence.NewRedisStore(rdb, presenceTTL, presenceMaxScan)
	return presence.NewService(store, presence.Config{
		TTL:          presenceTTL,
		MinHeartbeat: presenceMinHeartbeat,
		MaxScan:      presenceMaxScan,
		Logger:       slog.Default(),
	}, nil)
}

// ProvideMailer 提供对外发信通道（SMTP）
func ProvideMailer(cfg *config.Config) mail.Sender {
	return mail.New(cfg.Mail)
}

// ProvideStorage 提供静态文件存储（腾讯云 COS）
func ProvideStorage(cfg *config.Config) storage.Uploader {
	return storage.NewCOS(cfg.COS)
}

// ProvideCodeSender 提供腾讯云短信验证码通道（登录 / 注册 / 重置密码共用）
func ProvideCodeSender(cfg *config.Config) sms.CodeSender {
	return sms.NewCodeSender(cfg.SMS.Tencent)
}
