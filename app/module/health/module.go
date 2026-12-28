package health

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Dependencies contains the infrastructure inputs used by health probes.
type Dependencies struct {
	Environment     string
	DB              *gorm.DB
	DatabaseEnabled bool
}

// Module contains the health service for one application instance.
type Module struct {
	Service *Service
}

// NewModule assembles the health module from process dependencies.
func NewModule(deps Dependencies) *Module {
	return &Module{Service: &Service{
		Environment:     deps.Environment,
		DB:              deps.DB,
		DatabaseEnabled: deps.DatabaseEnabled,
	}}
}

// RegisterRoutes registers the health module routes.
func (m *Module) RegisterRoutes(router gin.IRouter) {
	if m == nil || m.Service == nil {
		return
	}
	m.Service.Register(router)
}
