package transport

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/article/service"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// MultipartParser is the HTTP multipart capability used by article image handlers.
type MultipartParser func(*gin.Context, string, int, ...string) ([]contract.UploadFile, map[string]string, error)

// Handler exposes article HTTP endpoints.
type Handler struct {
	service         *service.Service
	parser          MultipartParser
	categoryOptions contract.CategoryOptionsFunc
}

// NewHandler creates the HTTP handler set for article routes.
func NewHandler(service *service.Service, parser MultipartParser) *Handler {
	return &Handler{service: service, parser: parser}
}

// NewArticleHandler creates the HTTP handler set for article routes.
func NewArticleHandler(service *service.Service, parser MultipartParser, options ...contract.CategoryOptionsFunc) *Handler {
	handler := &Handler{service: service, parser: parser}
	if len(options) > 0 {
		handler.categoryOptions = options[0]
	}
	return handler
}

// SetCategoryOptions injects the optional category selector capability.
func (h *Handler) SetCategoryOptions(options contract.CategoryOptionsFunc) {
	h.categoryOptions = options
}

// RegisterRoutes registers all article endpoints under /article.
// List handles administrator article pagination.
func (h *Handler) List(c *gin.Context, query dto.ArticleQuery) (dto.Page[dto.ArticleSummaryResponse], error) {
	return h.service.List(c.Request.Context(), query)
}

// Detail handles administrator article metadata.
func (h *Handler) Detail(c *gin.Context, query dto.ArticleIDQuery) (dto.ArticleSummaryResponse, error) {
	return h.service.Detail(c.Request.Context(), query.ID)
}

// Content handles administrator article content.
func (h *Handler) Content(c *gin.Context, query dto.ContentQuery) (dto.ArticleContentResponse, error) {
	return h.service.Content(c.Request.Context(), query.ID, query.VersionID)
}

// CategoryOptions handles the selector page through a narrow callback.
func (h *Handler) CategoryOptions(c *gin.Context, query dto.CategoryOptionsQuery) (any, error) {
	if h.categoryOptions == nil {
		return nil, badRequest("文章分类服务未配置")
	}
	return h.categoryOptions(c.Request.Context(), query)
}

// Versions handles version history.
func (h *Handler) Versions(c *gin.Context, query dto.VersionQuery) (dto.Page[dto.ArticleVersionSummaryResponse], error) {
	return h.service.Versions(c.Request.Context(), query)
}

// Status handles online state changes.
func (h *Handler) Status(c *gin.Context, request dto.StatusRequest) (dto.ArticleSummaryResponse, error) {
	return h.service.Status(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftList handles private draft pagination.
func (h *Handler) DraftList(c *gin.Context, query dto.DraftQuery) (dto.Page[dto.DraftSummaryResponse], error) {
	return h.service.DraftList(c.Request.Context(), middleware.Current(c).ID, query)
}

// DraftDetail handles private draft detail.
func (h *Handler) DraftDetail(c *gin.Context, query dto.ArticleIDQuery) (dto.DraftResponse, error) {
	return h.service.DraftDetail(c.Request.Context(), middleware.Current(c).ID, query.ID)
}

// DraftCreate handles blank draft creation.
func (h *Handler) DraftCreate(c *gin.Context, _ struct{}) (dto.DraftResponse, error) {
	return h.service.DraftCreate(c.Request.Context(), middleware.Current(c).ID)
}

// DraftOpen handles draft opening.
func (h *Handler) DraftOpen(c *gin.Context, request dto.DraftOpenRequest) (struct {
	Draft dto.DraftResponse `json:"draft"`
}, error) {
	return h.service.DraftOpen(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftReset handles version reset.
func (h *Handler) DraftReset(c *gin.Context, request dto.DraftResetRequest) (dto.DraftResponse, error) {
	return h.service.DraftReset(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftSave handles draft saves.
func (h *Handler) DraftSave(c *gin.Context, request dto.DraftSaveRequest) (dto.DraftResponse, error) {
	return h.service.DraftSave(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftDelete handles draft deletion.
func (h *Handler) DraftDelete(c *gin.Context, request dto.DraftRevisionRequest) (any, error) {
	if err := h.service.DraftDelete(c.Request.Context(), middleware.Current(c).ID, request); err != nil {
		return nil, err
	}
	return nil, nil
}

// Submit handles review submission.
func (h *Handler) Submit(c *gin.Context, request dto.ReviewSubmitRequest) (map[string]any, error) {
	return h.service.Submit(c.Request.Context(), middleware.Current(c).ID, request)
}

// ReviewList handles review pagination.
func (h *Handler) ReviewList(c *gin.Context, query dto.ReviewQuery) (dto.Page[dto.ReviewListItemResponse], error) {
	return h.service.ReviewList(c.Request.Context(), query)
}

// ReviewDetail handles review detail.
func (h *Handler) ReviewDetail(c *gin.Context, query dto.ReviewDetailQuery) (dto.ReviewDetailResponse, error) {
	return h.service.ReviewDetail(c.Request.Context(), query.VersionID)
}

// Publish handles review publication.
func (h *Handler) Publish(c *gin.Context, request dto.ReviewActionRequest) (map[string]any, error) {
	return h.service.Publish(c.Request.Context(), middleware.Current(c).ID, request)
}

// Reject handles review rejection.
func (h *Handler) Reject(c *gin.Context, request dto.ReviewRejectRequest) (map[string]any, error) {
	return h.service.Reject(c.Request.Context(), middleware.Current(c).ID, request)
}

// PublicList handles anonymous article cards.
func (h *Handler) PublicList(c *gin.Context, query dto.PageQuery) (dto.Page[dto.PublicArticleCard], error) {
	return h.service.PublicList(c.Request.Context(), query)
}

// PublicDetail handles anonymous detail and records GET reads.
func (h *Handler) PublicDetail(c *gin.Context, query dto.ArticleIDQuery) (dto.PublicArticleDetail, error) {
	return h.service.PublicDetail(c.Request.Context(), query.ID, !middleware.IsHead(c))
}

// PublicHeadDetail handles anonymous HEAD detail without recording a read.
func (h *Handler) PublicHeadDetail(c *gin.Context, query dto.ArticleIDQuery) (dto.PublicArticleDetail, error) {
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

func badRequest(message string) error { return response.New(response.CodeBadRequest, message) }

func responseOK(c *gin.Context, value any)   { response.OK(c, value) }
func responseFail(c *gin.Context, err error) { response.Fail(c, err) }
