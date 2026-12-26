package repository

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/user/dto"
)

// MemoryRepository stores users for DB-disabled mode and tests.
type MemoryRepository struct {
	mu     sync.Mutex
	nextID uint64
	users  map[uint64]model.User
}

// NewMemoryRepository constructs an empty user repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{users: make(map[uint64]model.User)}
}

// FindByID returns a non-deleted user copy.
func (r *MemoryRepository) FindByID(_ context.Context, id string) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.users[parseIDValue(id)]
	if !ok || value.DeletedAt != nil {
		return nil, nil
	}
	return copyUser(value), nil
}

// FindByOpenID returns the active record bound to an open ID.
func (r *MemoryRepository) FindByOpenID(_ context.Context, openID string) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, value := range r.users {
		if value.DeletedAt == nil && value.OpenID != nil && *value.OpenID == openID {
			return copyUser(value), nil
		}
	}
	return nil, nil
}

// Create inserts an independent user record.
func (r *MemoryRepository) Create(_ context.Context, input dto.CreateInput) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	now := time.Now().UTC()
	value := model.User{ID: r.nextID, OpenID: copyString(input.OpenID), UnionID: copyString(input.UnionID), Nickname: copyString(input.Nickname), AvatarURL: copyString(input.AvatarURL), IsActive: input.IsActive, LastLoginAt: copyTime(input.LastLoginAt), CreatedAt: now, UpdatedAt: now}
	r.users[value.ID] = value
	return copyUser(value), nil
}

// UpsertWechat creates or updates one open ID record.
func (r *MemoryRepository) UpsertWechat(_ context.Context, input dto.WechatIdentityInput) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	loginAt := input.LastLoginAt
	if loginAt == nil {
		now := time.Now().UTC()
		loginAt = &now
	}
	for id, value := range r.users {
		if value.DeletedAt == nil && value.OpenID != nil && *value.OpenID == input.OpenID {
			if input.UnionID != nil {
				value.UnionID = copyString(input.UnionID)
			}
			if input.Nickname != nil {
				value.Nickname = copyString(input.Nickname)
			}
			if input.AvatarURL != nil {
				value.AvatarURL = copyString(input.AvatarURL)
			}
			value.LastLoginAt = copyTime(loginAt)
			value.UpdatedAt = time.Now().UTC()
			r.users[id] = value
			return copyUser(value), nil
		}
	}
	r.nextID++
	now := time.Now().UTC()
	openID := input.OpenID
	value := model.User{ID: r.nextID, OpenID: &openID, UnionID: copyString(input.UnionID), Nickname: copyString(input.Nickname), AvatarURL: copyString(input.AvatarURL), IsActive: true, LastLoginAt: copyTime(loginAt), CreatedAt: now, UpdatedAt: now}
	r.users[value.ID] = value
	return copyUser(value), nil
}

// List returns filtered users ordered by newest identifier.
func (r *MemoryRepository) List(_ context.Context, query dto.ListQuery) ([]model.User, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	items := make([]model.User, 0)
	id, openID, unionID, nickname := strings.ToLower(strings.TrimSpace(query.ID)), strings.ToLower(strings.TrimSpace(query.OpenID)), strings.ToLower(strings.TrimSpace(query.UnionID)), strings.ToLower(strings.TrimSpace(query.Nickname))
	for _, value := range r.users {
		if value.DeletedAt != nil {
			continue
		}
		if query.IsActive != nil && value.IsActive != *query.IsActive {
			continue
		}
		if id != "" && !strings.Contains(strconv.FormatUint(value.ID, 10), id) {
			continue
		}
		if openID != "" && (value.OpenID == nil || !strings.Contains(strings.ToLower(*value.OpenID), openID)) {
			continue
		}
		if unionID != "" && (value.UnionID == nil || !strings.Contains(strings.ToLower(*value.UnionID), unionID)) {
			continue
		}
		if nickname != "" && (value.Nickname == nil || !strings.Contains(strings.ToLower(*value.Nickname), nickname)) {
			continue
		}
		items = append(items, value)
	}
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].ID > items[i].ID {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
	total := int64(len(items))
	page := query.Page
	if page < 1 {
		page = 1
	}
	size := query.PageSize
	if size < 1 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(items) {
		return []model.User{}, total, nil
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	result := make([]model.User, end-start)
	for i := range result {
		result[i] = *copyUser(items[start+i])
	}
	return result, total, nil
}

// Update changes selected fields while preserving omitted values.
func (r *MemoryRepository) Update(_ context.Context, id string, changes map[string]any) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := parseIDValue(id)
	value, ok := r.users[key]
	if !ok || value.DeletedAt != nil {
		return nil, errors.New("用户不存在")
	}
	if raw, exists := changes["is_active"]; exists {
		if raw == nil {
			return nil, errors.New("NOT NULL constraint failed: user.is_active")
		}
		if _, ok := raw.(bool); !ok {
			return nil, errors.New("invalid is_active update")
		}
	}
	for field, change := range changes {
		switch field {
		case "nickname":
			value.Nickname = nullableString(change)
		case "avatar_url":
			value.AvatarURL = nullableString(change)
		case "is_active":
			if change == nil {
				return nil, errors.New("NOT NULL constraint failed: user.is_active")
			}
			active, ok := change.(bool)
			if !ok {
				return nil, errors.New("invalid is_active update")
			}
			value.IsActive = active
		}
	}
	value.UpdatedAt = time.Now().UTC()
	r.users[key] = value
	return copyUser(value), nil
}

func parseIDValue(value string) uint64 {
	id, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return 0
	}
	return id
}
func copyUser(value model.User) *model.User {
	value.OpenID = copyString(value.OpenID)
	value.UnionID = copyString(value.UnionID)
	value.Nickname = copyString(value.Nickname)
	value.AvatarURL = copyString(value.AvatarURL)
	value.LastLoginAt = copyTime(value.LastLoginAt)
	value.DeletedAt = copyTime(value.DeletedAt)
	return &value
}
func copyString(value *string) *string {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
func copyTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
func nullableString(value any) *string {
	if value == nil {
		return nil
	}
	if text, ok := value.(string); ok {
		return &text
	}
	if text, ok := value.(*string); ok {
		return copyString(text)
	}
	return nil
}
