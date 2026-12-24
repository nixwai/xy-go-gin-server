package article

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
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
type UploadFile = upload.File

// UploadImage is the upload metadata returned by an upload adapter.
type UploadImage = upload.Image

type Uploader interface {
	UploadImage(context.Context, UploadFile, string, string, bool) (UploadImage, error)
	PublicURL(string) string
}

// MultipartParser is the narrow multipart capability used by image handlers.
type MultipartParser func(*gin.Context, string, int, ...string) ([]UploadFile, map[string]string, error)

// Store defines article, version, draft, and read-counter persistence.
type Store interface {
	ListArticles(context.Context, ArticleQuery) ([]model.Article, int64, error)
	ListPublicArticles(context.Context, PageQuery) ([]model.Article, int64, error)
	ListVersions(context.Context, uint64, PageQuery) ([]model.ArticleVersion, int64, error)
	ListReviewVersions(context.Context, ReviewQuery) ([]model.ArticleVersion, int64, error)
	ListDrafts(context.Context, uint64, DraftQuery) ([]model.ArticleDraft, int64, error)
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

// PageQuery contains common page parameters.
type PageQuery struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"pageSize" json:"pageSize"`
}

func (q PageQuery) normalized() (PageQuery, error) {
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 20
	}
	if q.Page < 1 || q.PageSize < 1 || q.PageSize > 100 {
		return PageQuery{}, badRequest("分页参数错误")
	}
	return q, nil
}

// ArticleQuery filters the administrator article list.
type ArticleQuery struct {
	PageQuery
	Title           string `form:"title"`
	CategoryID      string `form:"categoryId"`
	CreatedByName   string `form:"createdByName"`
	PublishedByName string `form:"publishedByName"`
	PublishedFrom   string `form:"publishedFrom"`
	PublishedTo     string `form:"publishedTo"`
	IsOnline        *bool  `form:"isOnline"`
}

// DraftQuery filters private drafts.
type DraftQuery struct {
	PageQuery
	Title      string `form:"title"`
	CategoryID string `form:"categoryId"`
}

// ReviewQuery filters pending review versions.
type ReviewQuery struct {
	DraftQuery
	SubmittedByName string `form:"submittedByName"`
	SubmittedFrom   string `form:"submittedFrom"`
	SubmittedTo     string `form:"submittedTo"`
}

// ArticleIDQuery identifies an article.
type ArticleIDQuery struct {
	ID string `form:"id" json:"id"`
}

// ContentQuery identifies an article and optional version.
type ContentQuery struct {
	ArticleIDQuery
	VersionID string `form:"versionId" json:"versionId"`
}

// VersionQuery identifies an article for version history.
type VersionQuery struct {
	PageQuery
	ArticleID string `form:"articleId" json:"articleId"`
}

// ReviewDetailQuery identifies a review version.
type ReviewDetailQuery struct {
	VersionID string `form:"versionId"`
}

// DraftOpenRequest opens a draft for an article and optional source version.
type DraftOpenRequest struct {
	ArticleID       string  `json:"articleId"`
	SourceVersionID *string `json:"sourceVersionId"`
}

// DraftRevisionRequest carries the optimistic draft revision.
type DraftRevisionRequest struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
}

// DraftResetRequest restores a selected article version.
type DraftResetRequest struct {
	DraftRevisionRequest
	SourceVersionID string `json:"sourceVersionId"`
}

// DraftSaveRequest replaces a draft content snapshot.
type DraftSaveRequest struct {
	DraftRevisionRequest
	Title      string  `json:"title"`
	Summary    string  `json:"summary"`
	CategoryID *string `json:"categoryId"`
	CoverURL   *string `json:"coverUrl"`
	BodyHTML   string  `json:"bodyHtml"`
}

// ReviewSubmitRequest submits a private draft for review.
type ReviewSubmitRequest struct {
	DraftRevisionRequest
	ExpectedCurrentVersionID *string `json:"expectedCurrentVersionId"`
}

// ReviewActionRequest publishes or rejects a version after checking its base version.
type ReviewActionRequest struct {
	VersionID                string  `json:"versionId"`
	ExpectedCurrentVersionID *string `json:"expectedCurrentVersionId"`
}

// ReviewRejectRequest rejects a version with an optional reason.
type ReviewRejectRequest struct {
	ReviewActionRequest
	Reason *string `json:"reason"`
}

// StatusRequest changes an article online state.
type StatusRequest struct {
	ID       string `json:"id"`
	IsOnline bool   `json:"isOnline"`
}

// Page is a stable page response shared by article and category endpoints.
type Page[T any] struct {
	Items           []T   `json:"items"`
	Total           int64 `json:"total"`
	Page            int   `json:"page"`
	PageSize        int   `json:"pageSize"`
	TotalPages      int   `json:"totalPages"`
	HasNextPage     bool  `json:"hasNextPage"`
	HasPreviousPage bool  `json:"hasPreviousPage"`
}

// ArticleSummaryResponse is the current article projection returned to administrators.
type ArticleSummaryResponse struct {
	ID                  string `json:"id"`
	Title               string `json:"title"`
	CategoryID          string `json:"categoryId"`
	CategoryName        string `json:"categoryName"`
	CoverURL            string `json:"coverUrl"`
	CurrentVersionID    string `json:"currentVersionId"`
	Version             int    `json:"version"`
	IsOnline            bool   `json:"isOnline"`
	ReadCount           uint64 `json:"readCount"`
	CreatedBy           string `json:"createdBy"`
	CreatedByName       string `json:"createdByName"`
	CreatedAt           string `json:"createdAt"`
	PublishedBy         string `json:"publishedBy"`
	PublishedByName     string `json:"publishedByName"`
	PublishedAt         string `json:"publishedAt"`
	OnlineChangedBy     string `json:"onlineChangedBy"`
	OnlineChangedByName string `json:"onlineChangedByName"`
	OnlineChangedAt     string `json:"onlineChangedAt"`
}

// ArticleContentResponse contains a version snapshot and current online metadata.
type ArticleContentResponse struct {
	ArticleID           string  `json:"articleId"`
	VersionID           string  `json:"versionId"`
	Version             int     `json:"version"`
	Status              string  `json:"status"`
	Title               string  `json:"title"`
	Summary             string  `json:"summary"`
	CategoryID          string  `json:"categoryId"`
	CategoryName        string  `json:"categoryName"`
	CoverURL            string  `json:"coverUrl"`
	BodyHTML            string  `json:"bodyHtml"`
	SourceVersionID     *string `json:"sourceVersionId"`
	BaseVersionID       *string `json:"baseVersionId"`
	SubmittedBy         string  `json:"submittedBy"`
	SubmittedByName     string  `json:"submittedByName"`
	SubmittedAt         string  `json:"submittedAt"`
	PublishedBy         *string `json:"publishedBy"`
	PublishedByName     *string `json:"publishedByName"`
	PublishedAt         *string `json:"publishedAt"`
	RejectedBy          *string `json:"rejectedBy"`
	RejectedByName      *string `json:"rejectedByName"`
	RejectedAt          *string `json:"rejectedAt"`
	RejectReason        *string `json:"rejectReason"`
	IsOnline            bool    `json:"isOnline"`
	OnlineChangedBy     *string `json:"onlineChangedBy"`
	OnlineChangedByName *string `json:"onlineChangedByName"`
	OnlineChangedAt     *string `json:"onlineChangedAt"`
}

// ArticleVersionSummaryResponse is a version history row without body HTML.
type ArticleVersionSummaryResponse struct {
	ID              string  `json:"id"`
	ArticleID       string  `json:"articleId"`
	Version         int     `json:"version"`
	Title           string  `json:"title"`
	SourceVersionID *string `json:"sourceVersionId"`
	Status          string  `json:"status"`
	SubmittedBy     string  `json:"submittedBy"`
	SubmittedByName string  `json:"submittedByName"`
	SubmittedAt     string  `json:"submittedAt"`
	PublishedBy     *string `json:"publishedBy"`
	PublishedByName *string `json:"publishedByName"`
	PublishedAt     *string `json:"publishedAt"`
	RejectedBy      *string `json:"rejectedBy"`
	RejectedByName  *string `json:"rejectedByName"`
	RejectedAt      *string `json:"rejectedAt"`
	RejectReason    *string `json:"rejectReason"`
}

// DraftResponse is the private draft representation.
type DraftResponse struct {
	ID              string  `json:"id"`
	ArticleID       *string `json:"articleId"`
	SourceVersionID *string `json:"sourceVersionId"`
	BaseVersionID   *string `json:"baseVersionId"`
	Revision        int     `json:"revision"`
	Title           string  `json:"title"`
	Summary         string  `json:"summary"`
	CategoryID      *string `json:"categoryId"`
	CategoryName    *string `json:"categoryName"`
	CoverURL        *string `json:"coverUrl"`
	BodyHTML        string  `json:"bodyHtml"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
	RejectReason    *string `json:"rejectReason"`
}

// ReviewListItemResponse is a pending review row.
type ReviewListItemResponse struct {
	ID               string  `json:"id"`
	ArticleID        string  `json:"articleId"`
	VersionID        string  `json:"versionId"`
	Version          int     `json:"version"`
	Title            string  `json:"title"`
	CategoryID       string  `json:"categoryId"`
	CategoryName     string  `json:"categoryName"`
	CoverURL         string  `json:"coverUrl"`
	Status           string  `json:"status"`
	SubmittedBy      string  `json:"submittedBy"`
	SubmittedByName  string  `json:"submittedByName"`
	SubmittedAt      string  `json:"submittedAt"`
	CurrentVersionID *string `json:"currentVersionId"`
	CurrentVersion   int     `json:"currentVersion"`
	IsNewArticle     bool    `json:"isNewArticle"`
}

// PublicArticleCard is the anonymous list row.
type PublicArticleCard struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	CoverURL string `json:"coverUrl"`
}

// PublicArticleDetail is the anonymous article detail response.
type PublicArticleDetail struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Summary  string `json:"summary"`
	BodyHTML string `json:"bodyHtml"`
}

// ImageResponse is returned after an article image upload.
type ImageResponse struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// NewHandler creates the HTTP handler set for article routes.
func NewHandler(service *Service, parser MultipartParser) *Handler {
	return &Handler{service: service, parser: parser}
}

// Handler exposes article HTTP endpoints.
type Handler struct {
	service         *Service
	parser          MultipartParser
	categoryOptions CategoryOptionsFunc
}
