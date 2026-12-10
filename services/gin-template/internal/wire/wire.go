//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/google/wire"

	"aurvis.cn/crane-starter/gin-template/internal/api/handler"
	"aurvis.cn/crane-starter/gin-template/internal/membership"
	"aurvis.cn/crane-starter/gin-template/internal/messagecenter"
)

// InitializeApp 初始化整个应用
func InitializeApp() (*App, error) {
	wire.Build(
		// 基础设施层
		InfraSet,

		// 仓储层
		RepositorySet,

		// 服务层
		ServiceSet,

		// Handler 层
		HandlerSet,

		// App 结构
		NewApp,
	)
	return nil, nil
}

// App 应用容器
type App struct {
	Handler       *handler.Handler
	MessageCenter *messagecenter.Service
	Membership    *membership.Service
}

// NewApp 创建 App 实例
func NewApp(h *handler.Handler, messages *messagecenter.Service, membershipService *membership.Service) *App {
	return &App{Handler: h, MessageCenter: messages, Membership: membershipService}
}
