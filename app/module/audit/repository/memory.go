package repository

import (
	"context"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/dto"
)

// MemoryRepository stores audit records for DB-disabled execution.
type MemoryRepository struct {
	mu     sync.RWMutex
	nextID uint64
	items  []model.AuditLog
}

// NewMemoryRepository creates an empty audit repository.
func NewMemoryRepository() *MemoryRepository { return &MemoryRepository{nextID: 1} }

// Create appends a copy of an audit record.
func (r *MemoryRepository) Create(_ context.Context, item *model.AuditLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copyItem := cloneLog(*item)
	if copyItem.ID == 0 {
		copyItem.ID = r.nextID
	}
	if copyItem.ID >= r.nextID {
		r.nextID = copyItem.ID + 1
	}
	if copyItem.CreatedAt.IsZero() {
		copyItem.CreatedAt = time.Now().UTC()
	}
	if copyItem.UpdatedAt.IsZero() {
		copyItem.UpdatedAt = copyItem.CreatedAt
	}
	r.items = append(r.items, copyItem)
	return nil
}

// List returns matching records plus one look-ahead item.
func (r *MemoryRepository) List(_ context.Context, query dto.ListQuery, position *Cursor) ([]model.AuditLog, error) {
	r.mu.RLock()
	items := make([]model.AuditLog, len(r.items))
	for i, item := range r.items {
		items[i] = cloneLog(item)
	}
	r.mu.RUnlock()
	from, to, invalid := parseTimes(query)
	if invalid {
		return []model.AuditLog{}, nil
	}
	filtered := make([]model.AuditLog, 0, len(items))
	for _, item := range items {
		if !matches(item, query, position, from, to) {
			continue
		}
		filtered = append(filtered, item)
	}
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].CreatedAt.Equal(filtered[j].CreatedAt) {
			return filtered[i].ID > filtered[j].ID
		}
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})
	limit := query.Limit + 1
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	return filtered, nil
}

func parseTimes(query dto.ListQuery) (time.Time, time.Time, bool) {
	var from, to time.Time
	if query.CreatedFrom != "" {
		parsed, ok := ginext.ParseISO8601Lenient(query.CreatedFrom)
		if !ok {
			return time.Time{}, time.Time{}, true
		}
		from = parsed
	}
	if query.CreatedTo != "" {
		parsed, ok := ginext.ParseISO8601Lenient(query.CreatedTo)
		if !ok {
			return time.Time{}, time.Time{}, true
		}
		to = parsed
	}
	return from, to, false
}

func matches(item model.AuditLog, query dto.ListQuery, position *Cursor, from, to time.Time) bool {
	if position != nil {
		if item.CreatedAt.After(position.CreatedAt) {
			return false
		}
		if item.CreatedAt.Equal(position.CreatedAt) {
			cursorID := position.ID
			if cursorID == nil {
				cursorID = big.NewInt(0)
			}
			if new(big.Int).SetUint64(item.ID).Cmp(cursorID) >= 0 {
				return false
			}
		}
	}
	if query.ActorAdminID != "" {
		actor := strings.ToLower(strings.TrimSpace(query.ActorAdminID))
		if item.ActorAdminID == nil || !strings.Contains(strings.ToLower(strconv.FormatUint(*item.ActorAdminID, 10)), actor) {
			return false
		}
	}
	if query.TargetID != "" {
		target := strings.ToLower(strings.TrimSpace(query.TargetID))
		if item.TargetID == nil || !strings.Contains(strings.ToLower(*item.TargetID), target) {
			return false
		}
	}
	if query.Action != "" && item.Action != query.Action {
		return false
	}
	if query.ResourceType != "" && item.ResourceType != query.ResourceType {
		return false
	}
	if query.Succeeded != nil && item.Succeeded != *query.Succeeded {
		return false
	}
	if !from.IsZero() && item.CreatedAt.Before(from) {
		return false
	}
	if !to.IsZero() && item.CreatedAt.After(to) {
		return false
	}
	return true
}

func cloneLog(item model.AuditLog) model.AuditLog {
	item.Details = cloneDetails(item.Details)
	return item
}

func cloneDetails(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	result := make(map[string]any, len(value))
	for key, item := range value {
		result[key] = contract.RedactValue(item)
	}
	return result
}
