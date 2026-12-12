package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/api/router"
	"aurvis.cn/crane-starter/gin-template/internal/hostmonitor"
	"aurvis.cn/crane-starter/gin-template/internal/presence"
	"aurvis.cn/crane-starter/gin-template/internal/wire"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/logger"
	"aurvis.cn/crane-starter/gin-template/pkg/validator"
)

// @title Gin Template API
// @version 1.0
// @description 基于 Gin 框架的项目模板 API
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	// 初始化日志
	if err := logger.Init(cfg.Server.Mode); err != nil {
		panic(fmt.Sprintf("Failed to init logger: %v", err))
	}
	defer logger.Sync()

	logger.Info("Starting application...",
		zap.String("mode", cfg.Server.Mode),
		zap.Int("port", cfg.Server.Port),
	)

	// 初始化 Sentry（如果启用）
	if cfg.Sentry.Enabled {
		err := middleware.InitSentry(middleware.SentryConfig{
			DSN:              cfg.Sentry.DSN,
			Environment:      cfg.Sentry.Environment,
			TracesSampleRate: cfg.Sentry.TracesSampleRate,
			Debug:            cfg.Sentry.Debug,
		})
		if err != nil {
			logger.Error("Failed to init Sentry", zap.Error(err))
		} else {
			logger.Info("Sentry initialized")
			defer sentry.Flush(2 * time.Second)
		}
	}

	// 初始化 OpenTelemetry（如果启用）
	if cfg.Tracing.Enabled {
		tp, err := middleware.InitTracing(middleware.TracingConfig{
			ServiceName:    cfg.Tracing.ServiceName,
			JaegerEndpoint: cfg.Tracing.JaegerEndpoint,
			Enabled:        cfg.Tracing.Enabled,
		})
		if err != nil {
			logger.Error("Failed to init tracing", zap.Error(err))
		} else if tp != nil {
			logger.Info("OpenTelemetry initialized")
			defer func() {
				if err := tp.Shutdown(context.Background()); err != nil {
					logger.Error("Error shutting down tracer provider", zap.Error(err))
				}
			}()
		}
	}

	// 初始化自定义验证器
	validator.Init()

	// 使用 Wire 初始化应用（自动注入所有依赖）
	app, err := wire.InitializeApp()
	if err != nil {
		logger.Fatal("Failed to initialize app", zap.Error(err))
	}
	appCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	monitor := hostmonitor.Start(appCtx)
	deliveryDone := make(chan struct{})
	go func() {
		defer close(deliveryDone)
		app.MessageCenter.Run(appCtx)
	}()

	// 通知消费与每日对账
	if app.Membership != nil {
		app.Membership.Start(appCtx)
	}

	if err := app.Handler.StartOperations(appCtx, monitor, wire.ProvideMailer(cfg)); err != nil {
		logger.Fatal("启动定时任务失败", zap.Error(err))
	}
	// 在线人数历史：5 分钟一个采样点，24 小时 = 288 个点
	app.Handler.StartPresenceSampler(appCtx, presence.SampleInterval)

	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 创建路由
	r := gin.New()
	router.Setup(r, app.Handler, cfg, monitor, app.MessageCenter)

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// 在 goroutine 中启动服务
	go func() {
		logger.Info("Server is running",
			zap.String("addr", srv.Addr),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	<-appCtx.Done()
	stop()

	logger.Info("Shutting down server...")

	// HTTP 与在途投递共享退出时限，预留时间给进程管理器。
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	workersDone := make(chan struct{})
	go func() {
		defer close(workersDone)
		app.Handler.Operations.Wait()
		if app.Membership != nil {
			app.Membership.Stop()
		}
		<-deliveryDone
	}()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("HTTP shutdown timed out", zap.Error(err))
		_ = srv.Close()
	}
	select {
	case <-workersDone:
	case <-ctx.Done():
		logger.Error("Background shutdown timed out", zap.Error(ctx.Err()))
	}

	logger.Info("Server exited")
}
