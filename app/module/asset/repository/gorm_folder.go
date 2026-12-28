package repository

import (
	"context"
	"errors"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
)

// GormFolderStore persists asset folders with GORM.
type GormFolderStore struct{ db *gorm.DB }

// NewGormFolderStore constructs a folder store.
func NewGormFolderStore(db *gorm.DB) *GormFolderStore { return &GormFolderStore{db: db} }

// List returns active folders in one owner scope or across all owners.
func (r *GormFolderStore) List(ctx context.Context, ownerID *uint64) ([]model.AssetFolder, error) {
	var items []model.AssetFolder
	query := withContext(ctx, r.db).Where("deleted_at IS NULL")
	if ownerID != nil {
		query = query.Where("owner_admin_id = ?", *ownerID)
	}
	err := query.Order("owner_admin_id ASC, parent_id ASC, name ASC, id ASC").Find(&items).Error
	return items, err
}

// FindByID returns one active folder or nil when it does not exist.
func (r *GormFolderStore) FindByID(ctx context.Context, id uint64) (*model.AssetFolder, error) {
	var item model.AssetFolder
	err := withContext(ctx, r.db).Where("id = ? AND deleted_at IS NULL", id).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindByName returns an active sibling with the same name.
func (r *GormFolderStore) FindByName(ctx context.Context, ownerID uint64, parentID *uint64, name string, excludeID *uint64) (*model.AssetFolder, error) {
	query := withContext(ctx, r.db).Where("owner_admin_id = ? AND name = ? AND deleted_at IS NULL", ownerID, name)
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}
	if excludeID != nil {
		query = query.Where("id <> ?", *excludeID)
	}
	var item model.AssetFolder
	err := query.First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// ListChildren returns active direct children.
func (r *GormFolderStore) ListChildren(ctx context.Context, parentID uint64) ([]model.AssetFolder, error) {
	var items []model.AssetFolder
	err := withContext(ctx, r.db).Where("parent_id = ? AND deleted_at IS NULL", parentID).Order("name ASC, id ASC").Find(&items).Error
	return items, err
}

// Create inserts one folder.
func (r *GormFolderStore) Create(ctx context.Context, item *model.AssetFolder) error {
	return withContext(ctx, r.db).Create(item).Error
}

// UpdateName changes one active folder name.
func (r *GormFolderStore) UpdateName(ctx context.Context, id uint64, name string) error {
	return withContext(ctx, r.db).Model(&model.AssetFolder{}).Where("id = ? AND deleted_at IS NULL", id).Update("name", name).Error
}

// SoftDelete marks one active folder deleted.
func (r *GormFolderStore) SoftDelete(ctx context.Context, id uint64, deletedAt time.Time) error {
	return withContext(ctx, r.db).Model(&model.AssetFolder{}).Where("id = ? AND deleted_at IS NULL", id).Update("deleted_at", deletedAt).Error
}
