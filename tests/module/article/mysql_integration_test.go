package article_test

import (
	"context"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory"
	"github.com/nixwai/xy-go-gin-server/tests/testdb"
)

// TestMySQLInvalidV8DateFiltersReturnEmptyForArticleAndCategory 验证 MySQL 中无效 V8 日期过滤会为文章和分类返回空结果。
func TestMySQLInvalidV8DateFiltersReturnEmptyForArticleAndCategory(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	created := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	versionID := uint64(1)
	if err := db.Create(&model.Article{
		ID: 1, Title: "article", CategoryID: 1, CoverURL: "/images/a.png", CurrentVersionID: &versionID,
		Version: 1, IsOnline: true, CreatedBy: 1, CreatedByName: "admin", CreatedAt: created, PublishedAt: &created,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ArticleCategory{ID: 1, Name: "cat", CreatedBy: 1, CreatedByName: "admin", CreatedAt: created, UpdatedAt: created}).Error; err != nil {
		t.Fatal(err)
	}
	articleRepo := article.NewRepository(db)
	for _, value := range []string{"2025-W01-7", "2025-W01", "2025-01-02T"} {
		items, total, err := articleRepo.ListArticles(ctx, article.ArticleQuery{PageQuery: article.PageQuery{Page: 1, PageSize: 20}, PublishedFrom: value})
		if err != nil || total != 0 || len(items) != 0 {
			t.Fatalf("article publishedFrom=%q items=%d total=%d err=%v", value, len(items), total, err)
		}
		items, total, err = articleRepo.ListArticles(ctx, article.ArticleQuery{PageQuery: article.PageQuery{Page: 1, PageSize: 20}, PublishedTo: value})
		if err != nil || total != 0 || len(items) != 0 {
			t.Fatalf("article publishedTo=%q items=%d total=%d err=%v", value, len(items), total, err)
		}
	}
	items, total, err := articleRepo.ListArticles(ctx, article.ArticleQuery{PageQuery: article.PageQuery{Page: 1, PageSize: 20}, PublishedFrom: "2025-01-01"})
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("valid article date items=%d total=%d err=%v", len(items), total, err)
	}
	items, total, err = articleRepo.ListArticles(ctx, article.ArticleQuery{PageQuery: article.PageQuery{Page: 1, PageSize: 20}, PublishedFrom: "2025-01T03:04:05Z"})
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("year-month article date items=%d total=%d err=%v", len(items), total, err)
	}

	categoryRepo := articlecategory.NewRepository(db)
	for _, value := range []string{"2025-W01-7", "2025-W01", "2025-01-02T"} {
		categoryItems, categoryTotal, categoryErr := categoryRepo.List(ctx, articlecategory.CategoryQuery{Page: 1, PageSize: 20, CreatedFrom: value})
		if categoryErr != nil || categoryTotal != 0 || len(categoryItems) != 0 {
			t.Fatalf("category createdFrom=%q items=%d total=%d err=%v", value, len(categoryItems), categoryTotal, categoryErr)
		}
		categoryItems, categoryTotal, categoryErr = categoryRepo.List(ctx, articlecategory.CategoryQuery{Page: 1, PageSize: 20, CreatedTo: value})
		if categoryErr != nil || categoryTotal != 0 || len(categoryItems) != 0 {
			t.Fatalf("category createdTo=%q items=%d total=%d err=%v", value, len(categoryItems), categoryTotal, categoryErr)
		}
	}
	categoryItems, categoryTotal, categoryErr := categoryRepo.List(ctx, articlecategory.CategoryQuery{Page: 1, PageSize: 20, CreatedFrom: "2025-01-01"})
	if categoryErr != nil || categoryTotal != 1 || len(categoryItems) != 1 {
		t.Fatalf("valid category date items=%d total=%d err=%v", len(categoryItems), categoryTotal, categoryErr)
	}
	categoryItems, categoryTotal, categoryErr = categoryRepo.List(ctx, articlecategory.CategoryQuery{Page: 1, PageSize: 20, CreatedFrom: "2025-01T03:04:05Z"})
	if categoryErr != nil || categoryTotal != 1 || len(categoryItems) != 1 {
		t.Fatalf("year-month category date items=%d total=%d err=%v", len(categoryItems), categoryTotal, categoryErr)
	}
}
