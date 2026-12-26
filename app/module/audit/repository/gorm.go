package repository

import (
	"context"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/dto"
	"gorm.io/gorm"
)

type GormRepository struct{ db *gorm.DB }

// NewGormRepository creates a GORM-backed audit repository.
func NewGormRepository(db *gorm.DB) *GormRepository { return &GormRepository{db: db} }

func (r *GormRepository) Create(ctx context.Context, item *model.AuditLog) error {
	return database.Handle(ctx, r.db).Create(item).Error
}

func (r *GormRepository) List(ctx context.Context, query dto.ListQuery, position *Cursor) ([]model.AuditLog, error) {
	db := database.Handle(ctx, r.db).Model(&model.AuditLog{}).Order("gmt_create DESC").Order("id DESC").Limit(query.Limit + 1)
	if position != nil {
		switch {
		case position.ID == nil || position.ID.Sign() == 0:
			db = db.Where("gmt_create < ?", position.CreatedAt)
		case position.ID.IsUint64():
			db = db.Where("(gmt_create < ? OR (gmt_create = ? AND id < ?))", position.CreatedAt, position.CreatedAt, position.ID.Uint64())
		default:
			// A cursor id larger than any MySQL BIGINT UNSIGNED matches every row at the same timestamp.
			db = db.Where("gmt_create <= ?", position.CreatedAt)
		}
	}
	if value := strings.TrimSpace(query.ActorAdminID); value != "" {
		db = db.Where("CAST(actor_admin_id AS CHAR) LIKE ?", "%"+value+"%")
	}
	if value := strings.TrimSpace(query.TargetID); value != "" {
		db = db.Where("target_id LIKE ?", "%"+value+"%")
	}
	if query.Action != "" {
		db = db.Where("action = ?", query.Action)
	}
	if query.ResourceType != "" {
		db = db.Where("resource_type = ?", query.ResourceType)
	}
	if query.Succeeded != nil {
		db = db.Where("succeeded = ?", *query.Succeeded)
	}
	if query.CreatedFrom != "" {
		if value, ok := ginext.ParseISO8601Lenient(query.CreatedFrom); ok {
			db = db.Where("gmt_create >= ?", value)
		} else {
			db = db.Where("1 = 0")
		}
	}
	if query.CreatedTo != "" {
		if value, ok := ginext.ParseISO8601Lenient(query.CreatedTo); ok {
			db = db.Where("gmt_create <= ?", value)
		} else {
			db = db.Where("1 = 0")
		}
	}
	var items []model.AuditLog
	if err := db.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
