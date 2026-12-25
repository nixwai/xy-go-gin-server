package article

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// NewService creates the article application service.
func NewService(store Store, categories CategoryPort, adminName AdminNameResolver, uploads Uploader) *Service {
	return &Service{store: store, categories: categories, adminName: adminName, uploads: uploads}
}

// Service owns article drafts, versions, publication state, and public reads.
type Service struct {
	store      Store
	categories CategoryPort
	adminName  AdminNameResolver
	uploads    Uploader
}

// List returns administrator article summaries.
func (s *Service) List(ctx context.Context, query ArticleQuery) (Page[ArticleSummaryResponse], error) {
	if err := query.Validate(); err != nil {
		return Page[ArticleSummaryResponse]{}, err
	}
	var err error
	query.PageQuery, err = query.PageQuery.normalized()
	if err != nil {
		return Page[ArticleSummaryResponse]{}, err
	}
	items, total, err := s.store.ListArticles(ctx, query)
	if err != nil {
		return Page[ArticleSummaryResponse]{}, err
	}
	names, err := s.categoryNames(ctx, items)
	if err != nil {
		return Page[ArticleSummaryResponse]{}, err
	}
	result := make([]ArticleSummaryResponse, 0, len(items))
	for _, item := range items {
		result = append(result, s.articleSummary(item, names[item.CategoryID]))
	}
	return makePage(result, total, query.Page, query.PageSize), nil
}

// Detail returns current article metadata.
func (s *Service) Detail(ctx context.Context, idValue string) (ArticleSummaryResponse, error) {
	id, err := parseID(idValue)
	if err != nil {
		return ArticleSummaryResponse{}, err
	}
	item, err := s.store.FindArticle(ctx, id, false)
	if err != nil {
		return ArticleSummaryResponse{}, err
	}
	if item == nil || item.CurrentVersionID == nil {
		return ArticleSummaryResponse{}, notFound("文章不存在")
	}
	name, _, err := s.category(ctx, item.CategoryID, false)
	if err != nil {
		return ArticleSummaryResponse{}, err
	}
	return s.articleSummary(*item, name), nil
}

// Content returns current or selected version content for administrators.
func (s *Service) Content(ctx context.Context, idValue, versionValue string) (ArticleContentResponse, error) {
	id, err := parseID(idValue)
	if err != nil {
		return ArticleContentResponse{}, err
	}
	articleItem, err := s.store.FindArticle(ctx, id, false)
	if err != nil {
		return ArticleContentResponse{}, err
	}
	if articleItem == nil {
		return ArticleContentResponse{}, notFound("文章不存在")
	}
	versionID := articleItem.CurrentVersionID
	if versionValue != "" {
		versionID, err = optionalID(versionValue)
		if err != nil {
			return ArticleContentResponse{}, err
		}
	}
	if versionID == nil {
		return ArticleContentResponse{}, notFound("文章不存在")
	}
	versionItem, err := s.store.FindVersion(ctx, id, *versionID)
	if err != nil {
		return ArticleContentResponse{}, err
	}
	if versionItem == nil {
		return ArticleContentResponse{}, notFound("文章版本不存在")
	}
	name, ok, err := s.category(ctx, versionItem.CategoryID, false)
	if err != nil {
		return ArticleContentResponse{}, err
	}
	if !ok {
		name = "分类已删除"
	}
	return s.contentResponse(*versionItem, *articleItem, name), nil
}

// Versions returns immutable version summaries for an article.
func (s *Service) Versions(ctx context.Context, query VersionQuery) (Page[ArticleVersionSummaryResponse], error) {
	if err := query.Validate(); err != nil {
		return Page[ArticleVersionSummaryResponse]{}, err
	}
	id, err := parseID(query.ArticleID)
	if err != nil {
		return Page[ArticleVersionSummaryResponse]{}, err
	}
	query.PageQuery, err = query.PageQuery.normalized()
	if err != nil {
		return Page[ArticleVersionSummaryResponse]{}, err
	}
	item, err := s.store.FindArticle(ctx, id, false)
	if err != nil {
		return Page[ArticleVersionSummaryResponse]{}, err
	}
	if item == nil || item.CurrentVersionID == nil {
		return Page[ArticleVersionSummaryResponse]{}, notFound("文章不存在")
	}
	versions, total, err := s.store.ListVersions(ctx, id, query.PageQuery)
	if err != nil {
		return Page[ArticleVersionSummaryResponse]{}, err
	}
	result := make([]ArticleVersionSummaryResponse, 0, len(versions))
	for _, version := range versions {
		result = append(result, versionSummary(version))
	}
	return makePage(result, total, query.Page, query.PageSize), nil
}

// ReviewList returns pending review versions with current article state.
func (s *Service) ReviewList(ctx context.Context, query ReviewQuery) (Page[ReviewListItemResponse], error) {
	if err := query.Validate(); err != nil {
		return Page[ReviewListItemResponse]{}, err
	}
	var err error
	query.PageQuery, err = query.PageQuery.normalized()
	if err != nil {
		return Page[ReviewListItemResponse]{}, err
	}
	items, total, err := s.store.ListReviewVersions(ctx, query)
	if err != nil {
		return Page[ReviewListItemResponse]{}, err
	}
	result := make([]ReviewListItemResponse, 0, len(items))
	for _, item := range items {
		articleItem, e := s.store.FindArticle(ctx, item.ArticleID, false)
		if e != nil {
			return Page[ReviewListItemResponse]{}, e
		}
		name, ok, e := s.category(ctx, item.CategoryID, false)
		if e != nil {
			return Page[ReviewListItemResponse]{}, e
		}
		if !ok {
			name = "分类已删除"
		}
		var current *string
		currentVersion := 0
		isNew := true
		if articleItem != nil {
			current = uintPtrString(articleItem.CurrentVersionID)
			currentVersion = articleItem.Version
			isNew = articleItem.CurrentVersionID == nil
		}
		result = append(result, ReviewListItemResponse{ArticleID: strconv.FormatUint(item.ArticleID, 10), VersionID: strconv.FormatUint(item.ID, 10), Version: item.Version, Title: item.Title, CategoryID: strconv.FormatUint(item.CategoryID, 10), CategoryName: name, CoverURL: PublicImageURL(item.CoverURL, s.imagePrefix()), Status: item.Status, SubmittedBy: strconv.FormatUint(item.SubmittedBy, 10), SubmittedByName: item.SubmittedByName, SubmittedAt: ginext.Time(item.SubmittedAt), CurrentVersionID: current, CurrentVersion: currentVersion, IsNewArticle: isNew})
	}
	return makePage(result, total, query.Page, query.PageSize), nil
}

// ReviewDetail returns a full review version preview.
func (s *Service) ReviewDetail(ctx context.Context, versionValue string) (ReviewDetailResponse, error) {
	versionID, err := parseID(versionValue)
	if err != nil {
		return ReviewDetailResponse{}, err
	}
	version, err := s.store.FindVersionByID(ctx, versionID, false)
	if err != nil {
		return ReviewDetailResponse{}, err
	}
	if version == nil {
		return ReviewDetailResponse{}, notFound("文章版本不存在")
	}
	articleItem, err := s.store.FindArticle(ctx, version.ArticleID, false)
	if err != nil {
		return ReviewDetailResponse{}, err
	}
	if articleItem == nil {
		return ReviewDetailResponse{}, notFound("文章不存在")
	}
	name, ok, err := s.category(ctx, version.CategoryID, false)
	if err != nil {
		return ReviewDetailResponse{}, err
	}
	if !ok {
		name = "分类已删除"
	}
	content := s.contentResponse(*version, *articleItem, name)
	return ReviewDetailResponse{ArticleContentResponse: content, CurrentVersionID: uintPtrString(articleItem.CurrentVersionID), CurrentVersion: articleItem.Version, IsNewArticle: articleItem.CurrentVersionID == nil}, nil
}

// Status changes an article online state without creating a version.
func (s *Service) Status(ctx context.Context, actorID string, input StatusRequest) (ArticleSummaryResponse, error) {
	if err := input.Validate(); err != nil {
		return ArticleSummaryResponse{}, err
	}
	actorName, err := s.resolveName(ctx, actorID)
	if err != nil {
		return ArticleSummaryResponse{}, err
	}
	id, err := parseID(input.ID)
	if err != nil {
		return ArticleSummaryResponse{}, err
	}
	actorIDNumber := parseNumeric(actorID)
	var result ArticleSummaryResponse
	err = s.store.Run(ctx, func(txctx context.Context, store Store) error {
		item, e := store.FindArticle(txctx, id, true)
		if e != nil {
			return e
		}
		if item == nil || item.CurrentVersionID == nil {
			return notFound("文章不存在")
		}
		now := time.Now().UTC()
		changes := map[string]any{"is_online": *input.IsOnline, "online_changed_by": actorIDNumber, "online_changed_by_name": actorName, "online_changed_at": now}
		if e = store.UpdateArticle(txctx, id, changes); e != nil {
			return e
		}
		item.IsOnline = *input.IsOnline
		item.OnlineChangedBy = &actorIDNumber
		item.OnlineChangedByName = &actorName
		item.OnlineChangedAt = &now
		name, _, e := s.category(txctx, item.CategoryID, false)
		if e != nil {
			return e
		}
		result = s.articleSummary(*item, name)
		return nil
	})
	return result, err
}

// PublicList returns anonymous cards for online articles.
func (s *Service) PublicList(ctx context.Context, query PageQuery) (Page[PublicArticleCard], error) {
	var err error
	query, err = query.normalized()
	if err != nil {
		return Page[PublicArticleCard]{}, err
	}
	items, total, err := s.store.ListPublicArticles(ctx, query)
	if err != nil {
		return Page[PublicArticleCard]{}, err
	}
	result := make([]PublicArticleCard, 0, len(items))
	for _, item := range items {
		result = append(result, PublicArticleCard{ID: strconv.FormatUint(item.ID, 10), Title: item.Title, CoverURL: PublicImageURL(item.CoverURL, s.imagePrefix())})
	}
	return makePage(result, total, query.Page, query.PageSize), nil
}

// PublicDetail returns online content and optionally records one read.
func (s *Service) PublicDetail(ctx context.Context, idValue string, recordRead bool) (PublicArticleDetail, error) {
	id, err := parseID(idValue)
	if err != nil {
		return PublicArticleDetail{}, err
	}
	item, err := s.store.FindArticle(ctx, id, false)
	if err != nil {
		return PublicArticleDetail{}, err
	}
	if item == nil || !item.IsOnline || item.CurrentVersionID == nil {
		return PublicArticleDetail{}, notFound("文章不存在")
	}
	version, err := s.store.FindVersion(ctx, id, *item.CurrentVersionID)
	if err != nil {
		return PublicArticleDetail{}, err
	}
	if version == nil {
		return PublicArticleDetail{}, notFound("文章不存在")
	}
	if recordRead {
		_, _ = s.store.IncrementReadCount(ctx, id)
	}
	return PublicArticleDetail{ID: strconv.FormatUint(id, 10), Title: version.Title, Summary: version.Summary, BodyHTML: ClientHTML(version.BodyHTML, s.imagePrefix())}, nil
}

// UploadImage stores one article image through the configured upload adapter.
func (s *Service) UploadImage(ctx context.Context, file UploadFile, allowGIF bool) (ImageResponse, error) {
	if len(file.Buffer) == 0 {
		return ImageResponse{}, badRequest("请选择要上传的图片")
	}
	if s.uploads == nil {
		return ImageResponse{}, response.New(response.CodeInternal, "上传服务未配置")
	}
	image, err := s.uploads.UploadImage(ctx, file, "article", "images", allowGIF)
	if err != nil {
		return ImageResponse{}, err
	}
	return ImageResponse{URL: s.uploads.PublicURL(image.StorageKey), Width: image.Width, Height: image.Height}, nil
}

func (s *Service) imagePrefix() string {
	if s.uploads == nil {
		return "http://test.local/images/"
	}
	return s.uploads.PublicURL("images/")
}
func (s *Service) resolveName(ctx context.Context, id string) (string, error) {
	if s.adminName == nil {
		return id, nil
	}
	name, err := s.adminName(ctx, id)
	if err != nil {
		return "", err
	}
	if name == "" {
		return id, nil
	}
	return name, nil
}
func (s *Service) category(ctx context.Context, id uint64, lock bool) (string, bool, error) {
	if s.categories == nil {
		return "", false, nil
	}
	return s.categories.FindByID(ctx, id, lock)
}
func (s *Service) categoryNames(ctx context.Context, items []model.Article) (map[uint64]string, error) {
	ids := make([]uint64, 0, len(items))
	seen := map[uint64]struct{}{}
	for _, item := range items {
		if _, ok := seen[item.CategoryID]; !ok {
			seen[item.CategoryID] = struct{}{}
			ids = append(ids, item.CategoryID)
		}
	}
	if s.categories == nil {
		return map[uint64]string{}, nil
	}
	return s.categories.FindMany(ctx, ids)
}
func (s *Service) categoryNamesForDrafts(ctx context.Context, items []model.ArticleDraft) (map[uint64]string, error) {
	ids := make([]uint64, 0, len(items))
	seen := map[uint64]struct{}{}
	for _, item := range items {
		if item.CategoryID != nil {
			if _, ok := seen[*item.CategoryID]; !ok {
				seen[*item.CategoryID] = struct{}{}
				ids = append(ids, *item.CategoryID)
			}
		}
	}
	if s.categories == nil {
		return map[uint64]string{}, nil
	}
	return s.categories.FindMany(ctx, ids)
}
func (s *Service) assertDraftEditable(ctx context.Context, draft *model.ArticleDraft) error {
	if draft.ArticleID == nil {
		return nil
	}
	pending, err := s.store.HasPendingVersion(ctx, *draft.ArticleID)
	if err != nil {
		return err
	}
	if pending {
		return reviewPending()
	}
	return nil
}
func (s *Service) publicDraft(ctx context.Context, item model.ArticleDraft) DraftResponse {
	var reject *string
	if item.ArticleID != nil && item.SourceVersionID != nil {
		if version, err := s.store.FindVersion(ctx, *item.ArticleID, *item.SourceVersionID); err == nil && version != nil && version.Status == model.ArticleVersionRejected {
			reject = version.RejectReason
		}
	}
	name := ""
	if item.CategoryID != nil {
		if value, ok, _ := s.category(ctx, *item.CategoryID, false); ok {
			name = value
		}
	}
	summary := s.draftSummaryResponse(item, name)
	return DraftResponse{DraftSummaryResponse: summary, Summary: item.Summary, CoverURL: optionalStringMap(item.CoverURL, s.imagePrefix()), BodyHTML: PublicHTML(item.BodyHTML, s.imagePrefix()), RejectReason: reject}
}
func (s *Service) draftSummaryResponse(item model.ArticleDraft, name string) DraftSummaryResponse {
	return DraftSummaryResponse{ID: strconv.FormatUint(item.ID, 10), ArticleID: uintPtrString(item.ArticleID), SourceVersionID: uintPtrString(item.SourceVersionID), BaseVersionID: uintPtrString(item.BaseVersionID), Revision: item.Revision, Title: item.Title, CategoryID: uintPtrString(item.CategoryID), CategoryName: optionalString(name), CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
}
func (s *Service) articleSummary(item model.Article, name string) ArticleSummaryResponse {
	return ArticleSummaryResponse{ID: strconv.FormatUint(item.ID, 10), Title: item.Title, CategoryID: strconv.FormatUint(item.CategoryID, 10), CategoryName: defaultCategory(name), CoverURL: PublicImageURL(item.CoverURL, s.imagePrefix()), CurrentVersionID: uintValueString(item.CurrentVersionID), Version: item.Version, IsOnline: item.IsOnline, ReadCount: item.ReadCount, CreatedBy: strconv.FormatUint(item.CreatedBy, 10), CreatedByName: item.CreatedByName, CreatedAt: ginext.Time(item.CreatedAt), PublishedBy: uintValueString(item.PublishedBy), PublishedByName: stringValue(item.PublishedByName), PublishedAt: timeValue(item.PublishedAt), OnlineChangedBy: uintValueString(item.OnlineChangedBy), OnlineChangedByName: stringValue(item.OnlineChangedByName), OnlineChangedAt: timeValue(item.OnlineChangedAt)}
}
func (s *Service) contentResponse(version model.ArticleVersion, item model.Article, name string) ArticleContentResponse {
	return ArticleContentResponse{ArticleID: strconv.FormatUint(version.ArticleID, 10), VersionID: strconv.FormatUint(version.ID, 10), Version: version.Version, Status: version.Status, Title: version.Title, Summary: version.Summary, CategoryID: strconv.FormatUint(version.CategoryID, 10), CategoryName: defaultCategory(name), CoverURL: PublicImageURL(version.CoverURL, s.imagePrefix()), BodyHTML: PublicHTML(version.BodyHTML, s.imagePrefix()), SourceVersionID: uintPtrString(version.SourceVersionID), BaseVersionID: uintPtrString(version.BaseVersionID), SubmittedBy: strconv.FormatUint(version.SubmittedBy, 10), SubmittedByName: version.SubmittedByName, SubmittedAt: ginext.Time(version.SubmittedAt), PublishedBy: uintPtrString(version.PublishedBy), PublishedByName: version.PublishedByName, PublishedAt: timePtrString(version.PublishedAt), RejectedBy: uintPtrString(version.RejectedBy), RejectedByName: version.RejectedByName, RejectedAt: timePtrString(version.RejectedAt), RejectReason: version.RejectReason, IsOnline: item.IsOnline, OnlineChangedBy: uintPtrString(item.OnlineChangedBy), OnlineChangedByName: item.OnlineChangedByName, OnlineChangedAt: timePtrString(item.OnlineChangedAt)}
}
func versionSummary(item model.ArticleVersion) ArticleVersionSummaryResponse {
	return ArticleVersionSummaryResponse{ID: strconv.FormatUint(item.ID, 10), ArticleID: strconv.FormatUint(item.ArticleID, 10), Version: item.Version, Title: item.Title, SourceVersionID: uintPtrString(item.SourceVersionID), Status: item.Status, SubmittedBy: strconv.FormatUint(item.SubmittedBy, 10), SubmittedByName: item.SubmittedByName, SubmittedAt: ginext.Time(item.SubmittedAt), PublishedBy: uintPtrString(item.PublishedBy), PublishedByName: item.PublishedByName, PublishedAt: timePtrString(item.PublishedAt), RejectedBy: uintPtrString(item.RejectedBy), RejectedByName: item.RejectedByName, RejectedAt: timePtrString(item.RejectedAt), RejectReason: item.RejectReason}
}
func makePage[T any](items []T, total int64, pageNumber, pageSize int) Page[T] {
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}
	return Page[T]{Items: items, Total: total, Page: pageNumber, PageSize: pageSize, TotalPages: totalPages, HasNextPage: pageNumber < totalPages, HasPreviousPage: pageNumber > 1 && total > 0}
}
func parseID(value string) (uint64, error) {
	if !idPattern.MatchString(value) {
		return 0, badRequest("记录 ID 必须为正整数字符串")
	}
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, badRequest("记录 ID 必须为正整数字符串")
	}
	return id, nil
}
func optionalID(value string) (*uint64, error) {
	if value == "" {
		return nil, nil
	}
	id, err := parseID(value)
	return &id, err
}
func optionalIDValue(value *string) (*uint64, error) {
	if value == nil {
		return nil, nil
	}
	return optionalID(*value)
}
func uintValueString(value *uint64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatUint(*value, 10)
}
func uintPtrString(value *uint64) *string {
	if value == nil {
		return nil
	}
	result := strconv.FormatUint(*value, 10)
	return &result
}
func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
func timeValue(value *time.Time) string {
	if value == nil {
		return ""
	}
	return ginext.Time(*value)
}
func timePtrString(value *time.Time) *string {
	if value == nil {
		return nil
	}
	result := ginext.Time(*value)
	return &result
}
func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
func optionalStringMap(value *string, prefix string) *string {
	if value == nil {
		return nil
	}
	result := PublicImageURL(*value, prefix)
	return &result
}
func defaultCategory(value string) string {
	if value == "" {
		return "分类已删除"
	}
	return value
}
func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
func parseNumeric(value string) uint64 { id, _ := strconv.ParseUint(value, 10, 64); return id }
func assertRevision(item model.ArticleDraft, revision int) error {
	if item.Revision != revision {
		return responseConflict(response.CodeDraftRevisionConflict, "草稿已在其他页面修改，请重新加载后重试")
	}
	return nil
}
func assertVersion(current *uint64, expected *string) error {
	if expected == nil {
		if current == nil {
			return nil
		}
		return versionConflict()
	}
	id, err := parseID(*expected)
	if err != nil {
		return err
	}
	if current == nil || *current != id {
		return versionConflict()
	}
	return nil
}
func versionConflict() error {
	return responseConflict(response.CodeArticleVersionConflict, "文章当前版本已更新，请重新加载后再操作")
}
func reviewPending() error {
	return responseConflict(response.CodeReviewPending, "文章已有待审核版本，请先完成审核")
}
func reviewStateConflict() error {
	return responseConflict(response.CodeReviewStateConflict, "该版本已完成审核，请刷新列表")
}
func normalizeReason(value *string) (*string, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}
	result := strings.TrimSpace(*value)
	if len([]rune(result)) > rejectReasonLimit {
		return nil, badRequest("驳回原因不能超过500个字符")
	}
	return &result, nil
}
func submissionResult(item *model.ArticleVersion) map[string]any {
	return map[string]any{"articleId": strconv.FormatUint(item.ArticleID, 10), "versionId": strconv.FormatUint(item.ID, 10), "version": item.Version, "status": item.Status}
}
func publishResult(item *model.ArticleVersion, online bool) map[string]any {
	return map[string]any{"articleId": strconv.FormatUint(item.ArticleID, 10), "versionId": strconv.FormatUint(item.ID, 10), "version": item.Version, "isOnline": online, "status": model.ArticleVersionPublished}
}
func badRequest(message string) error { return response.New(response.CodeBadRequest, message) }
func notFound(message string) error {
	err := response.New(response.CodeNotFound, message)
	err.Status = 404
	return err
}
func responseConflict(code int, message string) error { return response.New(code, message) }
func isDuplicate(err error) bool {
	if err == nil {
		return false
	}
	var mysqlErr *mysqlDriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
func mapDraftUpdateError(err error) error {
	if errors.Is(err, errRevisionMismatch) {
		return responseConflict(response.CodeDraftRevisionConflict, "草稿已在其他页面修改，请重新加载后重试")
	}
	if errors.Is(err, errBlankDraftConflict) {
		return responseConflict(response.CodeConflict, "空白草稿已存在")
	}
	if isDuplicate(err) {
		return responseConflict(response.CodeConflict, "空白草稿已存在")
	}
	return err
}
