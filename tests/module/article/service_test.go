package article_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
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
