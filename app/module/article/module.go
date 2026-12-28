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

// Dependencies 保存文章模块组装所需的输入。
type Dependencies struct {
	DB              *gorm.DB
	Categories      CategoryPort
	AdminName       AdminNameResolver
	Uploads         *upload.Service
	CategoryOptions CategoryOptionsFunc
}

// Module 持有文章服务、处理器和持久化存储。
type Module struct {
	Service *Service
	Handler *Handler
	Store   Store
}

// NewModule 构造文章持久化、服务和处理器。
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

// Start 启动本模块的有界阅读计数任务。
func (m *Module) Start(ctx context.Context) {
	if m != nil && m.Service != nil {
		m.Service.StartReadRecorder(ctx)
	}
}

// Stop 停止本模块的有界阅读计数任务。
func (m *Module) Stop() {
	if m != nil && m.Service != nil {
		m.Service.StopReadRecorder()
	}
}

// RegisterRoutes 注册文章模块路由。
func (m *Module) RegisterRoutes(rg *gin.RouterGroup, guard middleware.Guard) {
	transport.RegisterRoutes(rg, m.Handler, guard)
}

// Wire 构造文章持久化、服务和处理器。
func Wire(deps Dependencies) (*Handler, Store) {
	module := NewModule(deps)
	return module.Handler, module.Store
}

// Register 构造并注册文章模块。
func Register(rg *gin.RouterGroup, guard middleware.Guard, deps Dependencies) *Handler {
	module := NewModule(deps)
	module.RegisterRoutes(rg, guard)
	return module.Handler
}
