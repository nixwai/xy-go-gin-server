package article

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// CategoryOptionsFunc supplies the category selector page without coupling modules.
type CategoryOptionsFunc func(context.Context, CategoryOptionsQuery) (any, error)

// NewArticleHandler creates the HTTP handler set for article routes.
func NewArticleHandler(service *Service, parser MultipartParser, options ...CategoryOptionsFunc) *Handler {
	handler := &Handler{service: service, parser: parser}
	if len(options) > 0 {
		handler.categoryOptions = options[0]
	}
	return handler
}

// SetCategoryOptions injects the optional category selector capability.
func (h *Handler) SetCategoryOptions(options CategoryOptionsFunc) { h.categoryOptions = options }

// RegisterRoutes registers all article endpoints under /article.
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
		var query ArticleIDQuery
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

// List handles administrator article pagination.
func (h *Handler) List(c *gin.Context, query ArticleQuery) (Page[ArticleSummaryResponse], error) {
	return h.service.List(c.Request.Context(), query)
}

// Detail handles administrator article metadata.
func (h *Handler) Detail(c *gin.Context, query ArticleIDQuery) (ArticleSummaryResponse, error) {
	return h.service.Detail(c.Request.Context(), query.ID)
}

// Content handles administrator article content.
func (h *Handler) Content(c *gin.Context, query ContentQuery) (ArticleContentResponse, error) {
	return h.service.Content(c.Request.Context(), query.ID, query.VersionID)
}

// CategoryOptions handles the selector page through a narrow callback.
func (h *Handler) CategoryOptions(c *gin.Context, query CategoryOptionsQuery) (any, error) {
	if h.categoryOptions == nil {
		return nil, badRequest("文章分类服务未配置")
	}
	return h.categoryOptions(c.Request.Context(), query)
}

// Versions handles version history.
func (h *Handler) Versions(c *gin.Context, query VersionQuery) (Page[ArticleVersionSummaryResponse], error) {
	return h.service.Versions(c.Request.Context(), query)
}

// Status handles online state changes.
func (h *Handler) Status(c *gin.Context, request StatusRequest) (ArticleSummaryResponse, error) {
	return h.service.Status(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftList handles private draft pagination.
func (h *Handler) DraftList(c *gin.Context, query DraftQuery) (Page[DraftSummaryResponse], error) {
	return h.service.DraftList(c.Request.Context(), middleware.Current(c).ID, query)
}

// DraftDetail handles private draft detail.
func (h *Handler) DraftDetail(c *gin.Context, query ArticleIDQuery) (DraftResponse, error) {
	return h.service.DraftDetail(c.Request.Context(), middleware.Current(c).ID, query.ID)
}

// DraftCreate handles blank draft creation.
func (h *Handler) DraftCreate(c *gin.Context, _ struct{}) (DraftResponse, error) {
	return h.service.DraftCreate(c.Request.Context(), middleware.Current(c).ID)
}

// DraftOpen handles draft opening.
func (h *Handler) DraftOpen(c *gin.Context, request DraftOpenRequest) (struct {
	Draft DraftResponse `json:"draft"`
}, error) {
	return h.service.DraftOpen(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftReset handles version reset.
func (h *Handler) DraftReset(c *gin.Context, request DraftResetRequest) (DraftResponse, error) {
	return h.service.DraftReset(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftSave handles draft saves.
func (h *Handler) DraftSave(c *gin.Context, request DraftSaveRequest) (DraftResponse, error) {
	return h.service.DraftSave(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftDelete handles draft deletion.
func (h *Handler) DraftDelete(c *gin.Context, request DraftRevisionRequest) (any, error) {
	if err := h.service.DraftDelete(c.Request.Context(), middleware.Current(c).ID, request); err != nil {
		return nil, err
	}
	return nil, nil
}

// Submit handles review submission.
func (h *Handler) Submit(c *gin.Context, request ReviewSubmitRequest) (map[string]any, error) {
	return h.service.Submit(c.Request.Context(), middleware.Current(c).ID, request)
}

// ReviewList handles review pagination.
func (h *Handler) ReviewList(c *gin.Context, query ReviewQuery) (Page[ReviewListItemResponse], error) {
	return h.service.ReviewList(c.Request.Context(), query)
}

// ReviewDetail handles review detail.
func (h *Handler) ReviewDetail(c *gin.Context, query ReviewDetailQuery) (ReviewDetailResponse, error) {
	return h.service.ReviewDetail(c.Request.Context(), query.VersionID)
}

// Publish handles review publication.
func (h *Handler) Publish(c *gin.Context, request ReviewActionRequest) (map[string]any, error) {
	return h.service.Publish(c.Request.Context(), middleware.Current(c).ID, request)
}

// Reject handles review rejection.
func (h *Handler) Reject(c *gin.Context, request ReviewRejectRequest) (map[string]any, error) {
	return h.service.Reject(c.Request.Context(), middleware.Current(c).ID, request)
}

// PublicList handles anonymous article cards.
func (h *Handler) PublicList(c *gin.Context, query PageQuery) (Page[PublicArticleCard], error) {
	return h.service.PublicList(c.Request.Context(), query)
}

// PublicDetail handles anonymous detail and records GET reads.
func (h *Handler) PublicDetail(c *gin.Context, query ArticleIDQuery) (PublicArticleDetail, error) {
	return h.service.PublicDetail(c.Request.Context(), query.ID, !middleware.IsHead(c))
}

// PublicHeadDetail handles anonymous HEAD detail without recording a read.
func (h *Handler) PublicHeadDetail(c *gin.Context, query ArticleIDQuery) (PublicArticleDetail, error) {
	return h.service.PublicDetail(c.Request.Context(), query.ID, false)
}

// Upload creates a multipart image endpoint.
func (h *Handler) Upload(cover bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if h.parser == nil {
			responseFail(c, badRequest("上传服务未配置"))
			return
		}
		files, _, err := h.parser(c, "file", 1)
		if err != nil {
			responseFail(c, err)
			return
		}
		if len(files) != 1 {
			responseFail(c, badRequest("请选择要上传的图片"))
			return
		}
		result, err := h.service.UploadImage(c.Request.Context(), files[0], !cover)
		if err != nil {
			responseFail(c, err)
			return
		}
		responseOK(c, result)
	}
}

func responseOK(c *gin.Context, value any)   { response.OK(c, value) }
func responseFail(c *gin.Context, err error) { response.Fail(c, err) }
