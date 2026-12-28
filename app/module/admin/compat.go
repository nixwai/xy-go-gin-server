package admin

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/repository"
	adminservice "github.com/nixwai/xy-go-gin-server/app/module/admin/service"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/transport"
	"gorm.io/gorm"
)

// RoleLookup 提供管理员变更所需的角色查询能力。
type RoleLookup = contract.RoleLookup

// PasswordHasher 对已解密的管理员密码执行哈希和校验。
type PasswordHasher = contract.PasswordHasher

// PasswordTransport 解密 RSA 密码载荷。
type PasswordTransport = contract.PasswordTransport

// PasswordHasherFuncs 将哈希与校验函数适配为 PasswordHasher。
type PasswordHasherFuncs = contract.PasswordHasherFuncs

// SessionRevoker 使指定管理员的全部会话失效。
type SessionRevoker = contract.SessionRevoker

// AuditRecorder 接收管理员领域的审计事件。
type AuditRecorder = contract.AuditRecorder

// Dependencies 保存管理员服务使用的外部能力依赖。
type Dependencies = contract.Dependencies

// ListQuery 保存管理员列表筛选条件和分页参数。
type ListQuery = dto.ListQuery

// CreateInput 保存密码解密后的管理员创建数据。
type CreateInput = dto.CreateInput

// UpdateInput 保存管理员可更新字段。
type UpdateInput = dto.UpdateInput

// PublicAdmin 是不含口令材料的公开管理员表示。
type PublicAdmin = dto.PublicAdmin

// ListResult 是公开管理员记录的分页结果。
type ListResult = dto.ListResult

// MenuNode 是授权菜单树共用的节点结构。
type MenuNode = contract.MenuNode

// AuthorizationView 保存管理员的动态权限和可见菜单。
type AuthorizationView = contract.AuthorizationView

// MeResponse 合并管理员资料与授权数据。
type MeResponse = transport.MeResponse

// AdminPatch 描述仓储层的管理员字段变更。
type AdminPatch = contract.AdminPatch

// Repository 持久化管理账号及管理员角色关联。
type Repository = contract.Repository

// Service 管理管理员账号及其角色绑定。
type Service = adminservice.Service

// AuthorizationReader 提供 admin/me 所需的动态授权数据。
type AuthorizationReader = contract.AuthorizationReader

// CreateRequest 是管理员创建接口的请求结构。
type CreateRequest = dto.CreateRequest

// UpdateRequest 是管理员更新接口的请求结构。
type UpdateRequest = dto.UpdateRequest

// ResetPasswordRequest 是管理员重置密码接口的请求结构。
type ResetPasswordRequest = dto.ResetPasswordRequest

// SoftDeleteRequest 是管理员删除接口的请求结构。
type SoftDeleteRequest = dto.SoftDeleteRequest

// RoleBindingRequest 是管理员角色变更接口的请求结构。
type RoleBindingRequest = dto.RoleBindingRequest

// MemoryRepository 为无数据库运行和测试保存管理员数据。
type MemoryRepository = repository.MemoryRepository

// GormRepository 使用 GORM 持久化管理员账号。
type GormRepository = repository.GormRepository

// NewMemoryRepository 创建空的内存管理员仓储。
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }

// NewGormRepository 创建基于 GORM 的管理员仓储。
func NewGormRepository(db *gorm.DB) *GormRepository { return repository.NewGormRepository(db) }

// NewService 创建管理员服务；db 为 nil 时使用内存仓储，否则使用 GORM 仓储。
func NewService(db *gorm.DB, deps Dependencies) *Service {
	var repo Repository
	if db == nil {
		repo = NewMemoryRepository()
	} else {
		repo = NewGormRepository(db)
	}
	return adminservice.New(repo, deps)
}

// NewServiceWithRepository 使用显式仓储创建管理员服务。
func NewServiceWithRepository(repo Repository, deps Dependencies) *Service {
	return adminservice.New(repo, deps)
}

// RegisterRoutes 注册八个管理员 HTTP 端点。
func RegisterRoutes(router gin.IRouter, svc *Service, authorization AuthorizationReader, guard middleware.Guard) {
	transport.RegisterRoutes(router, svc, authorization, guard)
}
