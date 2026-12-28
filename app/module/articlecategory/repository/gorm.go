package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/dto"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Repository 使用 GORM 持久化分类。
type Repository struct{ db *gorm.DB }

// NewRepository 创建基于 GORM 的分类仓储。
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

// List 返回符合筛选条件的有效分类。
func (r *Repository) List(ctx context.Context, query dto.CategoryQuery) ([]model.ArticleCategory, int64, error) {
	query, err := query.Normalized()
	if err != nil {
		return nil, 0, err
	}
	db := database.Handle(ctx, r.db).Model(&model.ArticleCategory{}).Where("deleted_at IS NULL")
	db = filterContains(db, "name", query.Name)
	db = filterContains(db, "created_by_name", query.CreatedByName)
	if strings.TrimSpace(query.CreatedFrom) != "" {
		if from, ok, err := parseTime(query.CreatedFrom); err != nil {
			return nil, 0, err
		} else if ok {
			db = db.Where("gmt_create >= ?", from)
		} else {
			db = db.Where("1 = 0")
		}
	}
	if strings.TrimSpace(query.CreatedTo) != "" {
		if to, ok, err := parseTime(query.CreatedTo); err != nil {
			return nil, 0, err
		} else if ok {
			db = db.Where("gmt_create <= ?", to)
		} else {
			db = db.Where("1 = 0")
		}
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.ArticleCategory
	err = db.Order("sort_order ASC").Order("id ASC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error
	return items, total, err
}

func filterContains(db *gorm.DB, column, value string) *gorm.DB {
	if value == "" {
		return db
	}
	return db.Where(fmt.Sprintf("LOCATE(CAST(LOWER(?) AS BINARY), CAST(LOWER(%s) AS BINARY)) > 0", column), value)
}

// FindByID 返回有效分类，并可在写事务中获取行锁。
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

// FindMany 按 ID 返回有效分类。
func (r *Repository) FindMany(ctx context.Context, ids []uint64) ([]model.ArticleCategory, error) {
	if len(ids) == 0 {
		return []model.ArticleCategory{}, nil
	}
	var items []model.ArticleCategory
	err := database.Handle(ctx, r.db).Where("id IN ? AND deleted_at IS NULL", ids).Find(&items).Error
	return items, err
}

// Create 插入分类。
func (r *Repository) Create(ctx context.Context, item *model.ArticleCategory) error {
	return database.Handle(ctx, r.db).Create(item).Error
}

// Update 修改有效分类。
func (r *Repository) Update(ctx context.Context, id uint64, changes map[string]any) error {
	return database.Handle(ctx, r.db).Model(&model.ArticleCategory{}).Where("id = ? AND deleted_at IS NULL", id).Updates(changes).Error
}

// SoftDelete 标记分类已删除，不修改历史文章快照。
func (r *Repository) SoftDelete(ctx context.Context, id uint64) error {
	now := time.Now().UTC()
	return database.Handle(ctx, r.db).Model(&model.ArticleCategory{}).Where("id = ? AND deleted_at IS NULL", id).Update("deleted_at", now).Error
}

// Run 在单个事务中执行分类变更。
func (r *Repository) Run(ctx context.Context, work func(context.Context, Store) error) error {
	return database.Transaction(ctx, r.db, func(txctx context.Context) error { return work(txctx, &Repository{db: database.Handle(txctx, r.db)}) })
}

func parseTime(value string) (time.Time, bool, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, false, nil
	}
	t, ok := ginext.ParseISO8601Lenient(value)
	return t, ok, nil
}
