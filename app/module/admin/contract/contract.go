package contract

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
	auditcontract "github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
)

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
	Record(context.Context, auditcontract.RecordInput) error
}

// Dependencies contains cross-domain consumers used by the administrator service.
type Dependencies struct {
	Roles     RoleLookup
	Passwords PasswordHasher
	Transport PasswordTransport
	Sessions  SessionRevoker
	Audit     AuditRecorder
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

// AdminPatch describes repository-level administrator changes.
type AdminPatch struct {
	Username     *string
	UsernameNull bool
	PasswordHash *string
	PasswordSalt *string
	IsActive     *bool
	IsActiveNull bool
	IsRoot       *bool
	IsRootNull   bool
}

// Repository persists administrator accounts and administrator-role assignments.
type Repository interface {
	FindByID(context.Context, uint64) (*model.Admin, error)
	FindByUsername(context.Context, string) (*model.Admin, error)
	FindByUsernameIncludingDeleted(context.Context, string) (*model.Admin, error)
	List(context.Context, dto.ListQuery) ([]model.Admin, int64, error)
	Create(context.Context, *model.Admin) (*model.Admin, error)
	Update(context.Context, uint64, AdminPatch) (*model.Admin, error)
	Restore(context.Context, uint64, AdminPatch) (*model.Admin, error)
	SoftDelete(context.Context, uint64) error
	CountActiveRoots(context.Context) (int64, error)
	ListRoleIDs(context.Context, uint64) ([]uint64, error)
	ListRoleIDsByAdminIDs(context.Context, []uint64) (map[uint64][]uint64, error)
	ListNonRootIDs(context.Context) ([]uint64, error)
	BindRole(context.Context, uint64, uint64) error
	UnbindRole(context.Context, uint64, uint64) error
	Transaction(context.Context, func(context.Context, Repository) error) error
}

// AuthorizationReader supplies the dynamic data returned by admin/me.
type AuthorizationReader interface {
	GetAuthorization(context.Context, string) (AuthorizationView, error)
}
