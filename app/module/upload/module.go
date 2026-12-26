package upload

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
)

// Dependencies contains the inputs used to assemble the upload module.
type Dependencies struct {
	Options   Options
	Storage   ObjectStorage
	Processor ImageProcessor
}

// Module contains the upload service for one application instance.
type Module struct {
	Service *Service
}

// NewModule assembles the upload module without making network requests or starting workers.
func NewModule(deps Dependencies) (*Module, error) {
	svc, err := NewService(deps.Options, deps.Storage, deps.Processor)
	if err != nil {
		return nil, err
	}
	return &Module{Service: svc}, nil
}

// RegisterRoutes registers the upload module routes.
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	if m == nil || m.Service == nil {
		return
	}
	RegisterRoutes(router, m.Service, guard)
}
