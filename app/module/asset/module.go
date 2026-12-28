package asset

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
	"gorm.io/gorm"
)

// Module contains the asset service and HTTP handler for one application instance.
type Module struct {
	Service *Service
	Handler *Handler
}

// NewModule builds the asset vertical slice from explicit shared dependencies.
func NewModule(dependencies Dependencies) *Module {
	service := NewService(dependencies)
	return &Module{Service: service, Handler: NewHandler(service)}
}

// NewGormModule builds the asset vertical slice with GORM repositories.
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

// RegisterRoutes registers the asset module routes.
func (m *Module) RegisterRoutes(rg *gin.RouterGroup, guard middleware.Guard) {
	if m == nil || m.Handler == nil {
		return
	}
	RegisterRoutes(rg, m.Handler, guard)
}

// Register constructs the module and registers all asset routes.
func Register(rg *gin.RouterGroup, dependencies Dependencies, guard middleware.Guard) *Module {
	module := NewModule(dependencies)
	RegisterRoutesWithHandler(rg, module.Handler, guard)
	return module
}

// UploadServiceProvider supplies the upload service without exposing its construction details.
type UploadServiceProvider interface{ UploadService() *upload.Service }

// RegisterRoutesWithHandler registers routes for an existing asset handler.
func RegisterRoutesWithHandler(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	RegisterRoutes(rg, handler, guard)
}
