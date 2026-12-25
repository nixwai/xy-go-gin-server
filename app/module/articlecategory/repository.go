package articlecategory

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// List returns active categories matching the supplied filters.
func (r *Repository) List(ctx context.Context, query CategoryQuery) ([]model.ArticleCategory, int64, error) {
	query, err := query.normalized()
	if err != nil {
		return nil, 0, err
	}
	db := database.Handle(ctx, r.db).Model(&model.ArticleCategory{}).Where("deleted_at IS NULL")
	if query.Name != "" {
		db = db.Where("name LIKE ?", "%"+query.Name+"%")
	}
	if query.CreatedByName != "" {
		db = db.Where("created_by_name LIKE ?", "%"+query.CreatedByName+"%")
	}
	if from, ok := parseTime(query.CreatedFrom); ok {
		db = db.Where("gmt_create >= ?", from)
	}
	if to, ok := parseTime(query.CreatedTo); ok {
		db = db.Where("gmt_create <= ?", to)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.ArticleCategory
	err = db.Order("sort_order ASC").Order("id ASC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error
	return items, total, err
}

// FindByID returns an active category, optionally locked for a write transaction.
func (r *Repository) FindByID(ctx context.Context, id uint64, lock bool) (*model.ArticleCategory, error) {
	var item model.ArticleCategory
	db := database.Handle(ctx, r.db).Where("id = ? AND deleted_at IS NULL", id)
	if lock {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := db.First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindMany returns active categories by id.
func (r *Repository) FindMany(ctx context.Context, ids []uint64) ([]model.ArticleCategory, error) {
	if len(ids) == 0 {
		return []model.ArticleCategory{}, nil
	}
	var items []model.ArticleCategory
	err := database.Handle(ctx, r.db).Where("id IN ? AND deleted_at IS NULL", ids).Find(&items).Error
	return items, err
}

// Create inserts a category.
func (r *Repository) Create(ctx context.Context, item *model.ArticleCategory) error {
	return database.Handle(ctx, r.db).Create(item).Error
}

// Update changes an active category.
func (r *Repository) Update(ctx context.Context, id uint64, changes map[string]any) error {
	return database.Handle(ctx, r.db).Model(&model.ArticleCategory{}).Where("id = ? AND deleted_at IS NULL", id).Updates(changes).Error
}

// SoftDelete marks a category deleted without touching historical snapshots.
func (r *Repository) SoftDelete(ctx context.Context, id uint64) error {
	now := time.Now().UTC()
	return database.Handle(ctx, r.db).Model(&model.ArticleCategory{}).Where("id = ? AND deleted_at IS NULL", id).Update("deleted_at", now).Error
}

// Run executes a category mutation in one transaction.
func (r *Repository) Run(ctx context.Context, work func(context.Context, Store) error) error {
	return database.Transaction(ctx, r.db, func(txctx context.Context) error { return work(txctx, &Repository{db: database.Handle(txctx, r.db)}) })
}

func parseTime(value string) (time.Time, bool) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339Nano, value)
	return t.UTC(), err == nil
}
