package permission

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Module contains the permission service for one application instance.
type Module struct {
	Service *Service
}

// NewModule assembles the permission module without synchronizing data.
func NewModule(db *gorm.DB, auditRecorder AuditRecorder) *Module {
	return &Module{Service: NewService(db, auditRecorder)}
}

// RegisterRoutes registers the permission module routes.
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, guard)
}
