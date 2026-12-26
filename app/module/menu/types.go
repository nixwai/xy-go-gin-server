package menu

import (
	"github.com/nixwai/xy-go-gin-server/app/module/menu/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/menu/repository"
)

// Request updates mutable menu display fields.
type Request = dto.Request

// StatusRequest is the menu enable/disable request DTO.
type StatusRequest = dto.StatusRequest

// Response is the public menu item shape.
type Response = dto.Response

// ListResponse is the wrapped menu list response.
type ListResponse = dto.ListResponse

// Repository persists menu records.
type Repository = repository.Repository

// GormRepository persists menus with GORM.
type GormRepository = repository.GormRepository

// MemoryRepository stores menus for DB-disabled execution.
type MemoryRepository = repository.MemoryRepository

// NewMemoryRepository creates an empty menu repository.
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }
