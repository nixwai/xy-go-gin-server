package health

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Dependencies 保存健康探针使用的基础设施输入。
type Dependencies struct {
	Environment     string
	DB              *gorm.DB
	DatabaseEnabled bool
}

// Module 持有单个应用实例的健康服务。
type Module struct {
	Service *Service
}

// NewModule 使用进程依赖组装健康模块。
func NewModule(deps Dependencies) *Module {
	return &Module{Service: &Service{
		Environment:     deps.Environment,
		DB:              deps.DB,
		DatabaseEnabled: deps.DatabaseEnabled,
	}}
}

// RegisterRoutes 注册健康模块路由。
func (m *Module) RegisterRoutes(router gin.IRouter) {
	if m == nil || m.Service == nil {
		return
	}
	m.Service.Register(router)
}
