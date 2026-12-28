package repository

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/role/dto"
)

// Repository 持久化角色及角色权限关联。
type Repository interface {
	// List 按筛选条件分页返回未删除角色及权限投影。
	List(context.Context, dto.ListQuery) ([]model.Role, int64, error)
	// FindByID 返回未删除角色及权限投影；不存在时返回 nil。
	FindByID(context.Context, uint64) (*model.Role, error)
	// FindByIDs 按输入顺序返回未删除角色及权限投影。
	FindByIDs(context.Context, []uint64) ([]model.Role, error)
	// FindByCode 按编码返回未删除角色及权限投影；不存在时返回 nil。
	FindByCode(context.Context, string) (*model.Role, error)
	// FindByCodeIncludingDeleted 按编码查询角色，包含已软删除记录。
	FindByCodeIncludingDeleted(context.Context, string) (*model.Role, error)
	// Create 创建角色并返回写入后的记录。
	Create(context.Context, *model.Role) (*model.Role, error)
	// Update 更新未删除角色并返回最新记录。
	Update(context.Context, uint64, map[string]any) (*model.Role, error)
	// Restore 清除软删除标记并返回恢复后的记录。
	Restore(context.Context, uint64, map[string]any) (*model.Role, error)
	// SoftDelete 标记角色已删除、停用并移除权限及管理员角色关联。
	SoftDelete(context.Context, uint64) error
	// BindPermissions 为角色批量写入权限关联。
	BindPermissions(context.Context, uint64, []uint64) error
	// UnbindPermissions 批量移除角色权限关联。
	UnbindPermissions(context.Context, uint64, []uint64) error
}
