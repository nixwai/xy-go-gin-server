package repository

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// MemoryRepository stores permissions for DB-disabled execution.
type MemoryRepository struct {
	mu     sync.RWMutex
	nextID uint64
	items  map[uint64]model.Permission
}

// NewMemoryRepository creates an empty permission repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{nextID: 1, items: make(map[uint64]model.Permission)}
}

// List returns a stable code-sorted copy of all permissions.
func (r *MemoryRepository) List(_ context.Context) ([]model.Permission, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]model.Permission, 0, len(r.items))
	for _, item := range r.items {
		items = append(items, clonePermission(item))
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Category < items[j].Category || (items[i].Category == items[j].Category && items[i].Code < items[j].Code)
	})
	return items, nil
}

// FindByID returns a permission copy or nil.
func (r *MemoryRepository) FindByID(_ context.Context, id uint64) (*model.Permission, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	copyItem := clonePermission(item)
	return &copyItem, nil
}

// FindByCode returns a permission copy or nil.
func (r *MemoryRepository) FindByCode(_ context.Context, code string) (*model.Permission, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, item := range r.items {
		if item.Code == code {
			copyItem := clonePermission(item)
			return &copyItem, nil
		}
	}
	return nil, nil
}

// FindByIDs returns matching permissions in input order.
func (r *MemoryRepository) FindByIDs(_ context.Context, ids []uint64) ([]model.Permission, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]model.Permission, 0, len(ids))
	for _, id := range ids {
		if item, ok := r.items[id]; ok {
			result = append(result, clonePermission(item))
		}
	}
	return result, nil
}

// Create stores a permission definition.
func (r *MemoryRepository) Create(_ context.Context, item *model.Permission) (*model.Permission, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.items {
		if existing.Code == item.Code {
			return nil, conflict("权限编码已存在")
		}
	}
	copyItem := clonePermission(*item)
	if copyItem.ID == 0 {
		copyItem.ID = r.nextID
	}
	if copyItem.ID >= r.nextID {
		r.nextID = copyItem.ID + 1
	}
	now := time.Now().UTC()
	if copyItem.CreatedAt.IsZero() {
		copyItem.CreatedAt = now
	}
	if copyItem.UpdatedAt.IsZero() {
		copyItem.UpdatedAt = copyItem.CreatedAt
	}
	r.items[copyItem.ID] = copyItem
	result := clonePermission(copyItem)
	return &result, nil
}

// UpdateDefinition aligns code-owned fields.
func (r *MemoryRepository) UpdateDefinition(_ context.Context, id uint64, definition Definition) (*model.Permission, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, notFound("权限")
	}
	item.Code = definition.Code
	item.Name = definition.Name
	item.Description = stringPointer(definition.Description)
	item.Category = definition.Category
	item.IsAssignable = definition.IsAssignable
	item.IsProtected = definition.IsProtected
	item.UpdatedAt = time.Now().UTC()
	r.items[id] = item
	result := clonePermission(item)
	return &result, nil
}

// SetActive changes a permission state.
func (r *MemoryRepository) SetActive(_ context.Context, id uint64, active bool) (*model.Permission, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, notFound("权限")
	}
	item.IsActive = active
	item.UpdatedAt = time.Now().UTC()
	r.items[id] = item
	result := clonePermission(item)
	return &result, nil
}

func clonePermission(item model.Permission) model.Permission {
	if item.Description != nil {
		value := *item.Description
		item.Description = &value
	}
	return item
}

func stringPointer(value string) *string { return &value }

func notFound(resource string) *response.Error {
	return &response.Error{Status: 404, Code: response.CodeNotFound, Message: resource + "不存在"}
}

func conflict(message string) *response.Error {
	return &response.Error{Status: 409, Code: response.CodeConflict, Message: message}
}
