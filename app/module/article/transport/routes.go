package transport

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// RegisterRoutes 在 /article 下注册文章管理、审核和公开端点。
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	group := rg.Group("/article")
	admin := func(permission string) gin.HandlerFunc {
		return guard(middleware.Access{Role: middleware.Admin, Permission: permission})
	}
	group.GET("/list", admin("article.read"), ginext.WrapQuery(handler.List))
	group.GET("/detail", admin("article.read"), ginext.WrapQuery(handler.Detail))
	group.GET("/content", admin("article.read"), ginext.WrapQuery(handler.Content))
	group.GET("/category-options", admin("article.read"), ginext.WrapQuery(handler.CategoryOptions))
	group.GET("/version/list", admin("article.read"), ginext.WrapQuery(handler.Versions))
	group.POST("/status", admin("article.status"), ginext.WrapJSON(handler.Status))
	group.GET("/draft/list", admin("article.edit"), ginext.WrapQuery(handler.DraftList))
	group.GET("/draft/detail", admin("article.edit"), ginext.WrapQuery(handler.DraftDetail))
	group.POST("/draft/create", admin("article.edit"), ginext.WrapJSON(handler.DraftCreate))
	group.POST("/draft/open", admin("article.edit"), ginext.WrapJSON(handler.DraftOpen))
	group.POST("/draft/reset", admin("article.edit"), ginext.WrapJSON(handler.DraftReset))
	group.POST("/draft/save", admin("article.edit"), ginext.WrapJSON(handler.DraftSave))
	group.POST("/draft/hard-delete", admin("article.edit"), ginext.WrapJSON(handler.DraftDelete))
	group.POST("/review/submit", admin("article.edit"), ginext.WrapJSON(handler.Submit))
	group.GET("/review/list", admin("article.read"), ginext.WrapQuery(handler.ReviewList))
	group.GET("/review/detail", admin("article.read"), ginext.WrapQuery(handler.ReviewDetail))
	group.POST("/review/publish", admin("article.publish"), ginext.WrapJSON(handler.Publish))
	group.POST("/review/reject", admin("article.publish"), ginext.WrapJSON(handler.Reject))
	group.POST("/image/upload", admin("article.edit"), handler.Upload(false))
	group.POST("/image/upload-cover", admin("article.edit"), handler.Upload(true))
	public := rg.Group("/article/public")
	public.GET("/list", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		ginext.WrapQuery(handler.PublicList)(c)
	})
	public.GET("/detail", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		var query dto.ArticleIDQuery
		if err := ginext.Query(c, &query); err != nil {
			response.Fail(c, err)
			return
		}
		result, err := handler.PublicDetail(c, query)
		if err != nil {
			var publicErr *response.Error
			if errors.As(err, &publicErr) && publicErr.Code == response.CodeNotFound {
				response.FailPublicNotFound(c, publicErr.Message)
				return
			}
			response.Fail(c, err)
			return
		}
		response.OK(c, result)
	})
}
