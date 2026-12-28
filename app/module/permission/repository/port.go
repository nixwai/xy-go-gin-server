package repository

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
)

// Definition 是同步到权限存储的代码定义。
type Definition struct {
	Code         string
	Name         string
	Description  string
	Category     string
	IsAssignable bool
	IsProtected  bool
}

// Repository 持久化权限记录。
type Repository interface {
	// List 按分类和编码顺序返回全部权限。
	List(context.Context) ([]model.Permission, error)
	// FindByID 按 ID 查询权限；不存在时返回 nil。
	FindByID(context.Context, uint64) (*model.Permission, error)
	// FindByCode 按编码查询权限；不存在时返回 nil。
	FindByCode(context.Context, string) (*model.Permission, error)
	// FindByIDs 按输入顺序返回匹配的权限。
	FindByIDs(context.Context, []uint64) ([]model.Permission, error)
	// Create 保存权限定义并返回写入后的记录。
	Create(context.Context, *model.Permission) (*model.Permission, error)
	// UpdateDefinition 同步代码定义字段并返回最新记录。
	UpdateDefinition(context.Context, uint64, Definition) (*model.Permission, error)
	// SetActive 修改权限启用状态并返回最新记录。
	SetActive(context.Context, uint64, bool) (*model.Permission, error)
}
