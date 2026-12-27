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

// ArticleContent is the editable content shared by drafts and versions.
type ArticleContent = contract.ArticleContent

// CategoryPort is the narrow category capability needed by article workflows.
type CategoryPort = contract.CategoryPort

// AdminNameResolver resolves an administrator display name for audit snapshots.
type AdminNameResolver = contract.AdminNameResolver

// UploadFile is the upload data needed by the article image workflow.
type UploadFile = contract.UploadFile

// UploadImage is the upload metadata returned by an upload adapter.
type UploadImage = contract.UploadImage

// Uploader is the narrow upload capability used by article workflows.
type Uploader = contract.Uploader

// MultipartParser is the narrow multipart capability used by image handlers.
type MultipartParser = transport.MultipartParser

// CategoryOptionsFunc supplies the category selector page without coupling modules.
type CategoryOptionsFunc = contract.CategoryOptionsFunc

// Store defines article, version, draft, and read-counter persistence.
type Store = contract.Store

// Service owns article drafts, versions, publication state, and public reads.
type Service = service.Service

// Handler exposes article HTTP endpoints.
type Handler = transport.Handler

// Repository persists articles, versions, and drafts with GORM.
type Repository = repository.Repository

// MemoryRepository stores article data in memory for DB-disabled tests.
type MemoryRepository = repository.MemoryRepository

// PageQuery contains common page parameters.
type PageQuery = dto.PageQuery

// CategoryOptionsQuery contains the category selector filters.
type CategoryOptionsQuery = dto.CategoryOptionsQuery

// ArticleQuery filters the administrator article list.
type ArticleQuery = dto.ArticleQuery

// DraftQuery filters private drafts.
type DraftQuery = dto.DraftQuery

// ReviewQuery filters pending review versions.
type ReviewQuery = dto.ReviewQuery

// ArticleIDQuery identifies an article.
type ArticleIDQuery = dto.ArticleIDQuery

// ContentQuery identifies an article and optional version.
type ContentQuery = dto.ContentQuery

// VersionQuery identifies an article for version history.
type VersionQuery = dto.VersionQuery

// ReviewDetailQuery identifies a review version.
type ReviewDetailQuery = dto.ReviewDetailQuery

// DraftOpenRequest opens a draft for an article and optional source version.
type DraftOpenRequest = dto.DraftOpenRequest

// DraftRevisionRequest carries the optimistic draft revision.
type DraftRevisionRequest = dto.DraftRevisionRequest

// DraftResetRequest restores a selected article version.
type DraftResetRequest = dto.DraftResetRequest

// DraftSaveRequest replaces a draft content snapshot.
type DraftSaveRequest = dto.DraftSaveRequest

// ReviewSubmitRequest submits a private draft for review.
type ReviewSubmitRequest = dto.ReviewSubmitRequest

// ReviewActionRequest publishes or rejects a version after checking its base version.
type ReviewActionRequest = dto.ReviewActionRequest

// ReviewRejectRequest rejects a version with an optional reason.
type ReviewRejectRequest = dto.ReviewRejectRequest

// StatusRequest changes an article online state.
type StatusRequest = dto.StatusRequest

// Page is a stable page response shared by article and category endpoints.
type Page[T any] = dto.Page[T]

// ArticleSummaryResponse is the current article projection returned to administrators.
type ArticleSummaryResponse = dto.ArticleSummaryResponse

// ArticleContentResponse is the complete article content response.
type ArticleContentResponse = dto.ArticleContentResponse

// ArticleVersionSummaryResponse is a version history row without body HTML.
type ArticleVersionSummaryResponse = dto.ArticleVersionSummaryResponse

// DraftSummaryResponse is a private draft list row without full content.
type DraftSummaryResponse = dto.DraftSummaryResponse

// DraftResponse is the complete private draft representation.
type DraftResponse = dto.DraftResponse

// ReviewListItemResponse is a pending review row.
type ReviewListItemResponse = dto.ReviewListItemResponse

// ReviewDetailResponse is a pending review preview with current article state.
type ReviewDetailResponse = dto.ReviewDetailResponse

// ReadRecorderOptions configures bounded asynchronous read-count recording.
type ReadRecorderOptions = service.ReadRecorderOptions

// DefaultReadRecorderOptions returns the production read-count recording defaults.
func DefaultReadRecorderOptions() ReadRecorderOptions { return service.DefaultReadRecorderOptions() }

// PublicArticleCard is the anonymous list row.
type PublicArticleCard = dto.PublicArticleCard

// PublicArticleDetail is the anonymous article detail response.
type PublicArticleDetail = dto.PublicArticleDetail

// ImageResponse is returned after an article image upload.
type ImageResponse = dto.ImageResponse

// NormalizeContent validates editable fields, migrates image URLs, and sanitizes HTML.
func NormalizeContent(input ArticleContent, imagePrefix string) (ArticleContent, error) {
	return contentpkg.NormalizeContent(input, imagePrefix)
}

// AssertPublishableContent rejects a draft that cannot become a published version.
func AssertPublishableContent(input ArticleContent) error {
	return contentpkg.AssertPublishableContent(input)
}

// PublicHTML converts stored image paths into public URLs for private readers.
func PublicHTML(body, imagePrefix string) string { return contentpkg.PublicHTML(body, imagePrefix) }

// ClientHTML converts stored article markup for anonymous readers.
func ClientHTML(body, imagePrefix string) string { return contentpkg.ClientHTML(body, imagePrefix) }

// PublicImageURL converts a stored article image path into a public URL.
func PublicImageURL(storagePath, imagePrefix string) string {
	return contentpkg.PublicImageURL(storagePath, imagePrefix)
}

// HashArticleContent returns the stable content fingerprint used for draft conflict detection.
func HashArticleContent(content ArticleContent) string { return contentpkg.HashArticleContent(content) }

// NewService creates the article application service.
func NewService(store Store, categories CategoryPort, adminName AdminNameResolver, uploads Uploader) *Service {
	return service.NewService(store, categories, adminName, uploads)
}

// NewHandler creates the HTTP handler set for article routes.
func NewHandler(service *Service, parser MultipartParser) *Handler {
	return transport.NewHandler(service, parser)
}

// NewArticleHandler creates the HTTP handler set for article routes.
func NewArticleHandler(service *Service, parser MultipartParser, options ...CategoryOptionsFunc) *Handler {
	return transport.NewArticleHandler(service, parser, options...)
}

// RegisterRoutes registers all article endpoints under /article.
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	transport.RegisterRoutes(rg, handler, guard)
}

// NewRepository creates a GORM article repository.
func NewRepository(db *gorm.DB) *Repository { return repository.NewRepository(db) }

// NewMemoryRepository creates an empty in-memory article repository.
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }
