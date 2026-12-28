package articlecategory

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"gorm.io/gorm"
)

// Dependencies 保存分类模块组装所需的输入。
type Dependencies struct {
	DB         *gorm.DB
	References ReferencePort
	AdminName  AdminNameResolver
	Store      Store
}

// Module 持有分类服务、处理器和持久化存储。
type Module struct {
	Service *Service
	Handler *Handler
	Store   Store
}

// NewModule 构造分类持久化、服务和处理器。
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

// SetReferences 设置文章领域的分类引用检查能力。
func (m *Module) SetReferences(references ReferencePort) {
	if m == nil || m.Service == nil {
		return
	}
	m.Service.SetReferences(references)
}

// RegisterRoutes 注册文章分类模块路由。
func (m *Module) RegisterRoutes(rg *gin.RouterGroup, guard middleware.Guard) {
	RegisterRoutes(rg, m.Handler, guard)
}

// Wire 构造分类持久化、服务和处理器。
func Wire(deps Dependencies) (*Handler, Store) {
	module := NewModule(deps)
	return module.Handler, module.Store
}

// Register 构造并注册文章分类模块。
func Register(rg *gin.RouterGroup, guard middleware.Guard, deps Dependencies) *Handler {
	module := NewModule(deps)
	module.RegisterRoutes(rg, guard)
	return module.Handler
}
