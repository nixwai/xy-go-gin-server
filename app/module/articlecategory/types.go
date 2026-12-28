package articlecategory

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/repository"
	"gorm.io/gorm"
)

// AdminNameResolver 解析用于分类快照的管理员显示名。
type AdminNameResolver func(context.Context, string) (string, error)

// ReferencePort 检查文章领域的分类引用。
type ReferencePort interface {
	// HasCategoryReferences 判断是否有当前文章对象引用该分类。
	HasCategoryReferences(context.Context, uint64) (bool, error)
}

// Store 定义分类持久化能力。
type Store = repository.Store

// Repository 使用 GORM 持久化分类。
type Repository = repository.Repository

// MemoryRepository 为无数据库测试在内存中保存分类。
type MemoryRepository = repository.MemoryRepository

// CategoryQuery 保存分类列表筛选条件。
type CategoryQuery = dto.CategoryQuery

// CategoryOption 是分类选择器选项。
type CategoryOption = dto.CategoryOption

// OptionPage 是分类选择器分页结果。
type OptionPage = dto.OptionPage

// CategoryPage 是分类列表的分页结果。
type CategoryPage = dto.CategoryPage

// CategoryResponse 是公开分类表示。
type CategoryResponse = dto.CategoryResponse

// IDRequest 标识一个分类。
type IDRequest = dto.IDRequest

// CreateRequest 创建分类。
type CreateRequest = dto.CreateRequest

// UpdateRequest 更新选定的分类字段。
type UpdateRequest = dto.UpdateRequest

// NewRepository 创建基于 GORM 的分类仓储。
func NewRepository(db *gorm.DB) *Repository { return repository.NewRepository(db) }

// NewMemoryRepository 创建空的内存分类仓储。
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }
