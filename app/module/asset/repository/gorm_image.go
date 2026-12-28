package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
)

// GormImageStore 使用 GORM 持久化资源图片。
type GormImageStore struct{ db *gorm.DB }

// NewGormImageStore 创建图片存储。
func NewGormImageStore(db *gorm.DB) *GormImageStore { return &GormImageStore{db: db} }

// List 返回直属有效图片及分页总数。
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

// Search 返回原始文件名匹配关键词的有效图片。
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

// FindByID 返回单个有效图片；不存在时返回 nil。
func (r *GormImageStore) FindByID(ctx context.Context, id uint64) (*model.AssetImage, error) {
	var item model.AssetImage
	err := withContext(ctx, r.db).Where("id = ? AND deleted_at IS NULL", id).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &item, err
}

// FindByName 返回同文件夹内同名原文件的有效图片。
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

// Create 插入一条图片元数据记录。
func (r *GormImageStore) Create(ctx context.Context, item *model.AssetImage) error {
	return withContext(ctx, r.db).Create(item).Error
}

// UpdateName 修改一个有效图片的名称。
func (r *GormImageStore) UpdateName(ctx context.Context, id uint64, name string) error {
	return withContext(ctx, r.db).Model(&model.AssetImage{}).Where("id = ? AND deleted_at IS NULL", id).Update("original_name", name).Error
}

// SoftDelete 将单个有效图片标记为已删除。
func (r *GormImageStore) SoftDelete(ctx context.Context, id uint64, deletedAt time.Time) error {
	return withContext(ctx, r.db).Model(&model.AssetImage{}).Where("id = ? AND deleted_at IS NULL", id).Update("deleted_at", deletedAt).Error
}

// Move 修改有效图片的文件夹和所有者。
func (r *GormImageStore) Move(ctx context.Context, id, folderID, ownerID uint64) error {
	return withContext(ctx, r.db).Model(&model.AssetImage{}).Where("id = ? AND deleted_at IS NULL", id).Updates(map[string]any{"folder_id": folderID, "owner_admin_id": ownerID}).Error
}

// SoftDeleteByFolderID 将所有直属有效图片标记为已删除。
func (r *GormImageStore) SoftDeleteByFolderID(ctx context.Context, folderID uint64, deletedAt time.Time) error {
	return withContext(ctx, r.db).Model(&model.AssetImage{}).Where("folder_id = ? AND deleted_at IS NULL", folderID).Update("deleted_at", deletedAt).Error
}
