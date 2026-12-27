package article

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/article/service"
	"github.com/nixwai/xy-go-gin-server/app/module/article/transport"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
	"gorm.io/gorm"
)

// Dependencies contains article module wiring inputs.
type Dependencies struct {
	DB              *gorm.DB
	Categories      CategoryPort
	AdminName       AdminNameResolver
	Uploads         *upload.Service
	CategoryOptions CategoryOptionsFunc
}

// Module contains the article service, handler, and persistence store.
type Module struct {
	Service *Service
	Handler *Handler
	Store   Store
}

// NewModule constructs article persistence, service, and handlers.
func NewModule(deps Dependencies) *Module {
	var store Store
	if deps.DB == nil {
		store = NewMemoryRepository()
	} else {
		store = NewRepository(deps.DB)
	}
	var uploader Uploader
	if deps.Uploads != nil {
		uploader = deps.Uploads
	}
	var parser transport.MultipartParser
	if deps.Uploads != nil {
		parser = deps.Uploads.ParseMultipart
	}
	articleService := service.NewService(store, deps.Categories, deps.AdminName, uploader)
	handler := transport.NewArticleHandler(articleService, parser, deps.CategoryOptions)
	return &Module{Service: articleService, Handler: handler, Store: store}
}

// Start starts the bounded read-count worker for this module.
func (m *Module) Start(ctx context.Context) {
	if m != nil && m.Service != nil {
		m.Service.StartReadRecorder(ctx)
	}
}

// Stop stops the bounded read-count worker for this module.
func (m *Module) Stop() {
	if m != nil && m.Service != nil {
		m.Service.StopReadRecorder()
	}
}

// RegisterRoutes registers the article module routes.
func (m *Module) RegisterRoutes(rg *gin.RouterGroup, guard middleware.Guard) {
	transport.RegisterRoutes(rg, m.Handler, guard)
}

// Wire constructs article persistence, service, and handlers.
func Wire(deps Dependencies) (*Handler, Store) {
	module := NewModule(deps)
	return module.Handler, module.Store
}

// Register constructs and registers the article module.
func Register(rg *gin.RouterGroup, guard middleware.Guard, deps Dependencies) *Handler {
	module := NewModule(deps)
	module.RegisterRoutes(rg, guard)
	return module.Handler
}
