package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/article/dto"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

// NewRepository creates a GORM article repository.
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) query(ctx context.Context) *gorm.DB { return database.Handle(ctx, r.db) }

// Run executes a multi-record article mutation in one database transaction.
func (r *Repository) Run(ctx context.Context, work func(context.Context, contract.Store) error) error {
	return database.Transaction(ctx, r.db, func(txctx context.Context) error { return work(txctx, &Repository{db: database.Handle(txctx, r.db)}) })
}

// ListArticles returns the current projection for published articles.

func applyArticleFilters(db *gorm.DB, query dto.ArticleQuery) *gorm.DB {
	db = filterContains(db, "title", query.Title)
	if query.CategoryID != "" {
		db = db.Where("category_id = ?", query.CategoryID)
	}
	db = filterContains(db, "created_by_name", query.CreatedByName)
	db = filterContains(db, "published_by_name", query.PublishedByName)
	if query.IsOnline != nil {
		db = db.Where("is_online = ?", *query.IsOnline)
	}
	if strings.TrimSpace(query.PublishedFrom) != "" {
		if from, ok := parseQueryTime(query.PublishedFrom); ok {
			db = db.Where("published_at >= ?", from)
		} else {
			db = db.Where("1 = 0")
		}
	}
	if strings.TrimSpace(query.PublishedTo) != "" {
		if to, ok := parseQueryTime(query.PublishedTo); ok {
			db = db.Where("published_at <= ?", to)
		} else {
			db = db.Where("1 = 0")
		}
	}
	return db
}

func filterContains(db *gorm.DB, column, value string) *gorm.DB {
	if value == "" {
		return db
	}
	return db.Where(fmt.Sprintf("LOCATE(CAST(LOWER(?) AS BINARY), CAST(LOWER(%s) AS BINARY)) > 0", column), value)
}

func parseQueryTime(value string) (time.Time, bool) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, false
	}
	return ginext.ParseISO8601Lenient(value)
}
