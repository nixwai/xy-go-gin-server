package audit

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Module contains the audit service for one application instance.
type Module struct {
	Service *Service
}

// NewModule assembles the audit module without writing records.
func NewModule(db *gorm.DB) *Module {
	return &Module{Service: NewService(db)}
}

// RegisterRoutes registers the audit module routes.
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, guard)
}
