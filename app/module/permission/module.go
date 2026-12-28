package permission

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Module 持有单个应用实例的权限服务。
type Module struct {
	Service *Service
}

// NewModule 组装权限模块，但不执行数据同步。
func NewModule(db *gorm.DB, auditRecorder AuditRecorder) *Module {
	return &Module{Service: NewService(db, auditRecorder)}
}

// RegisterRoutes 注册权限模块路由。
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, guard)
}
