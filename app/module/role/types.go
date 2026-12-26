package role

import (
	"github.com/nixwai/xy-go-gin-server/app/module/role/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/role/repository"
	"gorm.io/gorm"
)

// ListQuery contains role filters and page settings.
type ListQuery = dto.ListQuery

// CreateInput contains role creation fields.
type CreateInput = dto.CreateInput

// UpdateInput contains mutable role fields.
type UpdateInput = dto.UpdateInput

// BindingInput contains a role and permission ID list.
type BindingInput = dto.BindingInput

// Response is the public role representation.
type Response = dto.Response

// Page is a page of public roles.
type Page = dto.Page

// CreateRequest is the transport request for role creation.
type CreateRequest = dto.CreateRequest

// UpdateRequest is the transport request for role updates.
type UpdateRequest = dto.UpdateRequest

// IDRequest identifies a role.
type IDRequest = dto.IDRequest

// Repository persists roles and role-permission assignments.
type Repository = repository.Repository

// GormRepository persists roles and permissions with GORM.
type GormRepository = repository.GormRepository

// MemoryRepository stores roles for DB-disabled execution.
type MemoryRepository = repository.MemoryRepository

// MemoryRepositoryLocal preserves the pre-refactor exported memory repository name.
type MemoryRepositoryLocal = MemoryRepository

// NewGormRepository creates a GORM-backed role repository.
func NewGormRepository(db *gorm.DB) *GormRepository { return repository.NewGormRepository(db) }

// NewMemoryRepository creates an empty role repository.
func NewMemoryRepository() *MemoryRepositoryLocal { return repository.NewMemoryRepository() }
