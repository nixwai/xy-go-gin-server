package contract

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	uploadcontract "github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

// CategoryPort is the narrow category capability needed by article workflows.
type CategoryPort interface {
	FindByID(context.Context, uint64, bool) (string, bool, error)
	FindMany(context.Context, []uint64) (map[uint64]string, error)
	LockForReference(context.Context, uint64) (string, bool, error)
}

// AdminNameResolver resolves an administrator display name for audit snapshots.
type AdminNameResolver func(context.Context, string) (string, error)

// UploadFile is the upload data needed by the article image workflow.
type UploadFile = uploadcontract.File

// UploadImage is the upload metadata returned by an upload adapter.
type UploadImage = uploadcontract.Image

// Uploader is the narrow upload capability used by article workflows.
type Uploader interface {
	UploadImage(context.Context, UploadFile, string, string, bool) (UploadImage, error)
	PublicURL(string) string
}

// MultipartParser is the narrow multipart capability used by image handlers.
type MultipartParser func(*gin.Context, string, int, ...string) ([]UploadFile, map[string]string, error)

// CategoryOptionsFunc supplies the category selector page without coupling modules.
type CategoryOptionsFunc func(context.Context, dto.CategoryOptionsQuery) (any, error)

// Store defines article, version, draft, and read-counter persistence.
type Store interface {
	ListArticles(context.Context, dto.ArticleQuery) ([]model.Article, int64, error)
	ListPublicArticles(context.Context, dto.PageQuery) ([]model.Article, int64, error)
	ListVersions(context.Context, uint64, dto.PageQuery) ([]model.ArticleVersion, int64, error)
	ListReviewVersions(context.Context, dto.ReviewQuery) ([]model.ArticleVersion, int64, error)
	ListDrafts(context.Context, uint64, dto.DraftQuery) ([]model.ArticleDraft, int64, error)
	HasCategoryReferences(context.Context, uint64) (bool, error)
	FindArticle(context.Context, uint64, bool) (*model.Article, error)
	CreateArticle(context.Context, *model.Article) error
	UpdateArticle(context.Context, uint64, map[string]any) error
	IncrementReadCount(context.Context, uint64) (bool, error)
	FindVersion(context.Context, uint64, uint64) (*model.ArticleVersion, error)
	FindVersionByID(context.Context, uint64, bool) (*model.ArticleVersion, error)
	FindVersionByDraft(context.Context, uint64, uint64) (*model.ArticleVersion, error)
	HasPendingVersion(context.Context, uint64) (bool, error)
	NextVersion(context.Context, uint64) (int, error)
	CreateVersion(context.Context, *model.ArticleVersion) error
	UpdateVersion(context.Context, uint64, map[string]any) error
	FindDraft(context.Context, uint64, uint64, bool) (*model.ArticleDraft, error)
	FindArticleDraft(context.Context, uint64, uint64) (*model.ArticleDraft, error)
	FindBlankNewDraft(context.Context, uint64) (*model.ArticleDraft, error)
	CreateDraft(context.Context, *model.ArticleDraft) error
	UpdateDraft(context.Context, uint64, uint64, int, map[string]any) error
	DeleteDraft(context.Context, uint64) error
	Run(context.Context, func(context.Context, Store) error) error
}
