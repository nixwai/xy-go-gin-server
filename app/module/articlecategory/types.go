package articlecategory

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/repository"
	"gorm.io/gorm"
)

// AdminNameResolver resolves an administrator display name for category snapshots.
type AdminNameResolver func(context.Context, string) (string, error)

// ReferencePort checks references owned by the article domain.
type ReferencePort interface {
	HasCategoryReferences(context.Context, uint64) (bool, error)
}

// Store defines category persistence.
type Store = repository.Store

// Repository persists categories with GORM.
type Repository = repository.Repository

// MemoryRepository stores categories in memory for DB-disabled tests.
type MemoryRepository = repository.MemoryRepository

// CategoryQuery contains category list filters.
type CategoryQuery = dto.CategoryQuery

// CategoryOption is a category selector value.
type CategoryOption = dto.CategoryOption

// OptionPage is the category selector page.
type OptionPage = dto.OptionPage

// CategoryPage is the category list response.
type CategoryPage = dto.CategoryPage

// CategoryResponse is the public category representation.
type CategoryResponse = dto.CategoryResponse

// IDRequest identifies a category.
type IDRequest = dto.IDRequest

// CreateRequest creates a category.
type CreateRequest = dto.CreateRequest

// UpdateRequest updates selected category fields.
type UpdateRequest = dto.UpdateRequest

// NewRepository creates a GORM category repository.
func NewRepository(db *gorm.DB) *Repository { return repository.NewRepository(db) }

// NewMemoryRepository creates an empty in-memory category repository.
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }
