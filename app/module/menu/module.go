package menu

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Module contains the menu service for one application instance.
type Module struct {
	Service *Service
}

// NewModule assembles the menu module without synchronizing data.
func NewModule(db *gorm.DB, permissions PermissionLookup, auditRecorder AuditRecorder) *Module {
	return &Module{Service: NewService(db, permissions, auditRecorder)}
}

// RegisterRoutes registers the menu module routes.
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, guard)
}
