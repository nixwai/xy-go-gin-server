package repository

import (
	"context"
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ListArticles 按筛选条件分页返回当前文章投影及总数。
func (r *Repository) ListArticles(ctx context.Context, query dto.ArticleQuery) ([]model.Article, int64, error) {
	if err := query.Validate(); err != nil {
		return nil, 0, err
	}
	var err error
	query.PageQuery, err = query.PageQuery.Normalized()
	if err != nil {
		return nil, 0, err
	}
	db := r.query(ctx).Model(&model.Article{}).Where("current_version_id IS NOT NULL")
	db = applyArticleFilters(db, query)
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.Article
	err = db.Order("published_at DESC").Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error
	return items, total, err
}

// ListPublicArticles 仅返回已上线文章卡片。
func (r *Repository) ListPublicArticles(ctx context.Context, query dto.PageQuery) ([]model.Article, int64, error) {
	var err error
	query, err = query.Normalized()
	if err != nil {
		return nil, 0, err
	}
	db := r.query(ctx).Model(&model.Article{}).Where("current_version_id IS NOT NULL AND is_online = ?", true)
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.Article
	err = db.Select("id", "title", "cover_url", "published_at").Order("published_at DESC").Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error
	return items, total, err
}

// HasCategoryReferences 检查当前文章、草稿和待审核版本是否引用分类。
func (r *Repository) HasCategoryReferences(ctx context.Context, categoryID uint64) (bool, error) {
	var count int64
	if err := r.query(ctx).Model(&model.Article{}).Where("category_id = ? AND current_version_id IS NOT NULL", categoryID).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}
	if err := r.query(ctx).Model(&model.ArticleDraft{}).Where("category_id = ?", categoryID).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}
	err := r.query(ctx).Model(&model.ArticleVersion{}).Where("category_id = ? AND status = ?", categoryID, model.ArticleVersionPending).Count(&count).Error
	return count > 0, err
}

// FindArticle 读取文章，并可在请求时获取行锁。
func (r *Repository) FindArticle(ctx context.Context, id uint64, lock bool) (*model.Article, error) {
	var item model.Article
	db := r.query(ctx)
	if lock {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := db.Where("id = ?", id).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// CreateArticle 插入文章投影。
func (r *Repository) CreateArticle(ctx context.Context, item *model.Article) error {
	return r.query(ctx).Create(item).Error
}

// UpdateArticle 更新文章投影的指定字段。
func (r *Repository) UpdateArticle(ctx context.Context, id uint64, changes map[string]any) error {
	return r.query(ctx).Model(&model.Article{}).Where("id = ?", id).Updates(changes).Error
}

// IncrementReadCount 仅对已上线且拥有当前版本的文章增加阅读计数。
func (r *Repository) IncrementReadCount(ctx context.Context, id uint64) (bool, error) {
	result := r.query(ctx).Model(&model.Article{}).Where("id = ? AND is_online = ? AND current_version_id IS NOT NULL", id, true).UpdateColumn("read_count", gorm.Expr("read_count + ?", 1))
	return result.RowsAffected == 1, result.Error
}
