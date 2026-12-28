package repository

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
)

// MemoryRepository 为无数据库运行保存菜单。
type MemoryRepository struct {
	mu     sync.Mutex
	nextID uint64
	items  map[uint64]model.Menu
}

// NewMemoryRepository 创建空的菜单仓储。
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{nextID: 1, items: map[uint64]model.Menu{}}
}

// List 返回全部菜单副本。
func (r *MemoryRepository) List(_ context.Context) ([]model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]model.Menu, 0, len(r.items))
	for _, item := range r.items {
		out = append(out, cloneMenu(item))
	}
	return out, nil
}

// FindByID 按 ID 返回菜单副本；不存在时返回 nil。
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

// FindByMenuKey 按 menu_key 返回菜单副本；不存在时返回 nil。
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

// Create 创建菜单、分配 ID 并返回写入后的副本。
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

// Update 更新菜单字段并返回最新副本。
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
