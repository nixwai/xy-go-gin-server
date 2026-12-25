package admin

import (
	"context"
	"encoding/base64"
	"regexp"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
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

// Validate checks administrator list filter lengths.
func (q ListQuery) Validate() error {
	if len([]rune(q.ID)) > 64 || len([]rune(q.Username)) > 64 {
		return badRequest("管理员查询参数过长")
	}
	return nil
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
	UsernameSet     bool
	UsernameNull    bool
	Password        string
	IsActive        *bool
	IsActiveSet     bool
	IsActiveNull    bool
	IsRoot          *bool
	IsRootSet       bool
	IsRootNull      bool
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
	List(context.Context, ListQuery) ([]model.Admin, int64, error)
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
	Username        string                `json:"username" binding:"required"`
	Password        string                `json:"password" binding:"required"`
	IsRoot          bool                  `json:"isRoot"`
	CurrentPassword ginext.NullableString `json:"currentPassword"`
}

// UpdateRequest is the transport request for administrator updates.
type UpdateRequest struct {
	ID              string                `json:"id" binding:"required"`
	Username        ginext.NullableString `json:"username"`
	Password        ginext.NullableString `json:"password"`
	IsActive        ginext.NullableBool   `json:"isActive"`
	IsRoot          ginext.NullableBool   `json:"isRoot"`
	CurrentPassword ginext.NullableString `json:"currentPassword"`
}

// ResetPasswordRequest is the transport request for administrator password resets.
type ResetPasswordRequest struct {
	ID              string `json:"id" binding:"required"`
	Password        string `json:"password" binding:"required"`
	CurrentPassword string `json:"currentPassword" binding:"required"`
}

// SoftDeleteRequest is the transport request for administrator deletion.
type SoftDeleteRequest struct {
	ID              string                `json:"id" binding:"required"`
	CurrentPassword ginext.NullableString `json:"currentPassword"`
}

// RoleBindingRequest is the transport request for administrator-role changes.
type RoleBindingRequest struct {
	AdminID string `json:"adminId"`
	RoleID  string `json:"roleId"`
}

// Validate checks administrator creation input.
func (r CreateRequest) Validate() error {
	if err := validateUsername(r.Username); err != nil {
		return err
	}
	if r.Password == "" {
		return badRequest("密码不能为空")
	}
	if err := validateEncodedPassword(r.Password, "密码密文必须是 Base64 字符串"); err != nil {
		return err
	}
	return validateOptionalEncodedPassword(r.CurrentPassword, "当前密码密文必须是 Base64 字符串")
}

// Validate checks administrator update input.
func (r UpdateRequest) Validate() error {
	if r.ID == "" {
		return badRequest("ID 不能为空")
	}
	if r.Username.Set && r.Username.Value != nil {
		if err := validateUsername(*r.Username.Value); err != nil {
			return err
		}
	}
	if err := validateOptionalEncodedPassword(r.Password, "密码密文必须是 Base64 字符串"); err != nil {
		return err
	}
	return validateOptionalEncodedPassword(r.CurrentPassword, "当前密码密文必须是 Base64 字符串")
}

// Validate checks password reset input.
func (r ResetPasswordRequest) Validate() error {
	if r.ID == "" {
		return badRequest("ID 不能为空")
	}
	if r.Password == "" || r.CurrentPassword == "" {
		return badRequest("密码不能为空")
	}
	if err := validateEncodedPassword(r.Password, "密码密文必须是 Base64 字符串"); err != nil {
		return err
	}
	return validateEncodedPassword(r.CurrentPassword, "当前密码密文必须是 Base64 字符串")
}

// Validate checks soft-delete input; currentPassword is optional at the DTO boundary.
func (r SoftDeleteRequest) Validate() error {
	if r.ID == "" {
		return badRequest("ID 不能为空")
	}
	return validateOptionalEncodedPassword(r.CurrentPassword, "当前密码密文必须是 Base64 字符串")
}

// Validate checks role binding input.
func (r RoleBindingRequest) Validate() error {
	if r.AdminID == "" || r.RoleID == "" {
		return badRequest("管理员 ID 和角色 ID 不能为空")
	}
	return nil
}

func validateEncodedPassword(value, message string) error {
	if value == "" {
		return nil
	}
	if len(value) > 512 {
		return badRequest("密码密文过长")
	}
	if _, err := base64.StdEncoding.DecodeString(value); err != nil {
		return badRequest(message)
	}
	return nil
}

func validateOptionalEncodedPassword(value ginext.NullableString, message string) error {
	if !value.Set || value.Value == nil {
		return nil
	}
	return validateEncodedPassword(*value.Value, message)
}
