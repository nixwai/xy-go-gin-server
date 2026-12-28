package user

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Dependencies contains the inputs used to assemble the user module.
type Dependencies struct {
	DB         *gorm.DB
	Auditor    Auditor
	Repository Repository
}

// Module contains the user service and HTTP handler for one application instance.
type Module struct {
	Service *Service
	Handler *Handler
}

// NewModule assembles the user vertical slice from explicit dependencies.
func NewModule(deps Dependencies) *Module {
	var service *Service
	if deps.Repository != nil {
		service = NewServiceWithRepository(deps.Repository, deps.Auditor)
	} else {
		service = NewService(deps.DB, deps.Auditor)
	}
	return &Module{Service: service, Handler: NewHandler(service)}
}

// RegisterRoutes registers the user module routes.
func (m *Module) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	m.Handler.RegisterRoutes(router, guard)
}
