package admin

import (
	"context"
	"regexp"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,64}$`)

// RoleLookup resolves roles needed by administrator mutations.
type RoleLookup interface {
	FindByID(context.Context, string) (*model.Role, error)
	FindByCode(context.Context, string) (*model.Role, error)
}

// PasswordHasher hashes and verifies already decrypted administrator passwords.
type PasswordHasher interface {
	Hash(string) (string, string, error)
	Verify(string, string, string) bool
}

// PasswordTransport decrypts RSA password payloads at the HTTP boundary.
type PasswordTransport interface {
	DecryptPassword(string) (string, error)
}

// PasswordHasherFuncs adapts security package functions to PasswordHasher.
type PasswordHasherFuncs struct {
	HashFunc   func(string) (string, string, error)
	VerifyFunc func(string, string, string) bool
}

// Hash hashes a password through HashFunc.
func (p PasswordHasherFuncs) Hash(value string) (string, string, error) { return p.HashFunc(value) }

// Verify checks a password through VerifyFunc.
func (p PasswordHasherFuncs) Verify(value, encodedHash, salt string) bool {
	return p.VerifyFunc(value, encodedHash, salt)
}

// SessionRevoker invalidates all sessions owned by an administrator.
type SessionRevoker interface {
	RevokeAllAdminSessions(context.Context, string) error
}

// AuditRecorder accepts audit events from the administrator domain.
type AuditRecorder interface {
	Record(context.Context, audit.RecordInput) error
}

// Dependencies contains cross-domain consumers used by the administrator service.
type Dependencies struct {
	Roles     RoleLookup
	Passwords PasswordHasher
	Transport PasswordTransport
	Sessions  SessionRevoker
	Audit     AuditRecorder
}

// ListQuery contains administrator list filters and page settings.
type ListQuery struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"pageSize" json:"pageSize"`
	ID       string `form:"id" json:"id"`
	Username string `form:"username" json:"username"`
	IsActive *bool  `form:"isActive" json:"isActive"`
	IsRoot   *bool  `form:"isRoot" json:"isRoot"`
}

// CreateInput contains administrator creation data after password transport decryption.
type CreateInput struct {
	Username        string
	Password        string
	IsRoot          bool
	CurrentPassword string
}

// UpdateInput contains administrator fields that may be changed.
type UpdateInput struct {
	ID              string
	Username        *string
	Password        string
	IsActive        *bool
	IsRoot          *bool
	CurrentPassword string
}

// PublicAdmin is the administrator response without password material.
type PublicAdmin struct {
	ID        string   `json:"id"`
	Username  string   `json:"username"`
	IsActive  bool     `json:"isActive"`
	IsRoot    bool     `json:"isRoot"`
	RoleIDs   []string `json:"roleIds"`
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
}

// ListResult is a page of public administrator records.
type ListResult struct {
	Items           []PublicAdmin `json:"items"`
	Total           int64         `json:"total"`
	Page            int           `json:"page"`
	PageSize        int           `json:"pageSize"`
	TotalPages      int           `json:"totalPages"`
	HasNextPage     bool          `json:"hasNextPage"`
	HasPreviousPage bool          `json:"hasPreviousPage"`
}

// MenuNode is the shared response shape for an authorization menu tree.
type MenuNode struct {
	ID             string     `json:"id"`
	MenuKey        string     `json:"menuKey"`
	Title          string     `json:"title"`
	Path           string     `json:"path"`
	Order          int        `json:"order"`
	PermissionCode *string    `json:"permissionCode"`
	Children       []MenuNode `json:"children,omitempty"`
}

// AuthorizationView contains dynamic permissions and visible menus for an administrator.
type AuthorizationView struct {
	Permissions []string   `json:"permissions"`
	Menus       []MenuNode `json:"menus"`
}

// MeResponse combines the administrator profile and authorization data.
type MeResponse struct {
	PublicAdmin
	AuthorizationView
}

// AdminPatch describes repository-level administrator changes.
type AdminPatch struct {
	Username     *string
	PasswordHash *string
	PasswordSalt *string
	IsActive     *bool
	IsRoot       *bool
}

// Repository persists administrator accounts and administrator-role assignments.
type Repository interface {
	FindByID(context.Context, uint64) (*model.Admin, error)
	FindByUsername(context.Context, string) (*model.Admin, error)
	List(context.Context, ListQuery) ([]model.Admin, int64, error)
	Create(context.Context, *model.Admin) (*model.Admin, error)
	Update(context.Context, uint64, AdminPatch) (*model.Admin, error)
	SoftDelete(context.Context, uint64) error
	CountActiveRoots(context.Context) (int64, error)
	ListRoleIDs(context.Context, uint64) ([]uint64, error)
	ListRoleIDsByAdminIDs(context.Context, []uint64) (map[uint64][]uint64, error)
	ListNonRootIDs(context.Context) ([]uint64, error)
	BindRole(context.Context, uint64, uint64) error
	UnbindRole(context.Context, uint64, uint64) error
}

// Service manages administrator accounts and their role assignments.
type Service struct {
	repository Repository
	deps       Dependencies
}

// AuthorizationReader supplies the dynamic data returned by admin/me.
type AuthorizationReader interface {
	GetAuthorization(context.Context, string) (AuthorizationView, error)
}

// CreateRequest is the transport request for administrator creation.
type CreateRequest struct {
	Username        string `json:"username" binding:"required"`
	Password        string `json:"password" binding:"required"`
	IsRoot          bool   `json:"isRoot"`
	CurrentPassword string `json:"currentPassword"`
}

// UpdateRequest is the transport request for administrator updates.
type UpdateRequest struct {
	ID              string  `json:"id" binding:"required"`
	Username        *string `json:"username"`
	Password        string  `json:"password"`
	IsActive        *bool   `json:"isActive"`
	IsRoot          *bool   `json:"isRoot"`
	CurrentPassword string  `json:"currentPassword"`
}

// ResetPasswordRequest is the transport request for administrator password resets.
type ResetPasswordRequest struct {
	ID              string `json:"id" binding:"required"`
	Password        string `json:"password" binding:"required"`
	CurrentPassword string `json:"currentPassword" binding:"required"`
}

// SoftDeleteRequest is the transport request for administrator deletion.
type SoftDeleteRequest struct {
	ID              string `json:"id" binding:"required"`
	CurrentPassword string `json:"currentPassword" binding:"required"`
}

// RoleBindingRequest is the transport request for administrator-role changes.
type RoleBindingRequest struct {
	AdminID string `json:"adminId" binding:"required"`
	RoleID  string `json:"roleId" binding:"required"`
}
