package article

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	contentpkg "github.com/nixwai/xy-go-gin-server/app/module/article/content"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/article/repository"
	"github.com/nixwai/xy-go-gin-server/app/module/article/service"
	"github.com/nixwai/xy-go-gin-server/app/module/article/transport"
	"gorm.io/gorm"
)

// ArticleContent 是草稿和版本共用的可编辑文章内容。
type ArticleContent = contract.ArticleContent

// CategoryPort 提供文章流程所需的分类查询与锁定能力。
type CategoryPort = contract.CategoryPort

// AdminNameResolver 解析用于审计快照的管理员显示名。
type AdminNameResolver = contract.AdminNameResolver

// UploadFile 是文章图片流程使用的上传文件数据。
type UploadFile = contract.UploadFile

// UploadImage 是上传适配器返回的图片元数据。
type UploadImage = contract.UploadImage

// Uploader 提供文章流程所需的图片上传与地址生成能力。
type Uploader = contract.Uploader

// MultipartParser 提供文章图片处理器所需的多部分表单解析能力。
type MultipartParser = transport.MultipartParser

// CategoryOptionsFunc 返回分类选择器分页数据。
type CategoryOptionsFunc = contract.CategoryOptionsFunc

// Store 定义文章、版本、草稿与阅读计数的持久化能力。
type Store = contract.Store

// Service 管理文章草稿、版本、发布状态和公开读取。
type Service = service.Service

// Handler 暴露文章 HTTP 端点。
type Handler = transport.Handler

// Repository 使用 GORM 持久化文章、版本和草稿。
type Repository = repository.Repository

// MemoryRepository 为无数据库测试保存文章数据。
type MemoryRepository = repository.MemoryRepository

// PageQuery 保存通用分页参数。
type PageQuery = dto.PageQuery

// CategoryOptionsQuery 保存分类选择器筛选条件。
type CategoryOptionsQuery = dto.CategoryOptionsQuery

// ArticleQuery 筛选管理员文章列表。
type ArticleQuery = dto.ArticleQuery

// DraftQuery 筛选私有草稿。
type DraftQuery = dto.DraftQuery

// ReviewQuery 筛选待审核版本。
type ReviewQuery = dto.ReviewQuery

// ArticleIDQuery 标识一篇文章。
type ArticleIDQuery = dto.ArticleIDQuery

// ContentQuery 标识文章及可选版本。
type ContentQuery = dto.ContentQuery

// VersionQuery 标识需要查询版本历史的文章。
type VersionQuery = dto.VersionQuery

// ReviewDetailQuery 标识一个审核版本。
type ReviewDetailQuery = dto.ReviewDetailQuery

// DraftOpenRequest 打开文章草稿并可选指定来源版本。
type DraftOpenRequest = dto.DraftOpenRequest

// DraftRevisionRequest 携带草稿乐观锁修订号。
type DraftRevisionRequest = dto.DraftRevisionRequest

// DraftResetRequest 用选定文章版本重置草稿。
type DraftResetRequest = dto.DraftResetRequest

// DraftSaveRequest 替换草稿内容快照。
type DraftSaveRequest = dto.DraftSaveRequest

// ReviewSubmitRequest 提交私有草稿以供审核。
type ReviewSubmitRequest = dto.ReviewSubmitRequest

// ReviewActionRequest 在校验基础版本后发布或驳回版本。
type ReviewActionRequest = dto.ReviewActionRequest

// ReviewRejectRequest 驳回版本并可选填写原因。
type ReviewRejectRequest = dto.ReviewRejectRequest

// StatusRequest 修改文章上下线状态。
type StatusRequest = dto.StatusRequest

// Page 是文章和分类端点共用的分页响应。
type Page[T any] = dto.Page[T]

// ArticleSummaryResponse 是返回给管理员的当前文章投影。
type ArticleSummaryResponse = dto.ArticleSummaryResponse

// ArticleContentResponse 是完整文章内容响应。
type ArticleContentResponse = dto.ArticleContentResponse

// ArticleVersionSummaryResponse 是不含正文 HTML 的版本历史行。
type ArticleVersionSummaryResponse = dto.ArticleVersionSummaryResponse

// DraftSummaryResponse 是不含完整内容的私有草稿列表行。
type DraftSummaryResponse = dto.DraftSummaryResponse

// DraftResponse 是完整私有草稿表示。
type DraftResponse = dto.DraftResponse

// ReviewListItemResponse 是待审核版本列表行。
type ReviewListItemResponse = dto.ReviewListItemResponse

// ReviewDetailResponse 是带当前文章状态的待审核版本预览。
type ReviewDetailResponse = dto.ReviewDetailResponse

// ReadRecorderOptions 配置有界异步阅读计数记录。
type ReadRecorderOptions = service.ReadRecorderOptions

// DefaultReadRecorderOptions 返回生产环境阅读计数记录默认值。
func DefaultReadRecorderOptions() ReadRecorderOptions { return service.DefaultReadRecorderOptions() }

// PublicArticleCard 是匿名文章列表项。
type PublicArticleCard = dto.PublicArticleCard

// PublicArticleDetail 是匿名文章详情响应。
type PublicArticleDetail = dto.PublicArticleDetail

// ImageResponse 是文章图片上传后的响应。
type ImageResponse = dto.ImageResponse

// NormalizeContent 校验可编辑字段、规范化图片 URL 并清洗 HTML。
func NormalizeContent(input ArticleContent, imagePrefix string) (ArticleContent, error) {
	return contentpkg.NormalizeContent(input, imagePrefix)
}

// AssertPublishableContent 拒绝无法发布为文章版本的内容。
func AssertPublishableContent(input ArticleContent) error {
	return contentpkg.AssertPublishableContent(input)
}

// PublicHTML 返回图片路径已转换为公开 URL 的文章 HTML。
func PublicHTML(body, imagePrefix string) string { return contentpkg.PublicHTML(body, imagePrefix) }

// ClientHTML 为匿名读者适配文章标记并规范化图片 URL。
func ClientHTML(body, imagePrefix string) string { return contentpkg.ClientHTML(body, imagePrefix) }

// PublicImageURL 将存储的文章图片路径转换为公开 URL。
func PublicImageURL(storagePath, imagePrefix string) string {
	return contentpkg.PublicImageURL(storagePath, imagePrefix)
}

// HashArticleContent 返回用于草稿冲突检测的稳定内容指纹。
func HashArticleContent(content ArticleContent) string { return contentpkg.HashArticleContent(content) }

// NewService 创建文章应用服务。
func NewService(store Store, categories CategoryPort, adminName AdminNameResolver, uploads Uploader) *Service {
	return service.NewService(store, categories, adminName, uploads)
}

// NewHandler 创建文章路由使用的 HTTP 处理器集合。
func NewHandler(service *Service, parser MultipartParser) *Handler {
	return transport.NewHandler(service, parser)
}

// NewArticleHandler 创建文章路由使用的 HTTP 处理器集合。
func NewArticleHandler(service *Service, parser MultipartParser, options ...CategoryOptionsFunc) *Handler {
	return transport.NewArticleHandler(service, parser, options...)
}

// RegisterRoutes 在 /article 下注册全部文章端点。
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	transport.RegisterRoutes(rg, handler, guard)
}

// NewRepository 创建基于 GORM 的文章仓储。
func NewRepository(db *gorm.DB) *Repository { return repository.NewRepository(db) }

// NewMemoryRepository 创建空的内存文章仓储。
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }
