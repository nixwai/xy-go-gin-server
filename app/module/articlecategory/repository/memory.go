package repository

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/dto"
)

type memoryCategoryTransactionKey struct{}

// MemoryRepository stores categories in memory for DB-disabled tests.
type MemoryRepository struct {
	mu     sync.RWMutex
	items  map[uint64]model.ArticleCategory
	nextID uint64
}

// NewMemoryRepository creates an empty in-memory category repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{items: map[uint64]model.ArticleCategory{}, nextID: 1}
}

func (r *MemoryRepository) readLock(ctx context.Context) func() {
	if ctx.Value(memoryCategoryTransactionKey{}) != true {
		r.mu.RLock()
		return r.mu.RUnlock
	}
	return func() {}
}
func (r *MemoryRepository) writeLock(ctx context.Context) func() {
	if ctx.Value(memoryCategoryTransactionKey{}) != true {
		r.mu.Lock()
		return r.mu.Unlock
	}
	return func() {}
}

// Run executes an in-memory category transaction.
func (r *MemoryRepository) Run(ctx context.Context, work func(context.Context, Store) error) error {
	if ctx.Value(memoryCategoryTransactionKey{}) == true {
		return work(ctx, r)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	snapshot := r.clone()
	txctx := context.WithValue(ctx, memoryCategoryTransactionKey{}, true)
	if err := work(txctx, r); err != nil {
		r.items = snapshot.items
		r.nextID = snapshot.nextID
		return err
	}
	return nil
}
func (r *MemoryRepository) clone() *MemoryRepository {
	copy := NewMemoryRepository()
	copy.nextID = r.nextID
	for id, item := range r.items {
		copy.items[id] = item
	}
	return copy
}

// List returns active categories.
func (r *MemoryRepository) List(ctx context.Context, q dto.CategoryQuery) ([]model.ArticleCategory, int64, error) {
	unlock := r.readLock(ctx)
	defer unlock()
	normalized, err := q.Normalized()
	if err != nil {
		return nil, 0, err
	}
	q = normalized
	items := make([]model.ArticleCategory, 0)
	for _, item := range r.items {
		if item.DeletedAt != nil || !matchCategory(item, q) {
			continue
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].SortOrder != items[j].SortOrder {
			return items[i].SortOrder < items[j].SortOrder
		}
		return items[i].ID < items[j].ID
	})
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

// FindByID returns an active category.
func (r *MemoryRepository) FindByID(ctx context.Context, id uint64, _ bool) (*model.ArticleCategory, error) {
	unlock := r.readLock(ctx)
	defer unlock()
	item, ok := r.items[id]
	if !ok || item.DeletedAt != nil {
		return nil, nil
	}
	return &item, nil
}

// FindMany returns active categories.
func (r *MemoryRepository) FindMany(ctx context.Context, ids []uint64) ([]model.ArticleCategory, error) {
	unlock := r.readLock(ctx)
	defer unlock()
	set := map[uint64]struct{}{}
	for _, id := range ids {
		set[id] = struct{}{}
	}
	items := make([]model.ArticleCategory, 0, len(ids))
	for id := range set {
		if item, ok := r.items[id]; ok && item.DeletedAt == nil {
			items = append(items, item)
		}
	}
	return items, nil
}

// Create inserts a category with active-name uniqueness.
func (r *MemoryRepository) Create(ctx context.Context, item *model.ArticleCategory) error {
	unlock := r.writeLock(ctx)
	defer unlock()
	for _, existing := range r.items {
		if existing.DeletedAt == nil && existing.Name == item.Name {
			return duplicateError{}
		}
	}
	if item.ID == 0 {
		item.ID = r.nextID
		r.nextID++
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = item.CreatedAt
	}
	r.items[item.ID] = *item
	return nil
}

// Update changes an active category.
func (r *MemoryRepository) Update(ctx context.Context, id uint64, changes map[string]any) error {
	unlock := r.writeLock(ctx)
	defer unlock()
	item, ok := r.items[id]
	if !ok || item.DeletedAt != nil {
		return nil
	}
	if name, ok := changes["name"].(string); ok {
		for otherID, other := range r.items {
			if otherID != id && other.DeletedAt == nil && other.Name == name {
				return duplicateError{}
			}
		}
		item.Name = name
	}
	if value, ok := changes["sort_order"].(int); ok {
		item.SortOrder = value
	}
	item.UpdatedAt = time.Now().UTC()
	r.items[id] = item
	return nil
}

// SoftDelete marks a category deleted.
func (r *MemoryRepository) SoftDelete(ctx context.Context, id uint64) error {
	unlock := r.writeLock(ctx)
	defer unlock()
	item, ok := r.items[id]
	if !ok || item.DeletedAt != nil {
		return nil
	}
	now := time.Now().UTC()
	item.DeletedAt = &now
	item.UpdatedAt = now
	r.items[id] = item
	return nil
}

type duplicateError struct{}

func (duplicateError) Error() string { return "duplicate" }
func matchCategory(item model.ArticleCategory, q dto.CategoryQuery) bool {
	if q.Name != "" && !containsFold(item.Name, q.Name) {
		return false
	}
	if q.CreatedByName != "" && !containsFold(item.CreatedByName, q.CreatedByName) {
		return false
	}
	if q.CreatedFrom != "" {
		from, ok := ginext.ParseISO8601Lenient(q.CreatedFrom)
		if !ok || item.CreatedAt.Before(from) {
			return false
		}
	}
	if q.CreatedTo != "" {
		to, ok := ginext.ParseISO8601Lenient(q.CreatedTo)
		if !ok || item.CreatedAt.After(to) {
			return false
		}
	}
	return true
}
func containsFold(value, search string) bool {
	return strings.Contains(strings.ToLower(value), strings.ToLower(search))
}
