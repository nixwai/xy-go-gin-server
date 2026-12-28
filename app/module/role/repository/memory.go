package repository

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/role/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// MemoryRepository 为无数据库运行保存角色及权限投影。
type MemoryRepository struct {
	mu     sync.RWMutex
	nextID uint64
	items  map[uint64]model.Role
}

// NewMemoryRepository 创建空的角色仓储。
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{nextID: 1, items: make(map[uint64]model.Role)}
}

// List 按筛选条件分页返回未删除角色及权限投影。
func (r *MemoryRepository) List(_ context.Context, q dto.ListQuery) ([]model.Role, int64, error) {
	r.mu.RLock()
	items := make([]model.Role, 0, len(r.items))
	for _, item := range r.items {
		if item.DeletedAt == nil && matches(item, q) {
			items = append(items, cloneRole(item))
		}
	}
	r.mu.RUnlock()
	sortRoles(items)
	total := int64(len(items))
	start := (q.Page - 1) * q.PageSize
	if start > len(items) {
		start = len(items)
	}
	end := start + q.PageSize
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], total, nil
}

// FindByID 返回未删除角色副本及权限投影；不存在时返回 nil。
func (r *MemoryRepository) FindByID(_ context.Context, id uint64) (*model.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[id]
	if !ok || item.DeletedAt != nil {
		return nil, nil
	}
	copyItem := cloneRole(item)
	return &copyItem, nil
}

// FindByIDs 按输入顺序返回未删除角色副本及权限投影。
func (r *MemoryRepository) FindByIDs(_ context.Context, ids []uint64) ([]model.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]model.Role, 0, len(ids))
	for _, id := range ids {
		if item, ok := r.items[id]; ok && item.DeletedAt == nil {
			result = append(result, cloneRole(item))
		}
	}
	return result, nil
}

// FindByCode 按编码返回未删除角色副本及权限投影；不存在时返回 nil。
func (r *MemoryRepository) FindByCode(_ context.Context, code string) (*model.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, item := range r.items {
		if item.DeletedAt == nil && item.Code == code {
			copyItem := cloneRole(item)
			return &copyItem, nil
		}
	}
	return nil, nil
}

// FindByCodeIncludingDeleted 按编码查询角色，包含已软删除记录。
func (r *MemoryRepository) FindByCodeIncludingDeleted(_ context.Context, code string) (*model.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, item := range r.items {
		if item.Code == code {
			copied := cloneRole(item)
			return &copied, nil
		}
	}
	return nil, nil
}

// Create 校验编码唯一性后保存角色并返回副本。
func (r *MemoryRepository) Create(_ context.Context, item *model.Role) (*model.Role, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.items {
		if existing.DeletedAt == nil && existing.Code == item.Code {
			return nil, conflict("角色编码已存在")
		}
	}
	copyItem := cloneRole(*item)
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
	result := cloneRole(copyItem)
	return &result, nil
}

// Restore 清除软删除标记并应用变更字段，返回恢复后的副本。
func (r *MemoryRepository) Restore(_ context.Context, id uint64, changes map[string]any) (*model.Role, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, notFound("角色")
	}
	item.DeletedAt = nil
	if value, ok := changes["is_active"].(bool); ok {
		item.IsActive = value
	}
	if value, ok := changes["is_system"].(bool); ok {
		item.IsSystem = value
	}
	if value, ok := changes["is_protected"].(bool); ok {
		item.IsProtected = value
	}
	item.UpdatedAt = time.Now().UTC()
	r.items[id] = item
	result := cloneRole(item)
	return &result, nil
}

// Update 更新未删除角色并返回最新副本。
func (r *MemoryRepository) Update(_ context.Context, id uint64, changes map[string]any) (*model.Role, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok || item.DeletedAt != nil {
		return nil, notFound("角色")
	}
	if raw, exists := changes["name"]; exists {
		value, ok := raw.(string)
		if !ok {
			return nil, errors.New("NOT NULL constraint failed: role.name")
		}
		item.Name = value
	}
	if value, ok := changes["description"].(*string); ok {
		item.Description = value
	} else if value, ok := changes["description"].(string); ok {
		item.Description = &value
	} else if value, exists := changes["description"]; exists && value == nil {
		item.Description = nil
	}
	if raw, exists := changes["is_active"]; exists {
		value, ok := raw.(bool)
		if !ok {
			return nil, errors.New("NOT NULL constraint failed: role.is_active")
		}
		item.IsActive = value
	}
	if value, ok := changes["is_system"].(bool); ok {
		item.IsSystem = value
	}
	if value, ok := changes["is_protected"].(bool); ok {
		item.IsProtected = value
	}
	item.UpdatedAt = time.Now().UTC()
	r.items[id] = item
	result := cloneRole(item)
	return &result, nil
}

// SoftDelete 标记角色已删除、停用并清空权限投影。
func (r *MemoryRepository) SoftDelete(_ context.Context, id uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok || item.DeletedAt != nil {
		return notFound("角色")
	}
	now := time.Now().UTC()
	item.DeletedAt = &now
	item.IsActive = false
	item.UpdatedAt = now
	item.PermissionIDs = nil
	r.items[id] = item
	return nil
}

// BindPermissions 为未删除角色追加权限 ID；重复关联返回冲突。
func (r *MemoryRepository) BindPermissions(_ context.Context, roleID uint64, permissionIDs []uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[roleID]
	if !ok || item.DeletedAt != nil {
		return notFound("角色")
	}
	existing := make(map[uint64]struct{}, len(item.PermissionIDs))
	for _, id := range item.PermissionIDs {
		existing[id] = struct{}{}
	}
	for _, id := range permissionIDs {
		if _, ok := existing[id]; ok {
			return conflict("角色权限关系已存在")
		}
		item.PermissionIDs = append(item.PermissionIDs, id)
		existing[id] = struct{}{}
	}
	item.UpdatedAt = time.Now().UTC()
	r.items[roleID] = item
	return nil
}

// UnbindPermissions 从未删除角色移除指定权限 ID。
func (r *MemoryRepository) UnbindPermissions(_ context.Context, roleID uint64, permissionIDs []uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[roleID]
	if !ok || item.DeletedAt != nil {
		return notFound("角色")
	}
	remove := make(map[uint64]struct{}, len(permissionIDs))
	for _, id := range permissionIDs {
		remove[id] = struct{}{}
	}
	kept := make([]uint64, 0, len(item.PermissionIDs))
	for _, id := range item.PermissionIDs {
		if _, ok := remove[id]; !ok {
			kept = append(kept, id)
		}
	}
	item.PermissionIDs = kept
	item.UpdatedAt = time.Now().UTC()
	r.items[roleID] = item
	return nil
}

func matches(item model.Role, q dto.ListQuery) bool {
	if q.Code != "" && !strings.Contains(strings.ToLower(item.Code), strings.ToLower(strings.TrimSpace(q.Code))) {
		return false
	}
	if q.Name != "" && !strings.Contains(strings.ToLower(item.Name), strings.ToLower(strings.TrimSpace(q.Name))) {
		return false
	}
	if q.IsActive != nil && item.IsActive != *q.IsActive {
		return false
	}
	if q.IsSystem != nil && item.IsSystem != *q.IsSystem {
		return false
	}
	return true
}
func sortRoles(items []model.Role) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].ID > items[j].ID
		}
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
}
func cloneRole(item model.Role) model.Role {
	if item.Description != nil {
		v := *item.Description
		item.Description = &v
	}
	item.PermissionIDs = append([]uint64(nil), item.PermissionIDs...)
	if item.DeletedAt != nil {
		v := *item.DeletedAt
		item.DeletedAt = &v
	}
	return item
}
func conflict(message string) *response.Error {
	return &response.Error{Status: 409, Code: response.CodeConflict, Message: message}
}

func notFound(resource string) *response.Error {
	return &response.Error{Status: 404, Code: response.CodeNotFound, Message: resource + "不存在"}
}
