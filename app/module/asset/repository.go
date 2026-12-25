package asset

import (
	"context"
	"errors"
	"strings"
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

var _ FolderStore = (*GormFolderStore)(nil)
var _ ImageStore = (*GormImageStore)(nil)

func withContext(ctx context.Context, db *gorm.DB) *gorm.DB {
	if ctx == nil {
		return db
	}
	return db.WithContext(ctx)
}
