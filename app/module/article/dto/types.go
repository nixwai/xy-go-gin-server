package dto

import (
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
)

// PageQuery 保存通用分页参数。
type PageQuery struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"pageSize" json:"pageSize"`
}

// Normalized 校验并规范分页参数；缺失值使用默认值，非法时返回错误。
func (q PageQuery) Normalized() (PageQuery, error) {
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

// CategoryOptionsQuery 保存分类选择器筛选条件。
type CategoryOptionsQuery struct {
	Page          int    `form:"page" json:"page"`
	PageSize      int    `form:"pageSize" json:"pageSize"`
	Name          string `form:"name" json:"name"`
	CreatedByName string `form:"createdByName" json:"createdByName"`
	CreatedFrom   string `form:"createdFrom" query:"nonempty" json:"createdFrom"`
	CreatedTo     string `form:"createdTo" query:"nonempty" json:"createdTo"`
}

// Validate 检查分类选择器筛选条件。
func (q CategoryOptionsQuery) Validate() error {
	if ginext.StringLength(q.Name) > 128 || ginext.StringLength(q.CreatedByName) > 128 {
		return badRequest("分类查询参数过长")
	}
	return validateISODateRange(q.CreatedFrom, q.CreatedTo, "创建开始时间格式无效", "创建结束时间格式无效")
}

// ArticleQuery 筛选管理员文章列表。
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

// Validate 检查文章列表筛选条件。
func (q ArticleQuery) Validate() error {
	if ginext.StringLength(q.Title) > 40 || ginext.StringLength(q.CreatedByName) > 128 || ginext.StringLength(q.PublishedByName) > 128 {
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

// DraftQuery 筛选私有草稿。
type DraftQuery struct {
	PageQuery
	Title      string `form:"title"`
	CategoryID string `form:"categoryId" query:"nonempty"`
}

// Validate 检查草稿列表筛选条件。
func (q DraftQuery) Validate() error {
	if ginext.StringLength(q.Title) > 40 {
		return badRequest("标题不能超过40个字符")
	}
	if q.CategoryID != "" {
		if _, err := parseID(q.CategoryID); err != nil {
			return badRequest("分类 ID 必须为正整数字符串")
		}
	}
	return nil
}

// ReviewQuery 筛选待审核版本。
type ReviewQuery struct {
	DraftQuery
	SubmittedByName string `form:"submittedByName"`
	SubmittedFrom   string `form:"submittedFrom" query:"nonempty"`
	SubmittedTo     string `form:"submittedTo" query:"nonempty"`
}

// Validate 检查待审核列表筛选条件。
func (q ReviewQuery) Validate() error {
	if err := q.DraftQuery.Validate(); err != nil {
		return err
	}
	if ginext.StringLength(q.SubmittedByName) > 128 {
		return badRequest("提交人过长")
	}
	return validateISODateRange(q.SubmittedFrom, q.SubmittedTo, "提交开始时间格式无效", "提交结束时间格式无效")
}

// ArticleIDQuery 标识一篇文章。
type ArticleIDQuery struct {
	ID string `form:"id" query:"nonempty" json:"id"`
}

// Validate 检查文章标识。
func (q ArticleIDQuery) Validate() error {
	_, err := parseID(q.ID)
	return err
}

// ContentQuery 标识文章及可选版本。
type ContentQuery struct {
	ArticleIDQuery
	VersionID string `form:"versionId" query:"nonempty" json:"versionId"`
}

// Validate 检查文章及可选版本标识。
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

// VersionQuery 标识需要查询版本历史的文章。
type VersionQuery struct {
	PageQuery
	ArticleID string `form:"articleId" query:"nonempty" json:"articleId"`
}

// Validate 检查版本历史查询。
func (q VersionQuery) Validate() error {
	_, err := parseID(q.ArticleID)
	return err
}

// ReviewDetailQuery 标识一个审核版本。
type ReviewDetailQuery struct {
	VersionID string `form:"versionId" query:"nonempty"`
}

// Validate 检查审核版本标识。
func (q ReviewDetailQuery) Validate() error {
	_, err := parseID(q.VersionID)
	return err
}

// DraftOpenRequest 打开文章草稿并可选指定来源版本。
type DraftOpenRequest struct {
	ArticleID       string                `json:"articleId"`
	SourceVersionID ginext.NullableString `json:"sourceVersionId"`
}

// Validate 检查打开草稿输入。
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

// DraftRevisionRequest 携带草稿乐观锁修订号。
type DraftRevisionRequest struct {
	ID       string `json:"id"`
	Revision *int   `json:"revision"`
}

// Validate 检查草稿标识和修订号。
func (r DraftRevisionRequest) Validate() error {
	if _, err := parseID(r.ID); err != nil {
		return err
	}
	if r.Revision == nil || *r.Revision < 0 || *r.Revision > 2147483647 {
		return badRequest("草稿修订号必须为0到2147483647的整数")
	}
	return nil
}

// RevisionValue 返回通过校验的草稿修订号。
func (r DraftRevisionRequest) RevisionValue() (int, error) {
	if err := r.Validate(); err != nil {
		return 0, err
	}
	return *r.Revision, nil
}

// DraftResetRequest 用选定文章版本重置草稿。
type DraftResetRequest struct {
	DraftRevisionRequest
	SourceVersionID string `json:"sourceVersionId"`
}

// Validate 检查草稿重置输入。
func (r DraftResetRequest) Validate() error {
	if err := r.DraftRevisionRequest.Validate(); err != nil {
		return err
	}
	_, err := parseID(r.SourceVersionID)
	return err
}

// DraftSaveRequest 替换草稿内容快照。
type DraftSaveRequest struct {
	DraftRevisionRequest
	Title      ginext.NullableString `json:"title"`
	Summary    ginext.NullableString `json:"summary"`
	CategoryID ginext.NullableString `json:"categoryId"`
	CoverURL   ginext.NullableString `json:"coverUrl"`
	BodyHTML   ginext.NullableString `json:"bodyHtml"`
}

// Validate 检查草稿保存输入及可空字段语义。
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
	if !r.CoverURL.Set || (r.CoverURL.Value != nil && ginext.StringLength(*r.CoverURL.Value) > 2048) {
		return badRequest("封面地址必须为字符串或null")
	}
	if !r.BodyHTML.Set || r.BodyHTML.Value == nil || len([]byte(*r.BodyHTML.Value)) > articleBodyLimit {
		return badRequest("正文 HTML 不能超过1 MiB")
	}
	return nil
}

// ReviewSubmitRequest 提交私有草稿以供审核。
type ReviewSubmitRequest struct {
	DraftRevisionRequest
	ExpectedCurrentVersionID ginext.NullableString `json:"expectedCurrentVersionId"`
}

// Validate 检查提交审核输入。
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

// ReviewActionRequest 在校验基础版本后发布或驳回版本。
type ReviewActionRequest struct {
	VersionID                string                `json:"versionId"`
	ExpectedCurrentVersionID ginext.NullableString `json:"expectedCurrentVersionId"`
}

// Validate 检查审核操作输入。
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

// ReviewRejectRequest 驳回版本并可选填写原因。
type ReviewRejectRequest struct {
	ReviewActionRequest
	Reason ginext.NullableString `json:"reason"`
}

// Validate 检查审核驳回输入。
func (r ReviewRejectRequest) Validate() error {
	if err := r.ReviewActionRequest.Validate(); err != nil {
		return err
	}
	if r.Reason.Set && r.Reason.Value != nil && len([]rune(strings.TrimSpace(*r.Reason.Value))) > rejectReasonLimit {
		return badRequest("驳回原因不能超过500个字符")
	}
	return nil
}

// StatusRequest 修改文章上下线状态。
type StatusRequest struct {
	ID       string `json:"id"`
	IsOnline *bool  `json:"isOnline"`
}

// Validate 检查文章状态输入。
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
	if from != "" && !ginext.ValidateISO8601(from, true) {
		return badRequest(fromMessage)
	}
	if to != "" && !ginext.ValidateISO8601(to, true) {
		return badRequest(toMessage)
	}
	if err := ginext.AssertDateRange(from, to); err != nil {
		return badRequest("开始时间不能晚于结束时间")
	}
	return nil
}

// Page 是文章和分类端点共用的分页响应。
type Page[T any] struct {
	Items           []T   `json:"items"`
	Total           int64 `json:"total"`
	Page            int   `json:"page"`
	PageSize        int   `json:"pageSize"`
	TotalPages      int   `json:"totalPages"`
	HasNextPage     bool  `json:"hasNextPage"`
	HasPreviousPage bool  `json:"hasPreviousPage"`
}

// ArticleSummaryResponse 是返回给管理员的当前文章投影。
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

// ArticleContentResponse 保存版本快照及当前上下线元数据。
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

// ArticleVersionSummaryResponse 是不含正文 HTML 的版本历史行。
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

// DraftSummaryResponse 是不含完整内容的私有草稿列表行。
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

// DraftResponse 是完整私有草稿表示。
type DraftResponse struct {
	DraftSummaryResponse
	Summary      string  `json:"summary"`
	CoverURL     *string `json:"coverUrl"`
	BodyHTML     string  `json:"bodyHtml"`
	RejectReason *string `json:"rejectReason"`
}

// ReviewListItemResponse 是待审核版本列表行。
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

// ReviewDetailResponse 是带当前文章状态的待审核版本预览。
type ReviewDetailResponse struct {
	ArticleContentResponse
	CurrentVersionID *string `json:"currentVersionId"`
	CurrentVersion   int     `json:"currentVersion"`
	IsNewArticle     bool    `json:"isNewArticle"`
}

// PublicArticleCard 是匿名文章列表项。
type PublicArticleCard struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	CoverURL string `json:"coverUrl"`
}

// PublicArticleDetail 是匿名文章详情响应。
type PublicArticleDetail struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Summary  string `json:"summary"`
	BodyHTML string `json:"bodyHtml"`
}

// ImageResponse 是文章图片上传后的响应。
type ImageResponse struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}
