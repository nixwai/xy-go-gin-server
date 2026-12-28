package article_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

type articleUploader struct{}

func (articleUploader) UploadImage(context.Context, article.UploadFile, string, string, bool) (article.UploadImage, error) {
	return article.UploadImage{StorageKey: "images/upload.png", Category: "article", MIMEType: "image/png", Size: 10, Width: 2, Height: 3}, nil
}
func (articleUploader) PublicURL(key string) string {
	return "https://test.local/" + strings.TrimPrefix(key, "/")
}

func newArticleTestService() (*article.Service, *articlecategory.Service, *articlecategory.MemoryRepository) {
	categoryStore := articlecategory.NewMemoryRepository()
	categoryService := articlecategory.NewService(categoryStore, nil, func(context.Context, string) (string, error) { return "admin", nil })
	store := article.NewMemoryRepository()
	service := article.NewService(store, categoryService, func(context.Context, string) (string, error) { return "admin", nil }, articleUploader{})
	return service, categoryService, categoryStore
}

func requiredString(value string) ginext.NullableString {
	return ginext.NullableString{Set: true, Value: &value}
}

func requiredNull() ginext.NullableString { return ginext.NullableString{Set: true} }

func intPtr(value int) *int { return &value }

func assertErrorCode(t *testing.T, err error, code int) {
	t.Helper()
	var public *response.Error
	if !errors.As(err, &public) || public.Code != code {
		t.Fatalf("error = %v, want code %d", err, code)
	}
}

// TestDraftSaveRequiresFieldsAndUsesStableFingerprint 验证保存草稿要求必填字段并使用稳定内容指纹。
func TestDraftSaveRequiresFieldsAndUsesStableFingerprint(t *testing.T) {
	service, categoryService, _ := newArticleTestService()
	ctx := context.Background()
	category, err := categoryService.Create(ctx, "1", articlecategory.CreateRequest{Name: "分类"})
	if err != nil {
		t.Fatal(err)
	}
	draft, err := service.DraftCreate(ctx, "1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.DraftSave(ctx, "1", article.DraftSaveRequest{DraftRevisionRequest: article.DraftRevisionRequest{ID: draft.ID, Revision: intPtr(draft.Revision)}}); err == nil {
		t.Fatal("expected missing draft fields to be rejected")
	} else {
		assertErrorCode(t, err, response.CodeBadRequest)
	}
	title := "文章标题"
	summary := "摘要"
	categoryID := category.ID
	coverURL := "https://test.local/images/cover.png"
	bodyHTML := `<p>正文</p><img src="https://test.local/images/body.png">`
	saved, err := service.DraftSave(ctx, "1", article.DraftSaveRequest{
		DraftRevisionRequest: article.DraftRevisionRequest{ID: draft.ID, Revision: intPtr(draft.Revision)},
		Title:                requiredString(title),
		Summary:              requiredString(summary),
		CategoryID:           requiredString(categoryID),
		CoverURL:             requiredString(coverURL),
		BodyHTML:             requiredString(bodyHTML),
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Revision != 2 || saved.CategoryID == nil || *saved.CategoryID != categoryID {
		t.Fatalf("unexpected saved draft: %+v", saved)
	}
	if !strings.Contains(saved.BodyHTML, `src="https://test.local/images/body.png"`) {
		t.Fatalf("response did not map stored image URL: %s", saved.BodyHTML)
	}
	unchanged, err := service.DraftSave(ctx, "1", article.DraftSaveRequest{
		DraftRevisionRequest: article.DraftRevisionRequest{ID: draft.ID, Revision: intPtr(saved.Revision)},
		Title:                requiredString(title),
		Summary:              requiredString(summary),
		CategoryID:           requiredString(categoryID),
		CoverURL:             requiredString(coverURL),
		BodyHTML:             requiredString(bodyHTML),
	})
	if err != nil {
		t.Fatal(err)
	}
	if unchanged.Revision != saved.Revision {
		t.Fatalf("unchanged content advanced revision: %d -> %d", saved.Revision, unchanged.Revision)
	}
	changedTitle := "新标题"
	changed, err := service.DraftSave(ctx, "1", article.DraftSaveRequest{
		DraftRevisionRequest: article.DraftRevisionRequest{ID: draft.ID, Revision: intPtr(saved.Revision)},
		Title:                requiredString(changedTitle),
		Summary:              requiredString(summary),
		CategoryID:           requiredString(categoryID),
		CoverURL:             requiredString(coverURL),
		BodyHTML:             requiredString(bodyHTML),
	})
	if err != nil {
		t.Fatal(err)
	}
	if changed.Revision != saved.Revision+1 {
		t.Fatalf("changed content did not advance revision: %d -> %d", saved.Revision, changed.Revision)
	}
	list, err := service.DraftList(ctx, "1", article.DraftQuery{PageQuery: article.PageQuery{Page: 1, PageSize: 20}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(list.Items[0])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "bodyHtml") || strings.Contains(string(raw), "summary") || strings.Contains(string(raw), "rejectReason") {
		t.Fatalf("draft summary exposed full content: %s", raw)
	}
}

// TestArticleReviewFlowAndDeletedCategoryDraftOpen 验证文章审核流程及已删除分类下的草稿打开。
func TestArticleReviewFlowAndDeletedCategoryDraftOpen(t *testing.T) {
	service, categoryService, categoryStore := newArticleTestService()
	ctx := context.Background()
	category, err := categoryService.Create(ctx, "1", articlecategory.CreateRequest{Name: "分类"})
	if err != nil {
		t.Fatal(err)
	}
	draft, err := service.DraftCreate(ctx, "1")
	if err != nil {
		t.Fatal(err)
	}
	title := "待审核文章"
	summary := "摘要"
	coverURL := "https://test.local/images/cover.png"
	bodyHTML := `<p>正文</p>`
	saved, err := service.DraftSave(ctx, "1", article.DraftSaveRequest{
		DraftRevisionRequest: article.DraftRevisionRequest{ID: draft.ID, Revision: intPtr(draft.Revision)},
		Title:                requiredString(title),
		Summary:              requiredString(summary),
		CategoryID:           requiredString(category.ID),
		CoverURL:             requiredString(coverURL),
		BodyHTML:             requiredString(bodyHTML),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Submit(ctx, "1", article.ReviewSubmitRequest{DraftRevisionRequest: article.DraftRevisionRequest{ID: saved.ID, Revision: intPtr(saved.Revision)}}); err == nil {
		t.Fatal("expected missing expectedCurrentVersionId to be rejected")
	} else {
		assertErrorCode(t, err, response.CodeBadRequest)
	}
	submitted, err := service.Submit(ctx, "1", article.ReviewSubmitRequest{DraftRevisionRequest: article.DraftRevisionRequest{ID: saved.ID, Revision: intPtr(saved.Revision)}, ExpectedCurrentVersionID: requiredNull()})
	if err != nil {
		t.Fatal(err)
	}
	articleID := submitted["articleId"].(string)
	versionID := submitted["versionId"].(string)
	reviews, err := service.ReviewList(ctx, article.ReviewQuery{DraftQuery: article.DraftQuery{PageQuery: article.PageQuery{Page: 1, PageSize: 20}}})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(reviews.Items[0])
	if strings.Contains(string(raw), `"id"`) {
		t.Fatalf("review list leaked id field: %s", raw)
	}
	detail, err := service.ReviewDetail(ctx, versionID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.CurrentVersionID != nil || detail.CurrentVersion != 0 || !detail.IsNewArticle {
		t.Fatalf("unexpected new article review detail: %+v", detail)
	}
	if _, err := service.Publish(ctx, "2", article.ReviewActionRequest{VersionID: versionID}); err == nil {
		t.Fatal("expected missing expectedCurrentVersionId on publish to be rejected")
	} else {
		assertErrorCode(t, err, response.CodeBadRequest)
	}
	published, err := service.Publish(ctx, "2", article.ReviewActionRequest{VersionID: versionID, ExpectedCurrentVersionID: requiredNull()})
	if err != nil {
		t.Fatal(err)
	}
	if published["status"] != "published" || published["isOnline"] != true {
		t.Fatalf("unexpected publish result: %+v", published)
	}
	categoryID, _ := strconv.ParseUint(category.ID, 10, 64)
	if err := categoryStore.SoftDelete(ctx, categoryID); err != nil {
		t.Fatal(err)
	}
	opened, err := service.DraftOpen(ctx, "1", article.DraftOpenRequest{ArticleID: articleID})
	if err != nil {
		t.Fatal(err)
	}
	if opened.Draft.CategoryID != nil || opened.Draft.CategoryName != nil {
		t.Fatalf("deleted category should become null in opened draft: %+v", opened.Draft)
	}
}

// TestEmptyArticlePageMetadata 验证空文章分页的元数据。
func TestEmptyArticlePageMetadata(t *testing.T) {
	service, _, _ := newArticleTestService()
	page, err := service.PublicList(context.Background(), article.PageQuery{Page: 2, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if page.TotalPages != 0 || page.HasNextPage || page.HasPreviousPage {
		t.Fatalf("unexpected empty page metadata: %+v", page)
	}
	if _, err := service.PublicList(context.Background(), article.PageQuery{Page: -1, PageSize: 20}); err == nil {
		t.Fatal("expected invalid page to fail")
	}
}

var _ = upload.DefaultOptions

// TestInvalidV8DateFiltersReturnEmptyForArticleAndCategory 验证无效 V8 日期过滤为文章和分类返回空列表。
func TestInvalidV8DateFiltersReturnEmptyForArticleAndCategory(t *testing.T) {
	ctx := context.Background()
	versionID := uint64(1)
	publishedAt := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	articleStore := article.NewMemoryRepository()
	if err := articleStore.CreateArticle(ctx, &model.Article{
		ID: 1, Title: "article", CategoryID: 1, CoverURL: "/images/a.png", CurrentVersionID: &versionID,
		Version: 1, IsOnline: true, CreatedBy: 1, CreatedByName: "admin", CreatedAt: publishedAt, PublishedAt: &publishedAt,
	}); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"2025-W01-7", "2025-W01", "2025-01-02T"} {
		items, total, err := articleStore.ListArticles(ctx, article.ArticleQuery{PageQuery: article.PageQuery{Page: 1, PageSize: 20}, PublishedFrom: value})
		if err != nil || total != 0 || len(items) != 0 {
			t.Fatalf("article publishedFrom=%q items=%d total=%d err=%v", value, len(items), total, err)
		}
	}
	items, total, err := articleStore.ListArticles(ctx, article.ArticleQuery{PageQuery: article.PageQuery{Page: 1, PageSize: 20}, PublishedFrom: "2025-01-01"})
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("valid article date items=%d total=%d err=%v", len(items), total, err)
	}

	categoryStore := articlecategory.NewMemoryRepository()
	if err := categoryStore.Create(ctx, &model.ArticleCategory{ID: 1, Name: "cat", CreatedBy: 1, CreatedByName: "admin", CreatedAt: publishedAt}); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"2025-W01-7", "2025-W01", "2025-01-02T"} {
		items, total, err := categoryStore.List(ctx, articlecategory.CategoryQuery{CreatedFrom: value, Page: 1, PageSize: 20})
		if err != nil || total != 0 || len(items) != 0 {
			t.Fatalf("category createdFrom=%q items=%d total=%d err=%v", value, len(items), total, err)
		}
	}
	categoryItems, categoryTotal, categoryErr := categoryStore.List(ctx, articlecategory.CategoryQuery{CreatedFrom: "2025-01-01", Page: 1, PageSize: 20})
	if categoryErr != nil || categoryTotal != 1 || len(categoryItems) != 1 {
		t.Fatalf("valid category date items=%d total=%d err=%v", len(categoryItems), categoryTotal, categoryErr)
	}
}

// TestYearMonthDateTimeFiltersHitArticleCategoryAndAuditRows 验证年月日期时间过滤可命中文章、分类和审计记录。
func TestYearMonthDateTimeFiltersHitArticleCategoryAndAuditRows(t *testing.T) {
	ctx := context.Background()
	created := time.Date(2025, 1, 1, 3, 4, 5, 0, time.UTC)
	versionID := uint64(1)
	articleStore := article.NewMemoryRepository()
	if err := articleStore.CreateArticle(ctx, &model.Article{
		ID: 1, Title: "article", CategoryID: 1, CoverURL: "/images/a.png", CurrentVersionID: &versionID,
		Version: 1, IsOnline: true, CreatedBy: 1, CreatedByName: "admin", CreatedAt: created, PublishedAt: &created,
	}); err != nil {
		t.Fatal(err)
	}
	items, total, err := articleStore.ListArticles(ctx, article.ArticleQuery{
		PageQuery: article.PageQuery{Page: 1, PageSize: 20}, PublishedFrom: "2025-01T03:04:05Z",
	})
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("article year-month date items=%d total=%d err=%v", len(items), total, err)
	}
	categoryStore := articlecategory.NewMemoryRepository()
	if err := categoryStore.Create(ctx, &model.ArticleCategory{
		ID: 1, Name: "cat", CreatedBy: 1, CreatedByName: "admin", CreatedAt: created,
	}); err != nil {
		t.Fatal(err)
	}
	categoryItems, categoryTotal, err := categoryStore.List(ctx, articlecategory.CategoryQuery{
		CreatedFrom: "2025-01T03:04:05Z", Page: 1, PageSize: 20,
	})
	if err != nil || categoryTotal != 1 || len(categoryItems) != 1 {
		t.Fatalf("category year-month date items=%d total=%d err=%v", len(categoryItems), categoryTotal, err)
	}
}

// TestArticleListAndDraftLengthRulesFollowNestBoundaries 验证文章、草稿和审核列表接受 StringLength 为 40 的标题，文章查询拒绝 StringLength 为 41 的标题；分类列表接受 StringLength 为 128 的名称而创建按 128 码点上限拒绝；草稿封面 URL 接受 StringLength 2048，正文超过 UTF-8 字节 1 MiB 被拒绝。
func TestArticleListAndDraftLengthRulesFollowNestBoundaries(t *testing.T) {
	service, categoryService, _ := newArticleTestService()
	ctx := context.Background()
	heart := "\u2764\uFE0F"
	validTitle := strings.Repeat("a", 39) + heart
	for _, title := range []string{validTitle, strings.Repeat("a", 39) + "\U0001F600", strings.Repeat("a", 38) + "e\u0301"} {
		if _, err := service.List(ctx, article.ArticleQuery{PageQuery: article.PageQuery{Page: 1, PageSize: 20}, Title: title}); err != nil {
			t.Fatalf("article list title %q rejected by secondary check: %v", title, err)
		}
		if _, err := service.DraftList(ctx, "1", article.DraftQuery{PageQuery: article.PageQuery{Page: 1, PageSize: 20}, Title: title}); err != nil {
			t.Fatalf("draft list title %q rejected by secondary check: %v", title, err)
		}
		if _, err := service.ReviewList(ctx, article.ReviewQuery{DraftQuery: article.DraftQuery{PageQuery: article.PageQuery{Page: 1, PageSize: 20}, Title: title}}); err != nil {
			t.Fatalf("review list title %q rejected by secondary check: %v", title, err)
		}
	}
	overTitle := strings.Repeat("a", 40) + heart
	if err := (article.ArticleQuery{Title: overTitle}).Validate(); err == nil {
		t.Fatal("article list accepted title over validator.js max length")
	}

	name := strings.Repeat("a", 127) + heart
	if _, err := categoryService.List(ctx, articlecategory.CategoryQuery{Page: 1, PageSize: 20, Name: name}); err != nil {
		t.Fatalf("category list name rejected by secondary check: %v", err)
	}
	if _, err := categoryService.Create(ctx, "1", articlecategory.CreateRequest{Name: name}); err == nil {
		t.Fatal("category create accepted code-point length over Nest business limit")
	}

	prefix := "https://test.local/images/"
	remaining := 2048 - ginext.StringLength(prefix) - ginext.StringLength(heart) - 4
	coverURL := prefix + strings.Repeat("a", remaining) + heart + ".png"
	request := article.DraftSaveRequest{
		DraftRevisionRequest: article.DraftRevisionRequest{ID: "1", Revision: intPtr(1)},
		Title:                requiredString("title"),
		Summary:              requiredString("summary"),
		CategoryID:           requiredNull(),
		CoverURL:             requiredString(coverURL),
		BodyHTML:             requiredString("<p>x</p>"),
	}
	if ginext.StringLength(coverURL) != 2048 {
		t.Fatalf("cover fixture StringLength=%d, want 2048", ginext.StringLength(coverURL))
	}
	if err := request.Validate(); err != nil {
		t.Fatalf("draft cover URL at validator.js boundary rejected: %v", err)
	}
	request.CoverURL = requiredNull()
	request.BodyHTML = requiredString(strings.Repeat("a", (1<<20)-2) + "\u00e9\u00e9")
	if err := request.Validate(); err == nil {
		t.Fatal("draft body accepted UTF-8 byte length over 1 MiB")
	}
}

type readCountStore struct {
	*article.MemoryRepository
	mu       sync.Mutex
	calls    []uint64
	contexts []context.Context
	active   int32
	max      int32
	behavior func(context.Context, uint64) (bool, error)
}

func (s *readCountStore) IncrementReadCount(ctx context.Context, id uint64) (bool, error) {
	active := atomic.AddInt32(&s.active, 1)
	defer atomic.AddInt32(&s.active, -1)
	for {
		maximum := atomic.LoadInt32(&s.max)
		if active <= maximum || atomic.CompareAndSwapInt32(&s.max, maximum, active) {
			break
		}
	}
	s.mu.Lock()
	s.calls = append(s.calls, id)
	s.contexts = append(s.contexts, ctx)
	s.mu.Unlock()
	if s.behavior != nil {
		return s.behavior(ctx, id)
	}
	return s.MemoryRepository.IncrementReadCount(ctx, id)
}

func (s *readCountStore) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

func (s *readCountStore) callContexts() []context.Context {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]context.Context(nil), s.contexts...)
}

func (s *readCountStore) maxActive() int32   { return atomic.LoadInt32(&s.max) }
func (s *readCountStore) activeCount() int32 { return atomic.LoadInt32(&s.active) }

func seedReadCountArticle(t *testing.T, repo *article.MemoryRepository) {
	t.Helper()
	ctx := context.Background()
	versionID := uint64(1)
	if err := repo.CreateArticle(ctx, &model.Article{
		ID: 1, Title: "article", CategoryID: 1, CoverURL: "/images/a.png", CurrentVersionID: &versionID,
		Version: 1, IsOnline: true, CreatedBy: 1, CreatedByName: "admin",
	}); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateVersion(ctx, &model.ArticleVersion{
		ID: 1, ArticleID: 1, Version: 1, Title: "article", Summary: "summary", CategoryID: 1,
		BodyHTML: "<p>body</p>", Status: model.ArticleVersionPublished, SubmittedBy: 1, SubmittedByName: "admin",
	}); err != nil {
		t.Fatal(err)
	}
}

func readRecorderRouter(svc *article.Service) http.Handler {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	api := engine.Group("/api")
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: "1", Role: middleware.Admin, IsRoot: true}, nil
		},
		func(context.Context, string, string) (bool, error) { return true, nil },
	)
	article.RegisterRoutes(api, article.NewHandler(svc, nil), guard)
	return middleware.HeadGET(engine)
}

func waitForCondition(t *testing.T, timeout time.Duration, condition func() bool, message string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal(message)
}

// TestPublicDetailReadRecordingIsAsyncAndHeadIsZeroWrite 验证公开详情异步记录阅读，HEAD 请求不产生写入。
func TestPublicDetailReadRecordingIsAsyncAndHeadIsZeroWrite(t *testing.T) {
	repo := article.NewMemoryRepository()
	seedReadCountArticle(t, repo)
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	completed := make(chan struct{}, 1)
	store := &readCountStore{MemoryRepository: repo, behavior: func(ctx context.Context, id uint64) (bool, error) {
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
		ok, err := repo.IncrementReadCount(ctx, id)
		completed <- struct{}{}
		return ok, err
	}}
	service := article.NewService(store, nil, nil, articleUploader{})
	if err := service.ConfigureReadRecorder(article.ReadRecorderOptions{Workers: 1, QueueCapacity: 1, Timeout: time.Second, StopTimeout: time.Second}); err != nil {
		t.Fatal(err)
	}
	defer service.Close()
	handler := readRecorderRouter(service)

	getDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/article/public/detail?id=1", nil))
		getDone <- rec
	}()
	var getRec *httptest.ResponseRecorder
	select {
	case getRec = <-getDone:
	case <-time.After(500 * time.Millisecond):
		close(release)
		t.Fatal("GET waited for the read counter")
	}
	if getRec.Code != http.StatusOK || !strings.Contains(getRec.Body.String(), `"code":0`) {
		t.Fatalf("GET status=%d body=%s", getRec.Code, getRec.Body.String())
	}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("background read counter was not invoked")
	}
	if store.callCount() != 1 {
		t.Fatalf("read counter calls=%d, want 1", store.callCount())
	}

	headDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/api/article/public/detail?id=1", nil))
		headDone <- rec
	}()
	select {
	case headRec := <-headDone:
		if headRec.Code != http.StatusOK || headRec.Body.Len() != 0 || headRec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("HEAD status=%d bodyLen=%d cache=%q", headRec.Code, headRec.Body.Len(), headRec.Header().Get("Cache-Control"))
		}
	case <-time.After(500 * time.Millisecond):
		close(release)
		t.Fatal("HEAD waited for the read counter")
	}
	if store.callCount() != 1 {
		t.Fatalf("HEAD changed read counter calls=%d", store.callCount())
	}
	close(release)
	select {
	case <-completed:
	case <-time.After(time.Second):
		t.Fatal("background read counter did not complete")
	}
	time.Sleep(50 * time.Millisecond)
	if store.callCount() != 1 {
		t.Fatalf("HEAD enqueued a second read count: calls=%d", store.callCount())
	}
	found, err := repo.FindArticle(context.Background(), 1, false)
	if err != nil || found == nil || found.ReadCount != 1 {
		t.Fatalf("read count=%+v err=%v", found, err)
	}
}

// TestPublicDetailReadRecorderIgnoresRequestCancellation 验证公开详情阅读计数不受请求取消影响。
func TestPublicDetailReadRecorderIgnoresRequestCancellation(t *testing.T) {
	repo := article.NewMemoryRepository()
	seedReadCountArticle(t, repo)
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	store := &readCountStore{MemoryRepository: repo, behavior: func(ctx context.Context, id uint64) (bool, error) {
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
		return repo.IncrementReadCount(ctx, id)
	}}
	service := article.NewService(store, nil, nil, articleUploader{})
	if err := service.ConfigureReadRecorder(article.ReadRecorderOptions{Workers: 1, QueueCapacity: 1, Timeout: time.Second, StopTimeout: time.Second}); err != nil {
		t.Fatal(err)
	}
	defer service.Close()
	type requestKey struct{}
	requestCtx, cancel := context.WithCancel(context.WithValue(context.Background(), requestKey{}, "request-only"))
	done := make(chan error, 1)
	go func() {
		_, err := service.PublicDetail(requestCtx, "1", true)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(500 * time.Millisecond):
		close(release)
		t.Fatal("compat PublicDetail blocked on read recording")
	}
	cancel()
	select {
	case <-entered:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("compat PublicDetail did not start recorder")
	}
	contexts := store.callContexts()
	if len(contexts) != 1 || contexts[0].Value(requestKey{}) != nil {
		t.Fatalf("recorder captured the request context: %#v", contexts)
	}
	if _, ok := contexts[0].Deadline(); !ok {
		t.Fatal("recorder context has no independent timeout")
	}
	close(release)
	waitForCondition(t, time.Second, func() bool {
		item, err := repo.FindArticle(context.Background(), 1, false)
		return err == nil && item != nil && item.ReadCount == 1
	}, "cancelled request did not still record the read")
}

type lockedLogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedLogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}
func (b *lockedLogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func captureSlog(t *testing.T) *lockedLogBuffer {
	t.Helper()
	buffer := &lockedLogBuffer{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buffer, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return buffer
}

// TestPublicDetailReadRecorderLogsTimeoutAndErrorsSafely 验证阅读计数超时与错误会安全记录日志。
func TestPublicDetailReadRecorderLogsTimeoutAndErrorsSafely(t *testing.T) {
	logs := captureSlog(t)
	t.Run("timeout", func(t *testing.T) {
		repo := article.NewMemoryRepository()
		seedReadCountArticle(t, repo)
		store := &readCountStore{MemoryRepository: repo, behavior: func(ctx context.Context, _ uint64) (bool, error) {
			<-ctx.Done()
			return false, ctx.Err()
		}}
		service := article.NewService(store, nil, nil, articleUploader{})
		if err := service.ConfigureReadRecorder(article.ReadRecorderOptions{Workers: 1, QueueCapacity: 1, Timeout: 25 * time.Millisecond, StopTimeout: 250 * time.Millisecond}); err != nil {
			t.Fatal(err)
		}
		defer service.Close()
		if _, err := service.PublicDetail(context.Background(), "1", true); err != nil {
			t.Fatal(err)
		}
		waitForCondition(t, time.Second, func() bool { return strings.Contains(logs.String(), "reason=timeout") }, "timeout was not logged")
		text := logs.String()
		for _, secret := range []string{"<p>body</p>", "summary"} {
			if strings.Contains(text, secret) {
				t.Fatalf("timeout log leaked content %q: %s", secret, text)
			}
		}
	})
	t.Run("error", func(t *testing.T) {
		repo := article.NewMemoryRepository()
		seedReadCountArticle(t, repo)
		store := &readCountStore{MemoryRepository: repo, behavior: func(context.Context, uint64) (bool, error) {
			return false, errors.New("database-secret-token")
		}}
		service := article.NewService(store, nil, nil, articleUploader{})
		if err := service.ConfigureReadRecorder(article.ReadRecorderOptions{Workers: 1, QueueCapacity: 1, Timeout: time.Second, StopTimeout: 250 * time.Millisecond}); err != nil {
			t.Fatal(err)
		}
		defer service.Close()
		if _, err := service.PublicDetail(context.Background(), "1", true); err != nil {
			t.Fatal(err)
		}
		waitForCondition(t, time.Second, func() bool { return strings.Contains(logs.String(), "reason=error") }, "recorder error was not logged")
		text := logs.String()
		for _, expected := range []string{"operation=article_read_count", "article_id=1", "error_type=*errors.errorString"} {
			if !strings.Contains(text, expected) {
				t.Fatalf("recorder log missing %q: %s", expected, text)
			}
		}
		if strings.Contains(text, "database-secret-token") {
			t.Fatalf("recorder log leaked raw error: %s", text)
		}
	})
}

// TestPublicDetailReadRecorderLimitsConcurrency 验证阅读计数任务限制并发度。
func TestPublicDetailReadRecorderLimitsConcurrency(t *testing.T) {
	repo := article.NewMemoryRepository()
	seedReadCountArticle(t, repo)
	release := make(chan struct{})
	store := &readCountStore{MemoryRepository: repo, behavior: func(ctx context.Context, id uint64) (bool, error) {
		<-release
		return repo.IncrementReadCount(ctx, id)
	}}
	service := article.NewService(store, nil, nil, articleUploader{})
	if err := service.ConfigureReadRecorder(article.ReadRecorderOptions{Workers: 2, QueueCapacity: 8, Timeout: 2 * time.Second, StopTimeout: time.Second}); err != nil {
		t.Fatal(err)
	}
	defer service.Close()
	for i := 0; i < 6; i++ {
		if _, err := service.PublicDetail(context.Background(), "1", true); err != nil {
			t.Fatal(err)
		}
	}
	waitForCondition(t, time.Second, func() bool { return store.activeCount() == 2 }, "two worker slots were not filled")
	time.Sleep(50 * time.Millisecond)
	if store.maxActive() > 2 {
		t.Fatalf("max concurrent recorders=%d, want <=2", store.maxActive())
	}
	close(release)
	waitForCondition(t, time.Second, func() bool { return store.callCount() == 6 && store.activeCount() == 0 }, "queued reads were not drained")
	if store.maxActive() != 2 {
		t.Fatalf("max concurrent recorders=%d, want 2", store.maxActive())
	}
}

// TestPublicDetailReadRecorderDropsQueueAndStopsBounded 验证阅读计数队列满时会丢弃任务且有界停止。
func TestPublicDetailReadRecorderDropsQueueAndStopsBounded(t *testing.T) {
	logs := captureSlog(t)
	repo := article.NewMemoryRepository()
	seedReadCountArticle(t, repo)
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	store := &readCountStore{MemoryRepository: repo, behavior: func(ctx context.Context, id uint64) (bool, error) {
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
		return repo.IncrementReadCount(ctx, id)
	}}
	service := article.NewService(store, nil, nil, articleUploader{})
	if err := service.ConfigureReadRecorder(article.ReadRecorderOptions{Workers: 1, QueueCapacity: 1, Timeout: time.Second, StopTimeout: 500 * time.Millisecond, DropLogInterval: time.Hour}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	service.StartReadRecorder(ctx)
	service.StartReadRecorder(ctx)
	if _, err := service.PublicDetail(context.Background(), "1", true); err != nil {
		t.Fatal(err)
	}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("first recorder job did not start")
	}
	for i := 0; i < 3; i++ {
		if _, err := service.PublicDetail(context.Background(), "1", true); err != nil {
			t.Fatal(err)
		}
	}
	waitForCondition(t, time.Second, func() bool { return strings.Contains(logs.String(), "reason=queue_full") }, "queue saturation was not logged")
	close(release)
	waitForCondition(t, time.Second, func() bool { return store.callCount() == 2 }, "accepted jobs did not complete")
	service.StopReadRecorder()
	service.StopReadRecorder()
	if err := service.Close(); err != nil {
		t.Fatal(err)
	}
	before := store.callCount()
	if _, err := service.PublicDetail(context.Background(), "1", true); err != nil {
		t.Fatal(err)
	}
	service.StartReadRecorder(ctx)
	if _, err := service.PublicDetail(context.Background(), "1", true); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if store.callCount() != before {
		t.Fatalf("stopped recorder accepted new work: calls=%d want=%d", store.callCount(), before)
	}
}

// TestArticleModuleStartStopIsIdempotent 验证文章模块 Start/Stop 重复调用保持幂等。
func TestArticleModuleStartStopIsIdempotent(t *testing.T) {
	module := article.NewModule(article.Dependencies{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	module.Start(ctx)
	module.Start(ctx)
	module.Stop()
	module.Stop()
	if err := module.Service.Close(); err != nil {
		t.Fatal(err)
	}
}
