package repository

import (
	"context"
	"errors"
	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *Repository) ListDrafts(ctx context.Context, ownerID uint64, query dto.DraftQuery) ([]model.ArticleDraft, int64, error) {
	if err := query.Validate(); err != nil {
		return nil, 0, err
	}
	var err error
	query.PageQuery, err = query.PageQuery.Normalized()
	if err != nil {
		return nil, 0, err
	}
	db := r.query(ctx).Model(&model.ArticleDraft{}).Where("owner_id = ?", ownerID)
	db = filterContains(db, "title", query.Title)
	if query.CategoryID != "" {
		db = db.Where("category_id = ?", query.CategoryID)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.ArticleDraft
	err = db.Select("id", "article_id", "owner_id", "title", "summary", "category_id", "cover_url", "source_version_id", "base_version_id", "revision", "gmt_create", "gmt_modified").Order("gmt_modified DESC").Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error
	return items, total, err
}

// HasCategoryReferences checks current article, draft, and pending-version references.

func (r *Repository) FindDraft(ctx context.Context, id, ownerID uint64, lock bool) (*model.ArticleDraft, error) {
	var item model.ArticleDraft
	db := r.query(ctx)
	if lock {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := db.Where("id = ? AND owner_id = ?", id, ownerID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindArticleDraft finds one draft per owner and article.
func (r *Repository) FindArticleDraft(ctx context.Context, articleID, ownerID uint64) (*model.ArticleDraft, error) {
	var item model.ArticleDraft
	err := r.query(ctx).Where("article_id = ? AND owner_id = ?", articleID, ownerID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindBlankNewDraft finds the unique reusable blank new-article draft.
func (r *Repository) FindBlankNewDraft(ctx context.Context, ownerID uint64) (*model.ArticleDraft, error) {
	var item model.ArticleDraft
	err := r.query(ctx).Where("owner_id = ? AND article_id IS NULL AND title = '' AND summary = '' AND body_html = '' AND category_id IS NULL AND cover_url IS NULL", ownerID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// CreateDraft inserts a private draft.
func (r *Repository) CreateDraft(ctx context.Context, item *model.ArticleDraft) error {
	return r.query(ctx).Create(item).Error
}

// UpdateDraft performs an optimistic revision compare-and-set.
func (r *Repository) UpdateDraft(ctx context.Context, id, ownerID uint64, revision int, changes map[string]any) error {
	result := r.query(ctx).Model(&model.ArticleDraft{}).Where("id = ? AND owner_id = ? AND revision = ?", id, ownerID, revision).Updates(changes)
	if result.Error != nil {
		if database.IsDuplicate(result.Error) {
			return contract.ErrBlankDraftConflict
		}
		return result.Error
	}
	if result.RowsAffected != 1 {
		return contract.ErrRevisionMismatch
	}
	return nil
}

// DeleteDraft physically removes a private draft.
func (r *Repository) DeleteDraft(ctx context.Context, id uint64) error {
	return r.query(ctx).Delete(&model.ArticleDraft{}, id).Error
}
