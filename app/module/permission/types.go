package permission

import (
	"github.com/nixwai/xy-go-gin-server/app/module/permission/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/permission/repository"
)

// Definition 是同步到权限存储的代码定义。
type Definition = repository.Definition

// Repository 持久化权限记录。
type Repository = repository.Repository

// MemoryRepository 为无数据库运行保存权限。
type MemoryRepository = repository.MemoryRepository

// PermissionResponse 是不含持久化时间字段的公开权限目录项。
type PermissionResponse = dto.PermissionResponse

// Group 按注册分类归组权限记录。
type Group = dto.Group

// StatusRequest 标识要启用或停用的权限。
type StatusRequest = dto.StatusRequest

// NewMemoryRepository 创建空的权限仓储。
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }
