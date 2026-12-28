package transport

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/article/service"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// MultipartParser 提供文章图片处理器所需的 HTTP 多部分表单解析能力。
type MultipartParser func(*gin.Context, string, int, ...string) ([]contract.UploadFile, map[string]string, error)

// Handler 暴露文章 HTTP 端点。
type Handler struct {
	service         *service.Service
	parser          MultipartParser
	categoryOptions contract.CategoryOptionsFunc
}

// NewHandler 创建文章路由使用的 HTTP 处理器集合。
func NewHandler(service *service.Service, parser MultipartParser) *Handler {
	return &Handler{service: service, parser: parser}
}

// NewArticleHandler 创建文章路由使用的 HTTP 处理器集合。
func NewArticleHandler(service *service.Service, parser MultipartParser, options ...contract.CategoryOptionsFunc) *Handler {
	handler := &Handler{service: service, parser: parser}
	if len(options) > 0 {
		handler.categoryOptions = options[0]
	}
	return handler
}

// SetCategoryOptions 注入可选的分类选择器能力。
func (h *Handler) SetCategoryOptions(options contract.CategoryOptionsFunc) {
	h.categoryOptions = options
}

// List 返回管理员文章分页列表。
func (h *Handler) List(c *gin.Context, query dto.ArticleQuery) (dto.Page[dto.ArticleSummaryResponse], error) {
	return h.service.List(c.Request.Context(), query)
}

// Detail 返回管理员文章元数据。
func (h *Handler) Detail(c *gin.Context, query dto.ArticleIDQuery) (dto.ArticleSummaryResponse, error) {
	return h.service.Detail(c.Request.Context(), query.ID)
}

// Content 返回管理员文章内容。
func (h *Handler) Content(c *gin.Context, query dto.ContentQuery) (dto.ArticleContentResponse, error) {
	return h.service.Content(c.Request.Context(), query.ID, query.VersionID)
}

// CategoryOptions 通过可选回调返回分类选择器分页数据。
func (h *Handler) CategoryOptions(c *gin.Context, query dto.CategoryOptionsQuery) (any, error) {
	if h.categoryOptions == nil {
		return nil, badRequest("文章分类服务未配置")
	}
	return h.categoryOptions(c.Request.Context(), query)
}

// Versions 返回文章版本历史。
func (h *Handler) Versions(c *gin.Context, query dto.VersionQuery) (dto.Page[dto.ArticleVersionSummaryResponse], error) {
	return h.service.Versions(c.Request.Context(), query)
}

// Status 修改文章上下线状态。
func (h *Handler) Status(c *gin.Context, request dto.StatusRequest) (dto.ArticleSummaryResponse, error) {
	return h.service.Status(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftList 返回私有草稿分页列表。
func (h *Handler) DraftList(c *gin.Context, query dto.DraftQuery) (dto.Page[dto.DraftSummaryResponse], error) {
	return h.service.DraftList(c.Request.Context(), middleware.Current(c).ID, query)
}

// DraftDetail 返回私有草稿详情。
func (h *Handler) DraftDetail(c *gin.Context, query dto.ArticleIDQuery) (dto.DraftResponse, error) {
	return h.service.DraftDetail(c.Request.Context(), middleware.Current(c).ID, query.ID)
}

// DraftCreate 创建空白草稿。
func (h *Handler) DraftCreate(c *gin.Context, _ struct{}) (dto.DraftResponse, error) {
	return h.service.DraftCreate(c.Request.Context(), middleware.Current(c).ID)
}

// DraftOpen 打开草稿。
func (h *Handler) DraftOpen(c *gin.Context, request dto.DraftOpenRequest) (struct {
	Draft dto.DraftResponse `json:"draft"`
}, error) {
	return h.service.DraftOpen(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftReset 用文章版本重置草稿。
func (h *Handler) DraftReset(c *gin.Context, request dto.DraftResetRequest) (dto.DraftResponse, error) {
	return h.service.DraftReset(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftSave 保存草稿。
func (h *Handler) DraftSave(c *gin.Context, request dto.DraftSaveRequest) (dto.DraftResponse, error) {
	return h.service.DraftSave(c.Request.Context(), middleware.Current(c).ID, request)
}

// DraftDelete 删除草稿。
func (h *Handler) DraftDelete(c *gin.Context, request dto.DraftRevisionRequest) (any, error) {
	if err := h.service.DraftDelete(c.Request.Context(), middleware.Current(c).ID, request); err != nil {
		return nil, err
	}
	return nil, nil
}

// Submit 提交文章审核。
func (h *Handler) Submit(c *gin.Context, request dto.ReviewSubmitRequest) (map[string]any, error) {
	return h.service.Submit(c.Request.Context(), middleware.Current(c).ID, request)
}

// ReviewList 返回审核列表分页结果。
func (h *Handler) ReviewList(c *gin.Context, query dto.ReviewQuery) (dto.Page[dto.ReviewListItemResponse], error) {
	return h.service.ReviewList(c.Request.Context(), query)
}

// ReviewDetail 返回审核详情。
func (h *Handler) ReviewDetail(c *gin.Context, query dto.ReviewDetailQuery) (dto.ReviewDetailResponse, error) {
	return h.service.ReviewDetail(c.Request.Context(), query.VersionID)
}

// Publish 发布审核版本。
func (h *Handler) Publish(c *gin.Context, request dto.ReviewActionRequest) (map[string]any, error) {
	return h.service.Publish(c.Request.Context(), middleware.Current(c).ID, request)
}

// Reject 驳回审核版本。
func (h *Handler) Reject(c *gin.Context, request dto.ReviewRejectRequest) (map[string]any, error) {
	return h.service.Reject(c.Request.Context(), middleware.Current(c).ID, request)
}

// PublicList 返回匿名文章卡片。
func (h *Handler) PublicList(c *gin.Context, query dto.PageQuery) (dto.Page[dto.PublicArticleCard], error) {
	return h.service.PublicList(c.Request.Context(), query)
}

// PublicDetail 返回匿名文章详情并记录 GET 阅读。
func (h *Handler) PublicDetail(c *gin.Context, query dto.ArticleIDQuery) (dto.PublicArticleDetail, error) {
	return h.service.PublicDetail(c.Request.Context(), query.ID, !middleware.IsHead(c))
}

// PublicHeadDetail 返回匿名文章 HEAD 详情且不记录阅读。
func (h *Handler) PublicHeadDetail(c *gin.Context, query dto.ArticleIDQuery) (dto.PublicArticleDetail, error) {
	return h.service.PublicDetail(c.Request.Context(), query.ID, false)
}

// Upload 创建多部分图片上传端点。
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
