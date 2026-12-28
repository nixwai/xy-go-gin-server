package permission

import (
	"github.com/nixwai/xy-go-gin-server/app/module/permission/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/permission/repository"
)

// Definition is the code-owned description synchronized into permission storage.
type Definition = repository.Definition

// Repository persists permission records.
type Repository = repository.Repository

// MemoryRepository stores permissions for DB-disabled execution.
type MemoryRepository = repository.MemoryRepository

// PermissionResponse is the public permission catalog item without persistence timestamps.
type PermissionResponse = dto.PermissionResponse

// Group groups permission records by their registered category.
type Group = dto.Group

// StatusRequest identifies one permission for activation or deactivation.
type StatusRequest = dto.StatusRequest

// NewMemoryRepository creates an empty permission repository.
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }
