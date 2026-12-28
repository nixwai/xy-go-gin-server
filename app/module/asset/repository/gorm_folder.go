package repository

import (
	"context"
	"errors"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
)

// GormFolderStore 使用 GORM 持久化资源文件夹。
type GormFolderStore struct{ db *gorm.DB }

// NewGormFolderStore 创建文件夹存储。
func NewGormFolderStore(db *gorm.DB) *GormFolderStore { return &GormFolderStore{db: db} }

// List 返回指定所有者范围内或全部所有者的有效文件夹。
func (r *GormFolderStore) List(ctx context.Context, ownerID *uint64) ([]model.AssetFolder, error) {
	var items []model.AssetFolder
	query := withContext(ctx, r.db).Where("deleted_at IS NULL")
	if ownerID != nil {
		query = query.Where("owner_admin_id = ?", *ownerID)
	}
	err := query.Order("owner_admin_id ASC, parent_id ASC, name ASC, id ASC").Find(&items).Error
	return items, err
}

// FindByID 返回单个有效文件夹；不存在时返回 nil。
func (r *GormFolderStore) FindByID(ctx context.Context, id uint64) (*model.AssetFolder, error) {
	var item model.AssetFolder
	err := withContext(ctx, r.db).Where("id = ? AND deleted_at IS NULL", id).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindByName 返回同级的同名有效文件夹。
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

// ListChildren 返回有效的直接子文件夹。
func (r *GormFolderStore) ListChildren(ctx context.Context, parentID uint64) ([]model.AssetFolder, error) {
	var items []model.AssetFolder
	err := withContext(ctx, r.db).Where("parent_id = ? AND deleted_at IS NULL", parentID).Order("name ASC, id ASC").Find(&items).Error
	return items, err
}

// Create 插入一个文件夹。
func (r *GormFolderStore) Create(ctx context.Context, item *model.AssetFolder) error {
	return withContext(ctx, r.db).Create(item).Error
}

// UpdateName 修改一个有效文件夹的名称。
func (r *GormFolderStore) UpdateName(ctx context.Context, id uint64, name string) error {
	return withContext(ctx, r.db).Model(&model.AssetFolder{}).Where("id = ? AND deleted_at IS NULL", id).Update("name", name).Error
}

// SoftDelete 将单个有效文件夹标记为已删除。
func (r *GormFolderStore) SoftDelete(ctx context.Context, id uint64, deletedAt time.Time) error {
	return withContext(ctx, r.db).Model(&model.AssetFolder{}).Where("id = ? AND deleted_at IS NULL", id).Update("deleted_at", deletedAt).Error
}
