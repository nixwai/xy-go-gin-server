package repository

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
)

type MemoryRepository struct {
	mu     sync.Mutex
	nextID uint64
	items  map[uint64]model.Menu
}

// NewMemoryRepository creates an empty menu repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{nextID: 1, items: map[uint64]model.Menu{}}
}
func (r *MemoryRepository) List(_ context.Context) ([]model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]model.Menu, 0, len(r.items))
	for _, item := range r.items {
		out = append(out, cloneMenu(item))
	}
	return out, nil
}
func (r *MemoryRepository) FindByID(_ context.Context, id uint64) (*model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	copied := cloneMenu(item)
	return &copied, nil
}
func (r *MemoryRepository) FindByMenuKey(_ context.Context, key string) (*model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, item := range r.items {
		if item.MenuKey == key {
			copied := cloneMenu(item)
			return &copied, nil
		}
	}
	return nil, nil
}
func (r *MemoryRepository) Create(_ context.Context, item *model.Menu) (*model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if item.ID == 0 {
		item.ID = r.nextID
	}
	if item.ID >= r.nextID {
		r.nextID = item.ID + 1
	}
	now := time.Now().UTC()
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = now
	}
	copied := cloneMenu(*item)
	r.items[copied.ID] = copied
	result := cloneMenu(copied)
	return &result, nil
}
func (r *MemoryRepository) Update(_ context.Context, id uint64, p map[string]any) (*model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	if raw, exists := p["title"]; exists {
		value, ok := raw.(string)
		if !ok {
			return nil, errors.New("NOT NULL constraint failed: menu.title")
		}
		item.Title = value
	}
	if raw, exists := p["order"]; exists {
		value, ok := raw.(int)
		if !ok {
			return nil, errors.New("NOT NULL constraint failed: menu.order")
		}
		item.Order = value
	}
	if raw, exists := p["is_active"]; exists {
		value, ok := raw.(bool)
		if !ok {
			return nil, errors.New("NOT NULL constraint failed: menu.is_active")
		}
		item.IsActive = value
	}
	item.UpdatedAt = time.Now().UTC()
	r.items[id] = item
	result := cloneMenu(item)
	return &result, nil
}
func cloneMenu(item model.Menu) model.Menu {
	item.ParentKey = copyString(item.ParentKey)
	item.PermissionCode = copyString(item.PermissionCode)
	return item
}

func copyString(value *string) *string {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}
