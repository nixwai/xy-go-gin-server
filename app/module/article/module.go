package article

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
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

// Wire constructs article persistence, service, and handlers.
func Wire(deps Dependencies) (*Handler, Store) {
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
	var parser MultipartParser
	if deps.Uploads != nil {
		parser = deps.Uploads.ParseMultipart
	}
	return NewArticleHandler(NewService(store, deps.Categories, deps.AdminName, uploader), parser, deps.CategoryOptions), store
}

// Register constructs and registers the article module.
func Register(rg *gin.RouterGroup, guard middleware.Guard, deps Dependencies) *Handler {
	handler, _ := Wire(deps)
	RegisterRoutes(rg, handler, guard)
	return handler
}
