package repository

import (
	"context"
	"sort"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
)

func (r *MemoryRepository) ListArticles(ctx context.Context, q dto.ArticleQuery) ([]model.Article, int64, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	items := make([]model.Article, 0)
	for _, item := range r.articles {
		if item.CurrentVersionID == nil || !matchArticle(item, q) {
			continue
		}
		items = append(items, cloneArticle(item))
	}
	sort.Slice(items, func(i, j int) bool {
		return newer(items[i].PublishedAt, items[j].PublishedAt, items[i].ID, items[j].ID)
	})
	return pageArticles(items, q.Page, q.PageSize)
}

// ListPublicArticles returns online article projections.
func (r *MemoryRepository) ListPublicArticles(ctx context.Context, q dto.PageQuery) ([]model.Article, int64, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	items := make([]model.Article, 0)
	for _, item := range r.articles {
		if item.CurrentVersionID != nil && item.IsOnline {
			items = append(items, cloneArticle(item))
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return newer(items[i].PublishedAt, items[j].PublishedAt, items[i].ID, items[j].ID)
	})
	return pageArticles(items, q.Page, q.PageSize)
}

// ListVersions returns article versions.

func (r *MemoryRepository) HasCategoryReferences(ctx context.Context, id uint64) (bool, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	for _, item := range r.articles {
		if item.CategoryID == id && item.CurrentVersionID != nil {
			return true, nil
		}
	}
	for _, item := range r.drafts {
		if item.CategoryID != nil && *item.CategoryID == id {
			return true, nil
		}
	}
	for _, item := range r.versions {
		if item.Status == model.ArticleVersionPending && item.CategoryID == id {
			return true, nil
		}
	}
	return false, nil
}

// FindArticle reads an article.
func (r *MemoryRepository) FindArticle(ctx context.Context, id uint64, _ bool) (*model.Article, error) {
	unlock := r.lockRead(ctx)
	defer unlock()
	item, ok := r.articles[id]
	if !ok {
		return nil, nil
	}
	copy := cloneArticle(item)
	return &copy, nil
}

// CreateArticle inserts an article.
func (r *MemoryRepository) CreateArticle(ctx context.Context, item *model.Article) error {
	unlock := r.lockWrite(ctx)
	defer unlock()
	if item.ID == 0 {
		item.ID = r.nextArticle
		r.nextArticle++
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	r.articles[item.ID] = cloneArticle(*item)
	return nil
}

// UpdateArticle updates an article projection.
func (r *MemoryRepository) UpdateArticle(ctx context.Context, id uint64, changes map[string]any) error {
	unlock := r.lockWrite(ctx)
	defer unlock()
	item, ok := r.articles[id]
	if !ok {
		return nil
	}
	applyArticleMap(&item, changes)
	r.articles[id] = item
	return nil
}

// IncrementReadCount increments an online article.
func (r *MemoryRepository) IncrementReadCount(ctx context.Context, id uint64) (bool, error) {
	unlock := r.lockWrite(ctx)
	defer unlock()
	item, ok := r.articles[id]
	if !ok || !item.IsOnline || item.CurrentVersionID == nil {
		return false, nil
	}
	item.ReadCount++
	r.articles[id] = item
	return true, nil
}

// FindVersion reads a version belonging to an article.
