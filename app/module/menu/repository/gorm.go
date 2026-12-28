package repository

import (
	"context"
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
)

type GormRepository struct{ db *gorm.DB }

// NewGormRepository creates a GORM-backed menu repository.
func NewGormRepository(db *gorm.DB) *GormRepository { return &GormRepository{db: db} }

func (r *GormRepository) List(ctx context.Context) ([]model.Menu, error) {
	var items []model.Menu
	err := r.db.WithContext(ctx).Order("`order` ASC").Order("id ASC").Find(&items).Error
	return items, err
}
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
func (r *GormRepository) Create(ctx context.Context, item *model.Menu) (*model.Menu, error) {
	if err := r.db.WithContext(ctx).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}
func (r *GormRepository) Update(ctx context.Context, id uint64, p map[string]any) (*model.Menu, error) {
	if len(p) == 0 {
		return r.FindByID(ctx, id)
	}
	if err := r.db.WithContext(ctx).Model(&model.Menu{}).Where("id = ?", id).Updates(p).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}
