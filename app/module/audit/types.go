package audit

import (
	"github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/repository"
	"gorm.io/gorm"
)

// RecordInput 描述业务领域提交的审计事件。
type RecordInput = contract.RecordInput

// ListQuery 保存审计记录的游标和筛选条件。
type ListQuery = dto.ListQuery

// Log 是公开的审计记录表示。
type Log = dto.Log

// Page 是审计记录的游标分页结果。
type Page = dto.Page

// Option 是可选的审计筛选项。
type Option = dto.Option

// Options 保存审计支持的筛选项。
type Options = dto.Options

// Cursor 标识游标分页最后返回的记录位置。
type Cursor = repository.Cursor

// Repository 持久化审计记录。
type Repository = repository.Repository

// GormRepository 使用 GORM 持久化审计记录。
type GormRepository = repository.GormRepository

// MemoryRepository 为无数据库运行保存审计记录。
type MemoryRepository = repository.MemoryRepository

// NewGormRepository 创建基于 GORM 的审计仓储。
func NewGormRepository(db *gorm.DB) *GormRepository { return repository.NewGormRepository(db) }

// NewMemoryRepository 创建空的审计仓储。
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }
