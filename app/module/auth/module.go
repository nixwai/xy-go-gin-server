package auth

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/transport"
)

// Dependencies 保存组装认证模块所需的输入。
type Dependencies struct {
	Options          Options
	CleanupRetention time.Duration
	CleanupBatchSize int
	CleanupInterval  time.Duration
}

// Module 持有认证服务、清理任务生命周期和 HTTP 处理器。
type Module struct {
	Service *Service
	Cleanup *CleanupService
	Handler *transport.Handler
}

// NewModule 组装认证模块，但不启动后台任务。
func NewModule(deps Dependencies) (*Module, error) {
	service, err := NewService(deps.Options)
	if err != nil {
		return nil, err
	}
	return &Module{
		Service: service,
		Cleanup: NewCleanupService(service, deps.CleanupRetention, deps.CleanupBatchSize, deps.CleanupInterval),
		Handler: transport.NewHandler(service),
	}, nil
}

// RegisterRoutes 注册认证模块路由。
func (m *Module) RegisterRoutes(router gin.IRouter) {
	if m == nil || m.Handler == nil {
		return
	}
	m.Handler.Register(router)
}

// Start 在配置了清理任务时启动会话清理任务。
func (m *Module) Start(ctx context.Context) {
	if m != nil && m.Cleanup != nil {
		m.Cleanup.Start(ctx)
	}
}

// Stop 停止会话清理任务并等待其退出。
func (m *Module) Stop() {
	if m != nil && m.Cleanup != nil {
		m.Cleanup.Stop()
	}
}
