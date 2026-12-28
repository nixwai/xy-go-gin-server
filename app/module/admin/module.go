package admin

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Module 持有单个应用实例的管理员服务与 HTTP 路由。
type Module struct {
	Service *Service
}

// NewModule 使用显式依赖组装管理员模块。
func NewModule(db *gorm.DB, deps Dependencies) *Module {
	return &Module{Service: NewService(db, deps)}
}

// RegisterRoutes 注册管理员模块路由。
func (m *Module) RegisterRoutes(router gin.IRouter, authorization AuthorizationReader, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, authorization, guard)
}
