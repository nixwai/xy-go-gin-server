package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	contentpkg "github.com/nixwai/xy-go-gin-server/app/module/article/content"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// NewService creates the article application service. The read-count worker starts lazily
// on the first successful public GET; direct callers must call Close (or StopReadRecorder)
// when done so that worker exits cleanly.
func NewService(store contract.Store, categories contract.CategoryPort, adminName contract.AdminNameResolver, uploads contract.Uploader) *Service {
	return &Service{store: store, categories: categories, adminName: adminName, uploads: uploads, readRecorder: newReadRecorder(store)}
}

// Service owns article drafts, versions, publication state, and public reads.
type Service struct {
	store        contract.Store
	categories   contract.CategoryPort
	adminName    contract.AdminNameResolver
	uploads      contract.Uploader
	readRecorder *readRecorder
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
func (s *Service) publicDraft(ctx context.Context, item model.ArticleDraft) dto.DraftResponse {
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
	return dto.DraftResponse{DraftSummaryResponse: summary, Summary: item.Summary, CoverURL: optionalStringMap(item.CoverURL, s.imagePrefix()), BodyHTML: contentpkg.PublicHTML(item.BodyHTML, s.imagePrefix()), RejectReason: reject}
}
func (s *Service) draftSummaryResponse(item model.ArticleDraft, name string) dto.DraftSummaryResponse {
	return dto.DraftSummaryResponse{ID: strconv.FormatUint(item.ID, 10), ArticleID: uintPtrString(item.ArticleID), SourceVersionID: uintPtrString(item.SourceVersionID), BaseVersionID: uintPtrString(item.BaseVersionID), Revision: item.Revision, Title: item.Title, CategoryID: uintPtrString(item.CategoryID), CategoryName: optionalString(name), CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
}
func (s *Service) articleSummary(item model.Article, name string) dto.ArticleSummaryResponse {
	return dto.ArticleSummaryResponse{ID: strconv.FormatUint(item.ID, 10), Title: item.Title, CategoryID: strconv.FormatUint(item.CategoryID, 10), CategoryName: defaultCategory(name), CoverURL: contentpkg.PublicImageURL(item.CoverURL, s.imagePrefix()), CurrentVersionID: uintValueString(item.CurrentVersionID), Version: item.Version, IsOnline: item.IsOnline, ReadCount: item.ReadCount, CreatedBy: strconv.FormatUint(item.CreatedBy, 10), CreatedByName: item.CreatedByName, CreatedAt: ginext.Time(item.CreatedAt), PublishedBy: uintValueString(item.PublishedBy), PublishedByName: stringValue(item.PublishedByName), PublishedAt: timeValue(item.PublishedAt), OnlineChangedBy: uintValueString(item.OnlineChangedBy), OnlineChangedByName: stringValue(item.OnlineChangedByName), OnlineChangedAt: timeValue(item.OnlineChangedAt)}
}
func (s *Service) contentResponse(version model.ArticleVersion, item model.Article, name string) dto.ArticleContentResponse {
	return dto.ArticleContentResponse{ArticleID: strconv.FormatUint(version.ArticleID, 10), VersionID: strconv.FormatUint(version.ID, 10), Version: version.Version, Status: version.Status, Title: version.Title, Summary: version.Summary, CategoryID: strconv.FormatUint(version.CategoryID, 10), CategoryName: defaultCategory(name), CoverURL: contentpkg.PublicImageURL(version.CoverURL, s.imagePrefix()), BodyHTML: contentpkg.PublicHTML(version.BodyHTML, s.imagePrefix()), SourceVersionID: uintPtrString(version.SourceVersionID), BaseVersionID: uintPtrString(version.BaseVersionID), SubmittedBy: strconv.FormatUint(version.SubmittedBy, 10), SubmittedByName: version.SubmittedByName, SubmittedAt: ginext.Time(version.SubmittedAt), PublishedBy: uintPtrString(version.PublishedBy), PublishedByName: version.PublishedByName, PublishedAt: timePtrString(version.PublishedAt), RejectedBy: uintPtrString(version.RejectedBy), RejectedByName: version.RejectedByName, RejectedAt: timePtrString(version.RejectedAt), RejectReason: version.RejectReason, IsOnline: item.IsOnline, OnlineChangedBy: uintPtrString(item.OnlineChangedBy), OnlineChangedByName: item.OnlineChangedByName, OnlineChangedAt: timePtrString(item.OnlineChangedAt)}
}
func versionSummary(item model.ArticleVersion) dto.ArticleVersionSummaryResponse {
	return dto.ArticleVersionSummaryResponse{ID: strconv.FormatUint(item.ID, 10), ArticleID: strconv.FormatUint(item.ArticleID, 10), Version: item.Version, Title: item.Title, SourceVersionID: uintPtrString(item.SourceVersionID), Status: item.Status, SubmittedBy: strconv.FormatUint(item.SubmittedBy, 10), SubmittedByName: item.SubmittedByName, SubmittedAt: ginext.Time(item.SubmittedAt), PublishedBy: uintPtrString(item.PublishedBy), PublishedByName: item.PublishedByName, PublishedAt: timePtrString(item.PublishedAt), RejectedBy: uintPtrString(item.RejectedBy), RejectedByName: item.RejectedByName, RejectedAt: timePtrString(item.RejectedAt), RejectReason: item.RejectReason}
}
func makePage[T any](items []T, total int64, pageNumber, pageSize int) dto.Page[T] {
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}
	return dto.Page[T]{Items: items, Total: total, Page: pageNumber, PageSize: pageSize, TotalPages: totalPages, HasNextPage: pageNumber < totalPages, HasPreviousPage: pageNumber > 1 && total > 0}
}
func parseID(value string) (uint64, error) {
	if !dto.ValidID(value) {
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
	result := contentpkg.PublicImageURL(*value, prefix)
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
	if len([]rune(result)) > dto.RejectReasonLimit {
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
	if errors.Is(err, contract.ErrRevisionMismatch) {
		return responseConflict(response.CodeDraftRevisionConflict, "草稿已在其他页面修改，请重新加载后重试")
	}
	if errors.Is(err, contract.ErrBlankDraftConflict) {
		return responseConflict(response.CodeConflict, "空白草稿已存在")
	}
	if isDuplicate(err) {
		return responseConflict(response.CodeConflict, "空白草稿已存在")
	}
	return err
}

// ConfigureReadRecorder sets bounded record limits before the worker starts.
func (s *Service) ConfigureReadRecorder(options ReadRecorderOptions) error {
	if s == nil || s.readRecorder == nil {
		return errors.New("article read recorder is not configured")
	}
	return s.readRecorder.configure(options)
}

// StartReadRecorder starts the recorder worker without starting a duplicate on repeated calls.
func (s *Service) StartReadRecorder(ctx context.Context) {
	if s != nil && s.readRecorder != nil {
		s.readRecorder.start(ctx)
	}
}

// StopReadRecorder cancels the recorder and waits within its configured bound.
func (s *Service) StopReadRecorder() {
	if s != nil && s.readRecorder != nil {
		s.readRecorder.stop()
	}
}

// Close stops the recorder and is safe for direct compatibility callers to call repeatedly.
func (s *Service) Close() error {
	s.StopReadRecorder()
	return nil
}
