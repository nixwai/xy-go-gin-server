package role

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
)

type gormRepositoryLocal struct{ db *gorm.DB }

func (r *gormRepositoryLocal) List(ctx context.Context, query ListQuery) ([]model.Role, int64, error) {
	db := database.Handle(ctx, r.db).Model(&model.Role{}).Where("deleted_at IS NULL")
	if query.Code != "" {
		db = db.Where("code LIKE ?", "%"+strings.TrimSpace(query.Code)+"%")
	}
	if query.Name != "" {
		db = db.Where("name LIKE ?", "%"+strings.TrimSpace(query.Name)+"%")
	}
	if query.IsActive != nil {
		db = db.Where("is_active = ?", *query.IsActive)
	}
	if query.IsSystem != nil {
		db = db.Where("is_system = ?", *query.IsSystem)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.Role
	if err := db.Order("gmt_create DESC").Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	if err := r.fillPermissionIDs(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *gormRepositoryLocal) FindByID(ctx context.Context, id uint64) (*model.Role, error) {
	var item model.Role
	if err := database.Handle(ctx, r.db).Where("id = ? AND deleted_at IS NULL", id).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if err := r.fillPermissionIDs(ctx, []model.Role{item}); err != nil {
		return nil, err
	}
	return &item, nil
}
func (r *gormRepositoryLocal) FindByIDs(ctx context.Context, ids []uint64) ([]model.Role, error) {
	if len(ids) == 0 {
		return []model.Role{}, nil
	}
	var items []model.Role
	if err := database.Handle(ctx, r.db).Where("id IN ? AND deleted_at IS NULL", ids).Find(&items).Error; err != nil {
		return nil, err
	}
	if err := r.fillPermissionIDs(ctx, items); err != nil {
		return nil, err
	}
	byID := make(map[uint64]model.Role, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}
	result := make([]model.Role, 0, len(ids))
	for _, id := range ids {
		if item, ok := byID[id]; ok {
			result = append(result, item)
		}
	}
	return result, nil
}
func (r *gormRepositoryLocal) FindByCode(ctx context.Context, code string) (*model.Role, error) {
	var item model.Role
	if err := database.Handle(ctx, r.db).Where("code = ? AND deleted_at IS NULL", code).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if err := r.fillPermissionIDs(ctx, []model.Role{item}); err != nil {
		return nil, err
	}
	return &item, nil
}
func (r *gormRepositoryLocal) FindByCodeIncludingDeleted(ctx context.Context, code string) (*model.Role, error) {
	var item model.Role
	if err := database.Handle(ctx, r.db).Where("code = ?", code).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *gormRepositoryLocal) Create(ctx context.Context, item *model.Role) (*model.Role, error) {
	if err := database.Handle(ctx, r.db).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}
func (r *gormRepositoryLocal) Restore(ctx context.Context, id uint64, changes map[string]any) (*model.Role, error) {
	updates := make(map[string]any, len(changes)+1)
	for key, value := range changes {
		updates[key] = value
	}
	updates["deleted_at"] = nil
	if err := database.Handle(ctx, r.db).Model(&model.Role{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	var item model.Role
	if err := database.Handle(ctx, r.db).Where("id = ?", id).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *gormRepositoryLocal) Update(ctx context.Context, id uint64, changes map[string]any) (*model.Role, error) {
	if err := database.Handle(ctx, r.db).Model(&model.Role{}).Where("id = ? AND deleted_at IS NULL", id).Updates(changes).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}
func (r *gormRepositoryLocal) SoftDelete(ctx context.Context, id uint64) error {
	now := time.Now().UTC()
	return database.Transaction(ctx, r.db, func(txctx context.Context) error {
		db := database.Handle(txctx, r.db)
		if err := db.Model(&model.Role{}).Where("id = ? AND deleted_at IS NULL", id).Updates(map[string]any{"deleted_at": now, "is_active": false}).Error; err != nil {
			return err
		}
		if err := db.Where("role_id = ?", id).Delete(&model.RolePermissionAssignment{}).Error; err != nil {
			return err
		}
		return db.Where("role_id = ?", id).Delete(&model.AdminRoleAssignment{}).Error
	})
}
func (r *gormRepositoryLocal) BindPermissions(ctx context.Context, roleID uint64, permissionIDs []uint64) error {
	return database.Transaction(ctx, r.db, func(txctx context.Context) error {
		db := database.Handle(txctx, r.db)
		for _, id := range permissionIDs {
			if err := db.Create(&model.RolePermissionAssignment{RoleID: roleID, PermissionID: id}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
func (r *gormRepositoryLocal) UnbindPermissions(ctx context.Context, roleID uint64, permissionIDs []uint64) error {
	return database.Handle(ctx, r.db).Where("role_id = ? AND permission_id IN ?", roleID, permissionIDs).Delete(&model.RolePermissionAssignment{}).Error
}
func (r *gormRepositoryLocal) fillPermissionIDs(ctx context.Context, items []model.Role) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]uint64, 0)
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	var relations []model.RolePermissionAssignment
	if err := database.Handle(ctx, r.db).Where("role_id IN ?", ids).Order("id ASC").Find(&relations).Error; err != nil {
		return err
	}
	byRole := make(map[uint64][]uint64)
	for _, item := range relations {
		byRole[item.RoleID] = append(byRole[item.RoleID], item.PermissionID)
	}
	for i := range items {
		items[i].PermissionIDs = byRole[items[i].ID]
	}
	return nil
}

// MemoryRepositoryLocal stores roles and permission projections for DB-disabled execution.
type MemoryRepositoryLocal struct {
	mu     sync.RWMutex
	nextID uint64
	items  map[uint64]model.Role
}

// NewMemoryRepositoryLocal creates an empty role repository.
func NewMemoryRepository() *MemoryRepositoryLocal {
	return &MemoryRepositoryLocal{nextID: 1, items: make(map[uint64]model.Role)}
}
func (r *MemoryRepositoryLocal) List(_ context.Context, q ListQuery) ([]model.Role, int64, error) {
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
func (r *MemoryRepositoryLocal) FindByID(_ context.Context, id uint64) (*model.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[id]
	if !ok || item.DeletedAt != nil {
		return nil, nil
	}
	copyItem := cloneRole(item)
	return &copyItem, nil
}
func (r *MemoryRepositoryLocal) FindByIDs(_ context.Context, ids []uint64) ([]model.Role, error) {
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
func (r *MemoryRepositoryLocal) FindByCode(_ context.Context, code string) (*model.Role, error) {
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
func (r *MemoryRepositoryLocal) FindByCodeIncludingDeleted(_ context.Context, code string) (*model.Role, error) {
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

func (r *MemoryRepositoryLocal) Create(_ context.Context, item *model.Role) (*model.Role, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.items {
		if existing.DeletedAt == nil && existing.Code == item.Code {
			return nil, conflictLocal("角色编码已存在")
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
func (r *MemoryRepositoryLocal) Restore(_ context.Context, id uint64, changes map[string]any) (*model.Role, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, notFoundLocal("角色")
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

func (r *MemoryRepositoryLocal) Update(_ context.Context, id uint64, changes map[string]any) (*model.Role, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok || item.DeletedAt != nil {
		return nil, notFoundLocal("角色")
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
func (r *MemoryRepositoryLocal) SoftDelete(_ context.Context, id uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok || item.DeletedAt != nil {
		return notFoundLocal("角色")
	}
	now := time.Now().UTC()
	item.DeletedAt = &now
	item.IsActive = false
	item.UpdatedAt = now
	item.PermissionIDs = nil
	r.items[id] = item
	return nil
}
func (r *MemoryRepositoryLocal) BindPermissions(_ context.Context, roleID uint64, permissionIDs []uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[roleID]
	if !ok || item.DeletedAt != nil {
		return notFoundLocal("角色")
	}
	existing := make(map[uint64]struct{}, len(item.PermissionIDs))
	for _, id := range item.PermissionIDs {
		existing[id] = struct{}{}
	}
	for _, id := range permissionIDs {
		if _, ok := existing[id]; ok {
			return conflictLocal("角色权限关系已存在")
		}
		item.PermissionIDs = append(item.PermissionIDs, id)
		existing[id] = struct{}{}
	}
	item.UpdatedAt = time.Now().UTC()
	r.items[roleID] = item
	return nil
}
func (r *MemoryRepositoryLocal) UnbindPermissions(_ context.Context, roleID uint64, permissionIDs []uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[roleID]
	if !ok || item.DeletedAt != nil {
		return notFoundLocal("角色")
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

func matches(item model.Role, q ListQuery) bool {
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
func conflictLocal(message string) *response.Error {
	return &response.Error{Status: 409, Code: response.CodeConflict, Message: message}
}
