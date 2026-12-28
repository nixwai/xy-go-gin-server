package user

import (
	"context"

	auditcontract "github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
	userdto "github.com/nixwai/xy-go-gin-server/app/module/user/dto"
	userrepo "github.com/nixwai/xy-go-gin-server/app/module/user/repository"
	"gorm.io/gorm"
)

// CreateInput 是认证共用的用户创建输入。
type CreateInput = userdto.CreateInput

// WechatIdentityInput 是认证共用的微信身份写入输入。
type WechatIdentityInput = userdto.WechatIdentityInput

// ListQuery 保存管理员用户管理列表的筛选和分页参数。
type ListQuery = userdto.ListQuery

// UpdateRequest 保存管理员可编辑的用户字段。
type UpdateRequest = userdto.UpdateRequest

// UserResponse 是资料和管理接口返回的公开用户表示。
type UserResponse = userdto.UserResponse

// ProfileResponse 是当前用户的公开资料。
type ProfileResponse = userdto.ProfileResponse

// Page 保存一页用户管理记录。
type Page = userdto.Page

// AuditEvent 是用户更新后发出的精简审计载荷。
type AuditEvent = auditcontract.RecordInput

// Auditor 接收已脱敏的用户领域审计事件。
type Auditor interface {
	// Record 写入一条用户领域审计事件。
	Record(ctx context.Context, event auditcontract.RecordInput) error
}

// Repository 持久化用户数据。
type Repository = userrepo.Repository

// GormRepository 使用 GORM 持久化用户。
type GormRepository = userrepo.GormRepository

// MemoryRepository 为无数据库模式和测试保存用户。
type MemoryRepository = userrepo.MemoryRepository

// NewGormRepository 创建基于 GORM 的用户仓储。
func NewGormRepository(db *gorm.DB) *GormRepository { return userrepo.NewGormRepository(db) }

// NewMemoryRepository 创建空的用户仓储。
func NewMemoryRepository() *MemoryRepository { return userrepo.NewMemoryRepository() }
