package user

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
	"gorm.io/gorm"
)

// CreateInput is the user creation input shared with authentication.
type CreateInput = auth.UserCreateInput

// WechatIdentityInput is the WeChat upsert input shared with authentication.
type WechatIdentityInput = auth.WechatIdentityInput

// ListQuery contains filters and pagination for administrator user management.
type ListQuery struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"pageSize" json:"pageSize"`
	ID       string `form:"id" json:"id"`
	OpenID   string `form:"openId" json:"openId"`
	UnionID  string `form:"unionId" json:"unionId"`
	Nickname string `form:"nickname" json:"nickname"`
	IsActive *bool  `form:"isActive" json:"isActive"`
}

// UpdateRequest contains administrator-editable user fields.
type UpdateRequest struct {
	ID        string                `json:"id"`
	Nickname  ginext.NullableString `json:"nickname"`
	AvatarURL ginext.NullableString `json:"avatarUrl"`
	IsActive  ginext.NullableBool   `json:"isActive"`
}

// AuditEvent is the narrow audit payload emitted after a user update.
type AuditEvent = audit.RecordInput

// Auditor receives redacted user-domain audit events.
type Auditor interface {
	Record(ctx context.Context, event audit.RecordInput) error
}

// UserResponse is the public user representation returned by profile and management APIs.
type UserResponse struct {
	ID          string  `json:"id"`
	OpenID      *string `json:"openId"`
	UnionID     *string `json:"unionId"`
	Nickname    *string `json:"nickname"`
	AvatarURL   *string `json:"avatarUrl"`
	IsActive    bool    `json:"isActive"`
	LastLoginAt *string `json:"lastLoginAt"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

// ProfileResponse is the current user's public profile.
type ProfileResponse struct {
	ID        string  `json:"id"`
	Nickname  *string `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
	IsActive  bool    `json:"isActive"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

// Page contains a page of management records.
type Page struct {
	Items           []UserResponse `json:"items"`
	Total           int64          `json:"total"`
	Page            int            `json:"page"`
	PageSize        int            `json:"pageSize"`
	TotalPages      int            `json:"totalPages"`
	HasNextPage     bool           `json:"hasNextPage"`
	HasPreviousPage bool           `json:"hasPreviousPage"`
}

// Repository persists users.
type Repository interface {
	FindByID(ctx context.Context, id string) (*model.User, error)
	FindByOpenID(ctx context.Context, openID string) (*model.User, error)
	Create(ctx context.Context, input CreateInput) (*model.User, error)
	UpsertWechat(ctx context.Context, input WechatIdentityInput) (*model.User, error)
	List(ctx context.Context, query ListQuery) ([]model.User, int64, error)
	Update(ctx context.Context, id string, changes map[string]any) (*model.User, error)
}

// Service manages user profiles, WeChat identities, and administrator user operations.
type Service struct {
	repository Repository
	auditor    Auditor
}

// NewService creates a GORM-backed service or an in-memory service when db is nil.
func NewService(db *gorm.DB, auditor Auditor) *Service {
	if db == nil {
		return NewServiceWithRepository(NewMemoryRepository(), auditor)
	}
	return NewServiceWithRepository(NewGormRepository(db), auditor)
}

// NewServiceWithRepository creates a service with an explicit repository.
func NewServiceWithRepository(repository Repository, auditor Auditor) *Service {
	return &Service{repository: repository, auditor: auditor}
}

// Handler exposes user HTTP endpoints.
type Handler struct {
	service *Service
}
