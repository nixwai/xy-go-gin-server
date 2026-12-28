package asset

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
	"gorm.io/gorm"
)

// Module 持有单个应用实例的资源库服务和 HTTP 处理器。
type Module struct {
	Service *Service
	Handler *Handler
}

// NewModule 使用显式共享依赖构造资源库模块。
func NewModule(dependencies Dependencies) *Module {
	service := NewService(dependencies)
	return &Module{Service: service, Handler: NewHandler(service)}
}

// NewGormModule 使用 GORM 仓储构造资源库模块。
func NewGormModule(db *gorm.DB, admins AdminConsumer, authorization Authorization, uploads *upload.Service) *Module {
	dependencies := Dependencies{
		Folders:       NewGormFolderStore(db),
		Images:        NewGormImageStore(db),
		Admins:        admins,
		Authorization: authorization,
	}
	if uploads != nil {
		dependencies.Uploads = uploads
	}
	return NewModule(dependencies)
}

// RegisterRoutes 注册资源库模块路由。
func (m *Module) RegisterRoutes(rg *gin.RouterGroup, guard middleware.Guard) {
	if m == nil || m.Handler == nil {
		return
	}
	RegisterRoutes(rg, m.Handler, guard)
}

// Register 构造资源库模块并注册全部路由。
func Register(rg *gin.RouterGroup, dependencies Dependencies, guard middleware.Guard) *Module {
	module := NewModule(dependencies)
	RegisterRoutesWithHandler(rg, module.Handler, guard)
	return module
}

// UploadServiceProvider 提供上传服务能力。
type UploadServiceProvider interface{ UploadService() *upload.Service }

// RegisterRoutesWithHandler 为已有资源库处理器注册路由。
func RegisterRoutesWithHandler(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	RegisterRoutes(rg, handler, guard)
}
