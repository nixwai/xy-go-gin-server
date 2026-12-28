package contract

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
	auditcontract "github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
)

// RoleLookup 提供管理员变更所需的角色查询能力。
type RoleLookup interface {
	// FindByID 按 ID 查询角色；不存在时返回 nil。
	FindByID(context.Context, string) (*model.Role, error)
	// FindByCode 按编码查询角色；不存在时返回 nil。
	FindByCode(context.Context, string) (*model.Role, error)
}

// PasswordHasher 对已解密的管理员密码执行哈希和校验。
type PasswordHasher interface {
	// Hash 返回密码哈希与盐，失败时返回错误。
	Hash(string) (string, string, error)
	// Verify 判断密码是否与哈希和盐匹配。
	Verify(string, string, string) bool
}

// PasswordTransport 解密 RSA 密码载荷。
type PasswordTransport interface {
	// DecryptPassword 解密 Base64 编码的 RSA-OAEP 密码密文。
	DecryptPassword(string) (string, error)
}

// PasswordHasherFuncs 将哈希与校验函数适配为 PasswordHasher。
type PasswordHasherFuncs struct {
	HashFunc   func(string) (string, string, error)
	VerifyFunc func(string, string, string) bool
}

// Hash 使用配置的哈希函数处理密码。
func (p PasswordHasherFuncs) Hash(value string) (string, string, error) { return p.HashFunc(value) }

// Verify 使用配置的校验函数检查密码。
func (p PasswordHasherFuncs) Verify(value, encodedHash, salt string) bool {
	return p.VerifyFunc(value, encodedHash, salt)
}

// SessionRevoker 使指定管理员的全部会话失效。
type SessionRevoker interface {
	// RevokeAllAdminSessions 使指定管理员的全部刷新令牌会话失效。
	RevokeAllAdminSessions(context.Context, string) error
}

// AuditRecorder 接收管理员领域的审计事件。
type AuditRecorder interface {
	// Record 写入一条审计记录。
	Record(context.Context, auditcontract.RecordInput) error
}

// Dependencies 保存管理员服务使用的外部能力依赖。
type Dependencies struct {
	Roles     RoleLookup
	Passwords PasswordHasher
	Transport PasswordTransport
	Sessions  SessionRevoker
	Audit     AuditRecorder
}

// MenuNode 是授权菜单树共用的节点结构。
type MenuNode struct {
	ID             string     `json:"id"`
	MenuKey        string     `json:"menuKey"`
	Title          string     `json:"title"`
	Path           string     `json:"path"`
	Order          int        `json:"order"`
	PermissionCode *string    `json:"permissionCode"`
	Children       []MenuNode `json:"children,omitempty"`
}

// AuthorizationView 保存管理员的动态权限和可见菜单。
type AuthorizationView struct {
	Permissions []string   `json:"permissions"`
	Menus       []MenuNode `json:"menus"`
}

// AdminPatch 描述仓储层的管理员字段变更。
type AdminPatch struct {
	Username *string
	// UsernameNull 表示将用户名显式设置为 null。
	UsernameNull bool
	PasswordHash *string
	PasswordSalt *string
	IsActive     *bool
	// IsActiveNull 表示将启用状态显式设置为 null。
	IsActiveNull bool
	IsRoot       *bool
	// IsRootNull 表示将根管理员标记显式设置为 null。
	IsRootNull bool
}

// Repository 持久化管理账号及管理员角色关联。
type Repository interface {
	// FindByID 返回未删除的管理员；不存在时返回 nil。
	FindByID(context.Context, uint64) (*model.Admin, error)
	// FindByUsername 返回未删除的管理员；不存在时返回 nil。
	FindByUsername(context.Context, string) (*model.Admin, error)
	// FindByUsernameIncludingDeleted 按用户名查询管理员，包含已软删除账号。
	FindByUsernameIncludingDeleted(context.Context, string) (*model.Admin, error)
	// List 按筛选条件分页返回管理员及总数。
	List(context.Context, dto.ListQuery) ([]model.Admin, int64, error)
	// Create 保存管理员并返回写入后的记录。
	Create(context.Context, *model.Admin) (*model.Admin, error)
	// Update 更新未删除管理员并返回最新记录。
	Update(context.Context, uint64, AdminPatch) (*model.Admin, error)
	// Restore 清除软删除标记并返回恢复后的记录。
	Restore(context.Context, uint64, AdminPatch) (*model.Admin, error)
	// SoftDelete 标记管理员已删除、停用账号并清除角色关联。
	SoftDelete(context.Context, uint64) error
	// CountActiveRoots 返回启用且未删除的根管理员数量。
	CountActiveRoots(context.Context) (int64, error)
	// ListRoleIDs 返回管理员绑定的角色 ID。
	ListRoleIDs(context.Context, uint64) ([]uint64, error)
	// ListRoleIDsByAdminIDs 按管理员 ID 分组返回角色 ID。
	ListRoleIDsByAdminIDs(context.Context, []uint64) (map[uint64][]uint64, error)
	// ListNonRootIDs 返回未删除的非根管理员 ID。
	ListNonRootIDs(context.Context) ([]uint64, error)
	// BindRole 为管理员绑定角色。
	BindRole(context.Context, uint64, uint64) error
	// UnbindRole 移除管理员角色绑定。
	UnbindRole(context.Context, uint64, uint64) error
	// Transaction 在事务中执行仓储工作。
	Transaction(context.Context, func(context.Context, Repository) error) error
}

// AuthorizationReader 提供 admin/me 所需的动态授权数据。
type AuthorizationReader interface {
	// GetAuthorization 返回管理员的动态权限与可见菜单。
	GetAuthorization(context.Context, string) (AuthorizationView, error)
}
