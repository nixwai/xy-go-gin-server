package model

import "time"

// Role 保存 RBAC 角色及其当前权限投影。
type Role struct {
	ID          uint64     `gorm:"primaryKey;autoIncrement;type:bigint unsigned" json:"id"`
	Code        string     `gorm:"size:64;not null;uniqueIndex:uk_role_code" json:"code"`
	Name        string     `gorm:"size:128;not null" json:"name"`
	Description *string    `gorm:"size:255" json:"description"`
	IsActive    bool       `gorm:"not null;default:true" json:"isActive"`
	IsSystem    bool       `gorm:"column:is_system;not null;default:false" json:"isSystem"`
	IsProtected bool       `gorm:"column:is_protected;not null;default:false" json:"isProtected"`
	DeletedAt   *time.Time `gorm:"column:deleted_at;index" json:"-"`
	CreatedAt   time.Time  `gorm:"column:gmt_create;autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time  `gorm:"column:gmt_modified;autoUpdateTime" json:"updatedAt"`
	// PermissionIDs 是角色当前权限的只读投影，不存储在 role 表。
	PermissionIDs []uint64 `gorm:"-" json:"permissionIds"`
}

// TableName 返回角色表名。
func (Role) TableName() string { return "role" }

// Permission 保存已注册的动态权限。
type Permission struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement;type:bigint unsigned" json:"id"`
	Code         string    `gorm:"size:128;not null;uniqueIndex:uk_permission_code" json:"code"`
	Name         string    `gorm:"size:128;not null" json:"name"`
	Description  *string   `gorm:"size:255" json:"description"`
	Category     string    `gorm:"size:64;not null" json:"category"`
	IsAssignable bool      `gorm:"column:is_assignable;not null;default:true" json:"isAssignable"`
	IsProtected  bool      `gorm:"column:is_protected;not null;default:false" json:"isProtected"`
	IsActive     bool      `gorm:"not null;default:true" json:"isActive"`
	CreatedAt    time.Time `gorm:"column:gmt_create;autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"column:gmt_modified;autoUpdateTime" json:"updatedAt"`
}

// TableName 返回权限表名。
func (Permission) TableName() string { return "permission" }

// Menu 保存已注册的导航菜单项。
type Menu struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement;type:bigint unsigned" json:"id"`
	MenuKey        string    `gorm:"column:menu_key;size:128;not null;uniqueIndex:uk_menu_menu_key" json:"menuKey"`
	ParentKey      *string   `gorm:"column:parent_key;size:128;index:idx_menu_parent_key" json:"parentKey"`
	Title          string    `gorm:"size:128;not null" json:"title"`
	Path           string    `gorm:"size:255;not null" json:"path"`
	Order          int       `gorm:"column:order;not null;default:0" json:"order"`
	PermissionCode *string   `gorm:"column:permission_code;size:128" json:"permissionCode"`
	IsRootOnly     bool      `gorm:"column:is_root_only;not null;default:false" json:"isRootOnly"`
	IsActive       bool      `gorm:"not null;default:true" json:"isActive"`
	CreatedAt      time.Time `gorm:"column:gmt_create;autoCreateTime" json:"createdAt"`
	UpdatedAt      time.Time `gorm:"column:gmt_modified;autoUpdateTime" json:"updatedAt"`
}

// TableName 返回菜单表名。
func (Menu) TableName() string { return "menu" }

// AdminRoleAssignment 关联管理员与角色。
type AdminRoleAssignment struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement;type:bigint unsigned" json:"id"`
	AdminID   uint64    `gorm:"column:admin_id;not null;uniqueIndex:uk_admin_role_assignment_admin_id_role_id,priority:1" json:"adminId"`
	RoleID    uint64    `gorm:"column:role_id;not null;uniqueIndex:uk_admin_role_assignment_admin_id_role_id,priority:2;index:idx_admin_role_assignment_role_id" json:"roleId"`
	CreatedAt time.Time `gorm:"column:gmt_create;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:gmt_modified;autoUpdateTime" json:"updatedAt"`
}

// TableName 返回管理员角色关联表名。
func (AdminRoleAssignment) TableName() string { return "admin_role_assignment" }

// RolePermissionAssignment 关联角色与权限。
type RolePermissionAssignment struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement;type:bigint unsigned" json:"id"`
	RoleID       uint64    `gorm:"column:role_id;not null;uniqueIndex:uk_role_permission_assignment_role_id_permission_id,priority:1" json:"roleId"`
	PermissionID uint64    `gorm:"column:permission_id;not null;uniqueIndex:uk_role_permission_assignment_role_id_permission_id,priority:2;index:idx_role_permission_assignment_permission_id" json:"permissionId"`
	CreatedAt    time.Time `gorm:"column:gmt_create;autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"column:gmt_modified;autoUpdateTime" json:"updatedAt"`
}

// TableName 返回角色权限关联表名。
func (RolePermissionAssignment) TableName() string { return "role_permission_assignment" }
