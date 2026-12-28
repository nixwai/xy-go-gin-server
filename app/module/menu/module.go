package menu

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Module 持有单个应用实例的菜单服务。
type Module struct {
	Service *Service
}

// NewModule 组装菜单模块，但不执行数据同步。
func NewModule(db *gorm.DB, permissions PermissionLookup, auditRecorder AuditRecorder) *Module {
	return &Module{Service: NewService(db, permissions, auditRecorder)}
}

// RegisterRoutes 注册菜单模块路由。
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, guard)
}
