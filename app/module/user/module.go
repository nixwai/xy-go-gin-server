package user

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Dependencies 保存组装用户模块所需的输入。
type Dependencies struct {
	DB         *gorm.DB
	Auditor    Auditor
	Repository Repository
}

// Module 持有单个应用实例的用户服务和 HTTP 处理器。
type Module struct {
	Service *Service
	Handler *Handler
}

// NewModule 使用显式依赖组装用户模块。
func NewModule(deps Dependencies) *Module {
	var service *Service
	if deps.Repository != nil {
		service = NewServiceWithRepository(deps.Repository, deps.Auditor)
	} else {
		service = NewService(deps.DB, deps.Auditor)
	}
	return &Module{Service: service, Handler: NewHandler(service)}
}

// RegisterRoutes 注册用户模块路由。
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	m.Handler.RegisterRoutes(router, guard)
}
