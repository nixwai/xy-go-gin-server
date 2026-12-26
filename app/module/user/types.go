package user

import (
	"context"

	auditcontract "github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
	userdto "github.com/nixwai/xy-go-gin-server/app/module/user/dto"
	userrepo "github.com/nixwai/xy-go-gin-server/app/module/user/repository"
	"gorm.io/gorm"
)

// CreateInput is the user creation input shared with authentication.
type CreateInput = userdto.CreateInput

// WechatIdentityInput is the WeChat upsert input shared with authentication.
type WechatIdentityInput = userdto.WechatIdentityInput

// ListQuery contains filters and pagination for administrator user management.
type ListQuery = userdto.ListQuery

// UpdateRequest contains administrator-editable user fields.
type UpdateRequest = userdto.UpdateRequest

// UserResponse is the public user representation returned by profile and management APIs.
type UserResponse = userdto.UserResponse

// ProfileResponse is the current user's public profile.
type ProfileResponse = userdto.ProfileResponse

// Page contains a page of management records.
type Page = userdto.Page

// AuditEvent is the narrow audit payload emitted after a user update.
type AuditEvent = auditcontract.RecordInput

// Auditor receives redacted user-domain audit events.
type Auditor interface {
	Record(ctx context.Context, event auditcontract.RecordInput) error
}

// Repository persists users.
type Repository = userrepo.Repository

// GormRepository persists users with GORM.
type GormRepository = userrepo.GormRepository

// MemoryRepository stores users for DB-disabled mode and tests.
type MemoryRepository = userrepo.MemoryRepository

// NewGormRepository constructs a GORM-backed user repository.
func NewGormRepository(db *gorm.DB) *GormRepository { return userrepo.NewGormRepository(db) }

// NewMemoryRepository constructs an empty user repository.
func NewMemoryRepository() *MemoryRepository { return userrepo.NewMemoryRepository() }
