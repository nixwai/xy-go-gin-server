package transport

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/asset/contract"
)

// RegisterRoutes registers the eleven asset endpoints under /asset.
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	folders := rg.Group("/asset/folder")
	folders.GET("/tree/all", guard(middleware.Access{Role: middleware.Admin, Permission: contract.PermissionFolderAll}), ginext.Wrap(handler.GetAllTree))
	folders.GET("/tree", guard(middleware.Access{Role: middleware.Admin, Permission: contract.PermissionFolderRead}), ginext.Wrap(handler.GetTree))
	folders.POST("/create", guard(middleware.Access{Role: middleware.Admin, Permission: contract.PermissionFolderCreate}), ginext.WrapJSON(handler.CreateFolder))
	folders.POST("/update", guard(middleware.Access{Role: middleware.Admin, Permission: contract.PermissionFolderUpdate}), ginext.WrapJSON(handler.UpdateFolder))
	folders.POST("/soft-delete", guard(middleware.Access{Role: middleware.Admin, Permission: contract.PermissionFolderDelete}), ginext.WrapJSON(handler.SoftDeleteFolder))

	images := rg.Group("/asset/image")
	images.GET("/list", guard(middleware.Access{Role: middleware.Admin, Permission: contract.PermissionImageRead}), ginext.WrapQuery(handler.ListImages))
	images.GET("/search", guard(middleware.Access{Role: middleware.Admin, Permission: contract.PermissionImageRead}), ginext.WrapQuery(handler.SearchImages))
	images.POST("/update", guard(middleware.Access{Role: middleware.Admin, Permission: contract.PermissionImageUpdate}), ginext.WrapJSON(handler.UpdateImage))
	images.POST("/soft-delete", guard(middleware.Access{Role: middleware.Admin, Permission: contract.PermissionImageDelete}), ginext.WrapJSON(handler.SoftDeleteImage))
	images.POST("/move", guard(middleware.Access{Role: middleware.Admin, Permission: contract.PermissionImageMove}), ginext.WrapJSON(handler.MoveImage))
	images.POST("/upload", guard(middleware.Access{Role: middleware.Admin, Permission: contract.PermissionImageUpload}), handler.UploadImages)
}
