package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
)

// GormImageStore persists asset images with GORM.
type GormImageStore struct{ db *gorm.DB }

// NewGormImageStore constructs an image store.
func NewGormImageStore(db *gorm.DB) *GormImageStore { return &GormImageStore{db: db} }

// List returns direct active images and pagination total.
func (r *GormImageStore) List(ctx context.Context, folderID uint64, page, pageSize int) ([]model.AssetImage, int64, error) {
	query := withContext(ctx, r.db).Model(&model.AssetImage{}).Where("folder_id = ? AND deleted_at IS NULL", folderID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.AssetImage
	err := query.Order("gmt_create DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

// Search returns active images whose original name matches the keyword.
func (r *GormImageStore) Search(ctx context.Context, folderIDs []uint64, keyword string, page, pageSize int) ([]model.AssetImage, int64, error) {
	if len(folderIDs) == 0 {
		return []model.AssetImage{}, 0, nil
	}
	query := withContext(ctx, r.db).Model(&model.AssetImage{}).Where("folder_id IN ? AND deleted_at IS NULL", folderIDs).Where("LOWER(original_name) LIKE ?", "%"+strings.ToLower(keyword)+"%")
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.AssetImage
	err := query.Order("gmt_create DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

// FindByID returns one active image or nil when it does not exist.
func (r *GormImageStore) FindByID(ctx context.Context, id uint64) (*model.AssetImage, error) {
	var item model.AssetImage
	err := withContext(ctx, r.db).Where("id = ? AND deleted_at IS NULL", id).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindByName returns an active image with the same original name in one folder.
func (r *GormImageStore) FindByName(ctx context.Context, folderID uint64, name string, excludeID *uint64) (*model.AssetImage, error) {
	query := withContext(ctx, r.db).Where("folder_id = ? AND original_name = ? AND deleted_at IS NULL", folderID, name)
	if excludeID != nil {
		query = query.Where("id <> ?", *excludeID)
	}
	var item model.AssetImage
	err := query.First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// Create inserts one image metadata record.
func (r *GormImageStore) Create(ctx context.Context, item *model.AssetImage) error {
	return withContext(ctx, r.db).Create(item).Error
}

// UpdateName changes one active image name.
func (r *GormImageStore) UpdateName(ctx context.Context, id uint64, name string) error {
	return withContext(ctx, r.db).Model(&model.AssetImage{}).Where("id = ? AND deleted_at IS NULL", id).Update("original_name", name).Error
}

// SoftDelete marks one active image deleted.
func (r *GormImageStore) SoftDelete(ctx context.Context, id uint64, deletedAt time.Time) error {
	return withContext(ctx, r.db).Model(&model.AssetImage{}).Where("id = ? AND deleted_at IS NULL", id).Update("deleted_at", deletedAt).Error
}

// Move changes the active image folder and owner.
func (r *GormImageStore) Move(ctx context.Context, id, folderID, ownerID uint64) error {
	return withContext(ctx, r.db).Model(&model.AssetImage{}).Where("id = ? AND deleted_at IS NULL", id).Updates(map[string]any{"folder_id": folderID, "owner_admin_id": ownerID}).Error
}

// SoftDeleteByFolderID marks all direct active images in one folder deleted.
func (r *GormImageStore) SoftDeleteByFolderID(ctx context.Context, folderID uint64, deletedAt time.Time) error {
	return withContext(ctx, r.db).Model(&model.AssetImage{}).Where("folder_id = ? AND deleted_at IS NULL", folderID).Update("deleted_at", deletedAt).Error
}
