package audit

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Module 持有单个应用实例的审计服务。
type Module struct {
	Service *Service
}

// NewModule 组装审计模块，但不写入记录。
func NewModule(db *gorm.DB) *Module {
	return &Module{Service: NewService(db)}
}

// RegisterRoutes 注册审计模块路由。
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, guard)
}
