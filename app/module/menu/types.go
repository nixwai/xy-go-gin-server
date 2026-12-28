package menu

import (
	"github.com/nixwai/xy-go-gin-server/app/module/menu/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/menu/repository"
)

// Request 更新菜单中可修改的展示字段。
type Request = dto.Request

// StatusRequest 是菜单启用或停用请求结构。
type StatusRequest = dto.StatusRequest

// Response 是公开的菜单项结构。
type Response = dto.Response

// ListResponse 是带包装的菜单列表响应。
type ListResponse = dto.ListResponse

// Repository 持久化菜单记录。
type Repository = repository.Repository

// GormRepository 使用 GORM 持久化菜单。
type GormRepository = repository.GormRepository

// MemoryRepository 为无数据库运行保存菜单。
type MemoryRepository = repository.MemoryRepository

// NewMemoryRepository 创建空的菜单仓储。
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }
