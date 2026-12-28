package repository

import (
	"context"
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
)

// GormRepository 使用 GORM 持久化菜单。
type GormRepository struct{ db *gorm.DB }

// NewGormRepository 创建基于 GORM 的菜单仓储。
func NewGormRepository(db *gorm.DB) *GormRepository { return &GormRepository{db: db} }

// List 按 order 和 id 升序返回全部菜单。
func (r *GormRepository) List(ctx context.Context) ([]model.Menu, error) {
	var items []model.Menu
	err := r.db.WithContext(ctx).Order("`order` ASC").Order("id ASC").Find(&items).Error
	return items, err
}

// FindByID 按 ID 查询菜单；不存在时返回 nil。
func (r *GormRepository) FindByID(ctx context.Context, id uint64) (*model.Menu, error) {
	var item model.Menu
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

// FindByMenuKey 按 menu_key 查询菜单；不存在时返回 nil。
func (r *GormRepository) FindByMenuKey(ctx context.Context, key string) (*model.Menu, error) {
	var item model.Menu
	if err := r.db.WithContext(ctx).Where("menu_key = ?", key).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

// Create 创建菜单并返回写入后的记录。
func (r *GormRepository) Create(ctx context.Context, item *model.Menu) (*model.Menu, error) {
	if err := r.db.WithContext(ctx).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

// Update 更新菜单字段并返回最新记录。
func (r *GormRepository) Update(ctx context.Context, id uint64, p map[string]any) (*model.Menu, error) {
	if len(p) == 0 {
		return r.FindByID(ctx, id)
	}
	if err := r.db.WithContext(ctx).Model(&model.Menu{}).Where("id = ?", id).Updates(p).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}
