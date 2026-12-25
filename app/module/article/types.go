package article

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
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

// CategoryOptionsQuery contains the category selector filters shared with the category module.
type CategoryOptionsQuery struct {
	Page          int    `form:"page" json:"page"`
	PageSize      int    `form:"pageSize" json:"pageSize"`
	Name          string `form:"name" json:"name"`
	CreatedByName string `form:"createdByName" json:"createdByName"`
	CreatedFrom   string `form:"createdFrom" query:"nonempty" json:"createdFrom"`
	CreatedTo     string `form:"createdTo" query:"nonempty" json:"createdTo"`
}

// Validate checks category selector filters.
func (q CategoryOptionsQuery) Validate() error {
	if len([]rune(q.Name)) > 128 || len([]rune(q.CreatedByName)) > 128 {
		return badRequest("分类查询参数过长")
	}
	return validateISODateRange(q.CreatedFrom, q.CreatedTo, "创建开始时间格式无效", "创建结束时间格式无效")
}

// ArticleQuery filters the administrator article list.
type ArticleQuery struct {
	PageQuery
	Title           string `form:"title"`
	CategoryID      string `form:"categoryId" query:"nonempty"`
	CreatedByName   string `form:"createdByName"`
	PublishedByName string `form:"publishedByName"`
	PublishedFrom   string `form:"publishedFrom" query:"nonempty"`
	PublishedTo     string `form:"publishedTo" query:"nonempty"`
	IsOnline        *bool  `form:"isOnline"`
}

// Validate checks article list filters.
func (q ArticleQuery) Validate() error {
	if len([]rune(q.Title)) > 40 || len([]rune(q.CreatedByName)) > 128 || len([]rune(q.PublishedByName)) > 128 {
		return badRequest("文章查询参数过长")
	}
	if q.CategoryID != "" {
		if _, err := parseID(q.CategoryID); err != nil {
			return badRequest("分类 ID 必须为正整数字符串")
		}
	}
	if err := validateISODateRange(q.PublishedFrom, q.PublishedTo, "发布开始时间格式无效", "发布结束时间格式无效"); err != nil {
		return err
	}
	return nil
}

// DraftQuery filters private drafts.
type DraftQuery struct {
	PageQuery
	Title      string `form:"title"`
	CategoryID string `form:"categoryId" query:"nonempty"`
}

// Validate checks draft list filters.
func (q DraftQuery) Validate() error {
	if len([]rune(q.Title)) > 40 {
		return badRequest("标题不能超过40个字符")
	}
	if q.CategoryID != "" {
		if _, err := parseID(q.CategoryID); err != nil {
			return badRequest("分类 ID 必须为正整数字符串")
		}
	}
	return nil
}

// ReviewQuery filters pending review versions.
type ReviewQuery struct {
	DraftQuery
	SubmittedByName string `form:"submittedByName"`
	SubmittedFrom   string `form:"submittedFrom" query:"nonempty"`
	SubmittedTo     string `form:"submittedTo" query:"nonempty"`
}

// Validate checks pending review filters.
func (q ReviewQuery) Validate() error {
	if err := q.DraftQuery.Validate(); err != nil {
		return err
	}
	if len([]rune(q.SubmittedByName)) > 128 {
		return badRequest("提交人过长")
	}
	return validateISODateRange(q.SubmittedFrom, q.SubmittedTo, "提交开始时间格式无效", "提交结束时间格式无效")
}

// ArticleIDQuery identifies an article.
type ArticleIDQuery struct {
	ID string `form:"id" query:"nonempty" json:"id"`
}

// Validate checks the article identifier.
func (q ArticleIDQuery) Validate() error {
	_, err := parseID(q.ID)
	return err
}

// ContentQuery identifies an article and optional version.
type ContentQuery struct {
	ArticleIDQuery
	VersionID string `form:"versionId" query:"nonempty" json:"versionId"`
}

// Validate checks article and optional version identifiers.
func (q ContentQuery) Validate() error {
	if err := q.ArticleIDQuery.Validate(); err != nil {
		return err
	}
	if q.VersionID != "" {
		if _, err := parseID(q.VersionID); err != nil {
			return badRequest("版本 ID 必须为正整数字符串")
		}
	}
	return nil
}

// VersionQuery identifies an article for version history.
type VersionQuery struct {
	PageQuery
	ArticleID string `form:"articleId" query:"nonempty" json:"articleId"`
}

// Validate checks the version history query.
func (q VersionQuery) Validate() error {
	_, err := parseID(q.ArticleID)
	return err
}

// ReviewDetailQuery identifies a review version.
type ReviewDetailQuery struct {
	VersionID string `form:"versionId" query:"nonempty"`
}

// Validate checks the review version identifier.
func (q ReviewDetailQuery) Validate() error {
	_, err := parseID(q.VersionID)
	return err
}

// DraftOpenRequest opens a draft for an article and optional source version.
type DraftOpenRequest struct {
	ArticleID       string                `json:"articleId"`
	SourceVersionID ginext.NullableString `json:"sourceVersionId"`
}

// Validate checks the draft open input.
func (r DraftOpenRequest) Validate() error {
	if _, err := parseID(r.ArticleID); err != nil {
		return err
	}
	if r.SourceVersionID.Set && r.SourceVersionID.Value != nil {
		if _, err := parseID(*r.SourceVersionID.Value); err != nil {
			return badRequest("版本 ID 必须为正整数字符串")
		}
	}
	return nil
}

// DraftRevisionRequest carries the optimistic draft revision.
type DraftRevisionRequest struct {
	ID       string `json:"id"`
	Revision *int   `json:"revision"`
}

// Validate checks draft identity and revision.
func (r DraftRevisionRequest) Validate() error {
	if _, err := parseID(r.ID); err != nil {
		return err
	}
	if r.Revision == nil || *r.Revision < 0 || *r.Revision > 2147483647 {
		return badRequest("草稿修订号必须为0到2147483647的整数")
	}
	return nil
}

// RevisionValue returns the validated draft revision.
func (r DraftRevisionRequest) RevisionValue() (int, error) {
	if err := r.Validate(); err != nil {
		return 0, err
	}
	return *r.Revision, nil
}

// DraftResetRequest restores a selected article version.
type DraftResetRequest struct {
	DraftRevisionRequest
	SourceVersionID string `json:"sourceVersionId"`
}

// Validate checks draft reset input.
func (r DraftResetRequest) Validate() error {
	if err := r.DraftRevisionRequest.Validate(); err != nil {
		return err
	}
	_, err := parseID(r.SourceVersionID)
	return err
}

// DraftSaveRequest replaces a draft content snapshot.
type DraftSaveRequest struct {
	DraftRevisionRequest
	Title      ginext.NullableString `json:"title"`
	Summary    ginext.NullableString `json:"summary"`
	CategoryID ginext.NullableString `json:"categoryId"`
	CoverURL   ginext.NullableString `json:"coverUrl"`
	BodyHTML   ginext.NullableString `json:"bodyHtml"`
}

// Validate checks draft save input and required nullable semantics.
func (r DraftSaveRequest) Validate() error {
	if err := r.DraftRevisionRequest.Validate(); err != nil {
		return err
	}
	if !r.Title.Set || r.Title.Value == nil || len([]rune(*r.Title.Value)) > articleTitleLimit {
		return badRequest("标题不能超过40个字符")
	}
	if !r.Summary.Set || r.Summary.Value == nil || len([]rune(*r.Summary.Value)) > articleSummaryLimit {
		return badRequest("摘要不能超过100个字符")
	}
	if !r.CategoryID.Set {
		return badRequest("分类 ID 必须为字符串或null")
	}
	if r.CategoryID.Value != nil {
		if _, err := parseID(*r.CategoryID.Value); err != nil {
			return badRequest("分类 ID 必须为正整数字符串")
		}
	}
	if !r.CoverURL.Set || (r.CoverURL.Value != nil && len([]rune(*r.CoverURL.Value)) > 2048) {
		return badRequest("封面地址必须为字符串或null")
	}
	if !r.BodyHTML.Set || r.BodyHTML.Value == nil || len([]rune(*r.BodyHTML.Value)) > articleBodyLimit {
		return badRequest("正文 HTML 不能超过1 MiB")
	}
	return nil
}

// ReviewSubmitRequest submits a private draft for review.
type ReviewSubmitRequest struct {
	DraftRevisionRequest
	ExpectedCurrentVersionID ginext.NullableString `json:"expectedCurrentVersionId"`
}

// Validate checks review submission input.
func (r ReviewSubmitRequest) Validate() error {
	if err := r.DraftRevisionRequest.Validate(); err != nil {
		return err
	}
	if !r.ExpectedCurrentVersionID.Set {
		return badRequest("当前版本 ID 必须为字符串或null")
	}
	if r.ExpectedCurrentVersionID.Value != nil {
		if _, err := parseID(*r.ExpectedCurrentVersionID.Value); err != nil {
			return badRequest("当前版本 ID 必须为正整数字符串")
		}
	}
	return nil
}

// ReviewActionRequest publishes or rejects a version after checking its base version.
type ReviewActionRequest struct {
	VersionID                string                `json:"versionId"`
	ExpectedCurrentVersionID ginext.NullableString `json:"expectedCurrentVersionId"`
}

// Validate checks review action input.
func (r ReviewActionRequest) Validate() error {
	if _, err := parseID(r.VersionID); err != nil {
		return err
	}
	if !r.ExpectedCurrentVersionID.Set {
		return badRequest("文章版本 ID 必须为字符串或null")
	}
	if r.ExpectedCurrentVersionID.Value != nil {
		if _, err := parseID(*r.ExpectedCurrentVersionID.Value); err != nil {
			return badRequest("文章版本 ID 必须为正整数字符串")
		}
	}
	return nil
}

// ReviewRejectRequest rejects a version with an optional reason.
type ReviewRejectRequest struct {
	ReviewActionRequest
	Reason ginext.NullableString `json:"reason"`
}

// Validate checks review rejection input.
func (r ReviewRejectRequest) Validate() error {
	if err := r.ReviewActionRequest.Validate(); err != nil {
		return err
	}
	if r.Reason.Set && r.Reason.Value != nil && len([]rune(strings.TrimSpace(*r.Reason.Value))) > rejectReasonLimit {
		return badRequest("驳回原因不能超过500个字符")
	}
	return nil
}

// StatusRequest changes an article online state.
type StatusRequest struct {
	ID       string `json:"id"`
	IsOnline *bool  `json:"isOnline"`
}

// Validate checks article status input.
func (r StatusRequest) Validate() error {
	if _, err := parseID(r.ID); err != nil {
		return err
	}
	if r.IsOnline == nil {
		return badRequest("上下架状态必须为布尔值")
	}
	return nil
}

func validateISODateRange(from, to, fromMessage, toMessage string) error {
	if from != "" {
		if _, err := ginext.ParseISO8601(from); err != nil {
			return badRequest(fromMessage)
		}
	}
	if to != "" {
		if _, err := ginext.ParseISO8601(to); err != nil {
			return badRequest(toMessage)
		}
	}
	if err := ginext.AssertDateRange(from, to); err != nil {
		return badRequest("开始时间不能晚于结束时间")
	}
	return nil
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

// DraftSummaryResponse is a private draft list row without full content.
type DraftSummaryResponse struct {
	ID              string  `json:"id"`
	ArticleID       *string `json:"articleId"`
	SourceVersionID *string `json:"sourceVersionId"`
	BaseVersionID   *string `json:"baseVersionId"`
	Revision        int     `json:"revision"`
	Title           string  `json:"title"`
	CategoryID      *string `json:"categoryId"`
	CategoryName    *string `json:"categoryName"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}

// DraftResponse is the complete private draft representation.
type DraftResponse struct {
	DraftSummaryResponse
	Summary      string  `json:"summary"`
	CoverURL     *string `json:"coverUrl"`
	BodyHTML     string  `json:"bodyHtml"`
	RejectReason *string `json:"rejectReason"`
}

// ReviewListItemResponse is a pending review row.
type ReviewListItemResponse struct {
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

// ReviewDetailResponse is a pending review preview with current article state.
type ReviewDetailResponse struct {
	ArticleContentResponse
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
