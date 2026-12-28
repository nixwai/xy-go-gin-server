package repository

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// MemoryRepository stores administrator data for DB-disabled execution.
type MemoryRepository struct {
	mu          sync.RWMutex
	rootMu      sync.Mutex
	nextID      uint64
	admins      map[uint64]model.Admin
	assignments map[uint64]map[uint64]struct{}
}

// NewMemoryRepository creates an empty administrator repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{nextID: 1, admins: make(map[uint64]model.Admin), assignments: make(map[uint64]map[uint64]struct{})}
}

// FindByID returns a copy of an active administrator.
func (r *MemoryRepository) FindByID(_ context.Context, id uint64) (*model.Admin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.admins[id]
	if !ok || item.DeletedAt != nil {
		return nil, nil
	}
	copyItem := cloneAdmin(item)
	return &copyItem, nil
}

// FindByUsername returns a copy of an active administrator.
func (r *MemoryRepository) FindByUsername(_ context.Context, username string) (*model.Admin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, item := range r.admins {
		if item.DeletedAt == nil && item.Username == username {
			copyItem := cloneAdmin(item)
			return &copyItem, nil
		}
	}
	return nil, nil
}

// FindByUsernameIncludingDeleted finds a username even when it is soft deleted.
func (r *MemoryRepository) FindByUsernameIncludingDeleted(_ context.Context, username string) (*model.Admin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, item := range r.admins {
		if item.Username == username {
			copyItem := cloneAdmin(item)
			return &copyItem, nil
		}
	}
	return nil, nil
}

// List returns filtered administrators and a total count.
func (r *MemoryRepository) List(_ context.Context, query dto.ListQuery) ([]model.Admin, int64, error) {
	r.mu.RLock()
	items := make([]model.Admin, 0, len(r.admins))
	for _, item := range r.admins {
		if matches(item, query) {
			items = append(items, cloneAdmin(item))
		}
	}
	r.mu.RUnlock()
	sortAdmins(items)
	total := int64(len(items))
	start := (query.Page - 1) * query.PageSize
	if start > len(items) {
		start = len(items)
	}
	end := start + query.PageSize
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], total, nil
}

// Create stores a new administrator.
func (r *MemoryRepository) Create(_ context.Context, item *model.Admin) (*model.Admin, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.admins {
		if existing.DeletedAt == nil && existing.Username == item.Username {
			return nil, conflict("管理员用户名已存在")
		}
	}
	copyItem := cloneAdmin(*item)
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
	r.admins[copyItem.ID] = copyItem
	result := cloneAdmin(copyItem)
	return &result, nil
}

// Update applies a patch to an active administrator.
func (r *MemoryRepository) Update(_ context.Context, id uint64, patch contract.AdminPatch) (*model.Admin, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if patch.UsernameNull || patch.IsActiveNull || patch.IsRootNull {
		return nil, errors.New("NOT NULL constraint failed: admin")
	}
	item, ok := r.admins[id]
	if !ok || item.DeletedAt != nil {
		return nil, notFound("管理员")
	}
	if patch.Username != nil && *patch.Username != item.Username {
		for _, existing := range r.admins {
			if existing.DeletedAt == nil && existing.Username == *patch.Username {
				return nil, conflict("管理员用户名已存在")
			}
		}
	}
	if patch.Username != nil {
		item.Username = *patch.Username
	}
	if patch.PasswordHash != nil {
		item.PasswordHash = *patch.PasswordHash
	}
	if patch.PasswordSalt != nil {
		item.PasswordSalt = *patch.PasswordSalt
	}
	if patch.IsActive != nil {
		item.IsActive = *patch.IsActive
	}
	if patch.IsRoot != nil {
		item.IsRoot = *patch.IsRoot
	}
	item.UpdatedAt = time.Now().UTC()
	r.admins[id] = item
	result := cloneAdmin(item)
	return &result, nil
}

// Restore clears soft deletion and applies initialization fields.
func (r *MemoryRepository) Restore(_ context.Context, id uint64, patch contract.AdminPatch) (*model.Admin, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.admins[id]
	if !ok {
		return nil, notFound("管理员")
	}
	item.DeletedAt = nil
	if patch.Username != nil {
		item.Username = *patch.Username
	}
	if patch.PasswordHash != nil {
		item.PasswordHash = *patch.PasswordHash
	}
	if patch.PasswordSalt != nil {
		item.PasswordSalt = *patch.PasswordSalt
	}
	if patch.IsActive != nil {
		item.IsActive = *patch.IsActive
	}
	if patch.IsRoot != nil {
		item.IsRoot = *patch.IsRoot
	}
	item.UpdatedAt = time.Now().UTC()
	r.admins[id] = item
	result := cloneAdmin(item)
	return &result, nil
}

// SoftDelete marks an administrator deleted and removes its role assignments.
func (r *MemoryRepository) SoftDelete(_ context.Context, id uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.admins[id]
	if !ok || item.DeletedAt != nil {
		return notFound("管理员")
	}
	now := time.Now().UTC()
	item.DeletedAt = &now
	item.IsActive = false
	item.UpdatedAt = now
	r.admins[id] = item
	delete(r.assignments, id)
	return nil
}

// CountActiveRoots counts active, non-deleted root administrators.
func (r *MemoryRepository) CountActiveRoots(_ context.Context) (int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var count int64
	for _, item := range r.admins {
		if item.DeletedAt == nil && item.IsActive && item.IsRoot {
			count++
		}
	}
	return count, nil
}

// ListRoleIDs returns sorted role identifiers assigned to an administrator.
func (r *MemoryRepository) ListRoleIDs(_ context.Context, adminID uint64) ([]uint64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return sortedRoleIDs(r.assignments[adminID]), nil
}

// ListRoleIDsByAdminIDs returns role identifiers grouped by administrator.
func (r *MemoryRepository) ListRoleIDsByAdminIDs(_ context.Context, adminIDs []uint64) (map[uint64][]uint64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[uint64][]uint64)
	for _, id := range adminIDs {
		result[id] = sortedRoleIDs(r.assignments[id])
	}
	return result, nil
}

// ListNonRootIDs returns active, non-deleted non-root administrator IDs.
func (r *MemoryRepository) ListNonRootIDs(_ context.Context) ([]uint64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]uint64, 0)
	for _, item := range r.admins {
		if item.DeletedAt == nil && !item.IsRoot {
			ids = append(ids, item.ID)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}

// BindRole creates an administrator-role assignment.
func (r *MemoryRepository) BindRole(_ context.Context, adminID, roleID uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.admins[adminID]
	if !ok || item.DeletedAt != nil {
		return notFound("管理员")
	}
	if r.assignments[adminID] == nil {
		r.assignments[adminID] = make(map[uint64]struct{})
	}
	if _, ok := r.assignments[adminID][roleID]; ok {
		return conflict("管理员角色关系已存在")
	}
	r.assignments[adminID][roleID] = struct{}{}
	return nil
}

// UnbindRole removes an administrator-role assignment.
func (r *MemoryRepository) UnbindRole(_ context.Context, adminID, roleID uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.admins[adminID]
	if !ok || item.DeletedAt != nil {
		return notFound("管理员")
	}
	if roles := r.assignments[adminID]; roles != nil {
		delete(roles, roleID)
	}
	return nil
}

// Transaction rolls back in-memory administrator changes when work fails.
// RootTransaction serializes in-memory root mutations for DB-disabled execution.
func (r *MemoryRepository) RootTransaction(ctx context.Context, work func(context.Context, contract.Repository) error) error {
	r.rootMu.Lock()
	defer r.rootMu.Unlock()
	return r.Transaction(ctx, work)
}

func (r *MemoryRepository) Transaction(ctx context.Context, work func(context.Context, contract.Repository) error) error {
	r.mu.RLock()
	admins := make(map[uint64]model.Admin, len(r.admins))
	for id, item := range r.admins {
		admins[id] = cloneAdmin(item)
	}
	assignments := make(map[uint64]map[uint64]struct{}, len(r.assignments))
	for id, roles := range r.assignments {
		copied := make(map[uint64]struct{}, len(roles))
		for roleID := range roles {
			copied[roleID] = struct{}{}
		}
		assignments[id] = copied
	}
	nextID := r.nextID
	r.mu.RUnlock()
	if err := work(ctx, r); err != nil {
		r.mu.Lock()
		r.admins = admins
		r.assignments = assignments
		r.nextID = nextID
		r.mu.Unlock()
		return err
	}
	return nil
}

func matches(item model.Admin, query dto.ListQuery) bool {
	if item.DeletedAt != nil {
		return false
	}
	if query.ID != "" && !strings.Contains(strconv.FormatUint(item.ID, 10), strings.TrimSpace(query.ID)) {
		return false
	}
	if query.Username != "" && !strings.Contains(strings.ToLower(item.Username), strings.ToLower(strings.TrimSpace(query.Username))) {
		return false
	}
	if query.IsActive != nil && item.IsActive != *query.IsActive {
		return false
	}
	if query.IsRoot != nil && item.IsRoot != *query.IsRoot {
		return false
	}
	return true
}

func sortAdmins(items []model.Admin) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].ID > items[j].ID
		}
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
}

func sortedRoleIDs(values map[uint64]struct{}) []uint64 {
	ids := make([]uint64, 0, len(values))
	for id := range values {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func cloneAdmin(item model.Admin) model.Admin {
	if item.DeletedAt != nil {
		value := *item.DeletedAt
		item.DeletedAt = &value
	}
	return item
}

func conflict(message string) *response.Error {
	return &response.Error{Status: 409, Code: response.CodeConflict, Message: message}
}

func notFound(resource string) *response.Error {
	return &response.Error{Status: 404, Code: response.CodeNotFound, Message: resource + "不存在"}
}
