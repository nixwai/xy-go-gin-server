package admin

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Module contains the administrator service and HTTP routes for one application instance.
type Module struct {
	Service *Service
}

// NewModule assembles the administrator module from explicit dependencies.
func NewModule(db *gorm.DB, deps Dependencies) *Module {
	return &Module{Service: NewService(db, deps)}
}

// RegisterRoutes registers the administrator module routes.
func (m *Module) RegisterRoutes(router gin.IRouter, authorization AuthorizationReader, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, authorization, guard)
}
