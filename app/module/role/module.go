package role

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Module 持有单个应用实例的角色服务。
type Module struct {
	Service *Service
}

// NewModule 组装角色模块，但不执行数据同步。
func NewModule(db *gorm.DB, permissions PermissionLookup, auditRecorder AuditRecorder) *Module {
	return &Module{Service: NewService(db, permissions, auditRecorder)}
}

// RegisterRoutes 注册角色模块路由。
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, guard)
}
