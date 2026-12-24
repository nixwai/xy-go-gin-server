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
}

// Wire constructs category persistence, service, and handlers.
func Wire(deps Dependencies) (*Handler, Store) {
	var store Store
	if deps.DB == nil {
		store = NewMemoryRepository()
	} else {
		store = NewRepository(deps.DB)
	}
	return NewHandler(NewService(store, deps.References, deps.AdminName)), store
}

// Register constructs and registers the article category module.
func Register(rg *gin.RouterGroup, guard middleware.Guard, deps Dependencies) *Handler {
	handler, _ := Wire(deps)
	RegisterRoutes(rg, handler, guard)
	return handler
}
