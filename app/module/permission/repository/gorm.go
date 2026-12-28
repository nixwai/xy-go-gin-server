package repository

import (
	"context"
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
)

// GormRepository 使用 GORM 持久化权限记录。
type GormRepository struct{ db *gorm.DB }

// NewGormRepository 创建基于 GORM 的权限仓储。
func NewGormRepository(db *gorm.DB) *GormRepository { return &GormRepository{db: db} }

// List 按分类、编码和 ID 升序返回全部权限。
func (r *GormRepository) List(ctx context.Context) ([]model.Permission, error) {
	var items []model.Permission
	if err := database.Handle(ctx, r.db).Order("category ASC").Order("code ASC").Order("id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// FindByID 按 ID 查询权限；不存在时返回 nil。
func (r *GormRepository) FindByID(ctx context.Context, id uint64) (*model.Permission, error) {
	var item model.Permission
	if err := database.Handle(ctx, r.db).First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

// FindByCode 按编码查询权限；不存在时返回 nil。
func (r *GormRepository) FindByCode(ctx context.Context, code string) (*model.Permission, error) {
	var item model.Permission
	if err := database.Handle(ctx, r.db).Where("code = ?", code).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

// FindByIDs 按输入顺序返回匹配的权限。
func (r *GormRepository) FindByIDs(ctx context.Context, ids []uint64) ([]model.Permission, error) {
	if len(ids) == 0 {
		return []model.Permission{}, nil
	}
	var items []model.Permission
	if err := database.Handle(ctx, r.db).Where("id IN ?", ids).Find(&items).Error; err != nil {
		return nil, err
	}
	byID := make(map[uint64]model.Permission, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}
	result := make([]model.Permission, 0, len(ids))
	for _, id := range ids {
		if item, ok := byID[id]; ok {
			result = append(result, item)
		}
	}
	return result, nil
}

// Create 保存权限定义并返回写入后的记录。
func (r *GormRepository) Create(ctx context.Context, item *model.Permission) (*model.Permission, error) {
	if err := database.Handle(ctx, r.db).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

// UpdateDefinition 同步代码定义字段并返回最新记录。
func (r *GormRepository) UpdateDefinition(ctx context.Context, id uint64, definition Definition) (*model.Permission, error) {
	updates := map[string]any{"code": definition.Code, "name": definition.Name, "description": definition.Description, "category": definition.Category, "is_assignable": definition.IsAssignable, "is_protected": definition.IsProtected}
	if err := database.Handle(ctx, r.db).Model(&model.Permission{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}

// SetActive 修改权限启用状态并返回最新记录。
func (r *GormRepository) SetActive(ctx context.Context, id uint64, active bool) (*model.Permission, error) {
	if err := database.Handle(ctx, r.db).Model(&model.Permission{}).Where("id = ?", id).Update("is_active", active).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}
