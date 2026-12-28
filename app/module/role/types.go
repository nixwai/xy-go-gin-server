package role

import (
	"github.com/nixwai/xy-go-gin-server/app/module/role/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/role/repository"
	"gorm.io/gorm"
)

// ListQuery 保存角色筛选条件和分页参数。
type ListQuery = dto.ListQuery

// CreateInput 保存角色创建字段。
type CreateInput = dto.CreateInput

// UpdateInput 保存可修改的角色字段。
type UpdateInput = dto.UpdateInput

// BindingInput 保存角色 ID 和权限 ID 列表。
type BindingInput = dto.BindingInput

// Response 是公开的角色表示。
type Response = dto.Response

// Page 是公开角色的分页结果。
type Page = dto.Page

// CreateRequest 是角色创建接口的请求结构。
type CreateRequest = dto.CreateRequest

// UpdateRequest 是角色更新接口的请求结构。
type UpdateRequest = dto.UpdateRequest

// IDRequest 标识一个角色。
type IDRequest = dto.IDRequest

// Repository 持久化角色及角色权限关联。
type Repository = repository.Repository

// GormRepository 使用 GORM 持久化角色和权限。
type GormRepository = repository.GormRepository

// MemoryRepository 为无数据库运行保存角色。
type MemoryRepository = repository.MemoryRepository

// MemoryRepositoryLocal 是 MemoryRepository 的类型别名。
type MemoryRepositoryLocal = MemoryRepository

// NewGormRepository 创建基于 GORM 的角色仓储。
func NewGormRepository(db *gorm.DB) *GormRepository { return repository.NewGormRepository(db) }

// NewMemoryRepository 创建空的角色仓储。
func NewMemoryRepository() *MemoryRepositoryLocal { return repository.NewMemoryRepository() }
