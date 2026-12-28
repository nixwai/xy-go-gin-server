package repository

import (
	"context"
	"sort"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
)

// ListArticles 按筛选条件分页返回当前文章投影及总数。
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

// ListPublicArticles 返回已上线文章投影。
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

// HasCategoryReferences 检查当前文章、草稿和待审核版本是否引用分类。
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

// FindArticle 读取文章。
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

// CreateArticle 插入文章。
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

// UpdateArticle 更新文章投影。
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

// IncrementReadCount 增加已上线且存在当前版本文章的阅读计数。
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
