package repository

import (
	"context"
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
)

type GormRepository struct{ db *gorm.DB }

// NewGormRepository creates a GORM-backed permission repository.
func NewGormRepository(db *gorm.DB) *GormRepository { return &GormRepository{db: db} }

func (r *GormRepository) List(ctx context.Context) ([]model.Permission, error) {
	var items []model.Permission
	if err := database.Handle(ctx, r.db).Order("category ASC").Order("code ASC").Order("id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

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

func (r *GormRepository) Create(ctx context.Context, item *model.Permission) (*model.Permission, error) {
	if err := database.Handle(ctx, r.db).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (r *GormRepository) UpdateDefinition(ctx context.Context, id uint64, definition Definition) (*model.Permission, error) {
	updates := map[string]any{"code": definition.Code, "name": definition.Name, "description": definition.Description, "category": definition.Category, "is_assignable": definition.IsAssignable, "is_protected": definition.IsProtected}
	if err := database.Handle(ctx, r.db).Model(&model.Permission{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}

func (r *GormRepository) SetActive(ctx context.Context, id uint64, active bool) (*model.Permission, error) {
	if err := database.Handle(ctx, r.db).Model(&model.Permission{}).Where("id = ?", id).Update("is_active", active).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}
