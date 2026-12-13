// Package cache 提供 Redis 客户端。
//
// 当前只服务于在线状态（internal/presence）：Redis 只存「谁在线」这类
// 可以随时丢掉的短期数据，不做业务数据的持久化，因此不需要备份策略。
package cache

import (
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

// NewRedis 创建 Redis 客户端。
//
// 连接是惰性的：Redis 没启动也不会阻塞服务启动，只有真正用到在线状态的
// 接口会在 800ms 超时后返回 503，其余业务接口不受影响。
func NewRedis(cfg *config.Config) *redis.Client {
	host := cfg.Redis.Host
	if host == "" {
		host = "127.0.0.1"
	}
	port := cfg.Redis.Port
	if port == 0 {
		port = 6379
	}

	return redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", host, port),
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		DialTimeout:  800 * time.Millisecond,
		ReadTimeout:  800 * time.Millisecond,
		WriteTimeout: 800 * time.Millisecond,
		PoolSize:     10,
		// go-redis 新版本每次拨号各算一次 DialTimeout，默认拨 5 次；
		// 只拨一次才能保住上面说的 800ms。
		DialerRetries: 1,
	})
}
