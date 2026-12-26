package articlecategory

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Dependencies contains category module wiring inputs.
type Dependencies struct {
	DB         *gorm.DB
	References ReferencePort
	AdminName  AdminNameResolver
	Store      Store
}

// Module contains the category service, handler, and persistence store.
type Module struct {
	Service *Service
	Handler *Handler
	Store   Store
}

// NewModule constructs category persistence, service, and handlers.
func NewModule(deps Dependencies) *Module {
	store := deps.Store
	if store == nil {
		if deps.DB == nil {
			store = NewMemoryRepository()
		} else {
			store = NewRepository(deps.DB)
		}
	}
	service := NewService(store, deps.References, deps.AdminName)
	return &Module{Service: service, Handler: NewHandler(service), Store: store}
}

// SetReferences attaches article-domain reference checks after both modules are wired.
func (m *Module) SetReferences(references ReferencePort) {
	if m == nil || m.Service == nil {
		return
	}
	m.Service.SetReferences(references)
}

// RegisterRoutes registers the article category module routes.
func (m *Module) RegisterRoutes(rg *gin.RouterGroup, guard middleware.Guard) {
	RegisterRoutes(rg, m.Handler, guard)
}

// Wire constructs category persistence, service, and handlers.
func Wire(deps Dependencies) (*Handler, Store) {
	module := NewModule(deps)
	return module.Handler, module.Store
}

// Register constructs and registers the article category module.
func Register(rg *gin.RouterGroup, guard middleware.Guard, deps Dependencies) *Handler {
	module := NewModule(deps)
	module.RegisterRoutes(rg, guard)
	return module.Handler
}
