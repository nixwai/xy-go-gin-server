package repository

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
)

// Repository 持久化菜单记录。
type Repository interface {
	// List 返回全部菜单。
	List(context.Context) ([]model.Menu, error)
	// FindByID 按 ID 查询菜单；不存在时返回 nil。
	FindByID(context.Context, uint64) (*model.Menu, error)
	// FindByMenuKey 按 menu_key 查询菜单；不存在时返回 nil。
	FindByMenuKey(context.Context, string) (*model.Menu, error)
	// Create 创建菜单并返回写入后的记录。
	Create(context.Context, *model.Menu) (*model.Menu, error)
	// Update 更新菜单字段并返回最新记录。
	Update(context.Context, uint64, map[string]any) (*model.Menu, error)
}
