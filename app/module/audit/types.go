package audit

import (
	"github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/repository"
	"gorm.io/gorm"
)

// RecordInput describes an audit event supplied by a domain consumer.
type RecordInput = contract.RecordInput

// ListQuery contains the cursor and filters for audit records.
type ListQuery = dto.ListQuery

// Log is the public audit record representation.
type Log = dto.Log

// Page is a cursor page of audit records.
type Page = dto.Page

// Option is a selectable audit filter value.
type Option = dto.Option

// Options contains the supported audit filters.
type Options = dto.Options

// Cursor identifies the last record returned by a cursor page.
type Cursor = repository.Cursor

// Repository persists audit records.
type Repository = repository.Repository

// GormRepository persists audit records with GORM.
type GormRepository = repository.GormRepository

// MemoryRepository stores audit records for DB-disabled execution.
type MemoryRepository = repository.MemoryRepository

// NewGormRepository creates a GORM-backed audit repository.
func NewGormRepository(db *gorm.DB) *GormRepository { return repository.NewGormRepository(db) }

// NewMemoryRepository creates an empty audit repository.
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }
