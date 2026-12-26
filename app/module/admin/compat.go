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

// RoleLookup resolves roles needed by administrator mutations.
type RoleLookup = contract.RoleLookup

// PasswordHasher hashes and verifies already decrypted administrator passwords.
type PasswordHasher = contract.PasswordHasher

// PasswordTransport decrypts RSA password payloads at the HTTP boundary.
type PasswordTransport = contract.PasswordTransport

// PasswordHasherFuncs adapts security package functions to PasswordHasher.
type PasswordHasherFuncs = contract.PasswordHasherFuncs

// SessionRevoker invalidates all sessions owned by an administrator.
type SessionRevoker = contract.SessionRevoker

// AuditRecorder accepts audit events from the administrator domain.
type AuditRecorder = contract.AuditRecorder

// Dependencies contains cross-domain consumers used by the administrator service.
type Dependencies = contract.Dependencies

// ListQuery contains administrator list filters and page settings.
type ListQuery = dto.ListQuery

// CreateInput contains administrator creation data after password transport decryption.
type CreateInput = dto.CreateInput

// UpdateInput contains administrator fields that may be changed.
type UpdateInput = dto.UpdateInput

// PublicAdmin is the administrator response without password material.
type PublicAdmin = dto.PublicAdmin

// ListResult is a page of public administrator records.
type ListResult = dto.ListResult

// MenuNode is the shared response shape for an authorization menu tree.
type MenuNode = contract.MenuNode

// AuthorizationView contains dynamic permissions and visible menus for an administrator.
type AuthorizationView = contract.AuthorizationView

// MeResponse combines the administrator profile and authorization data.
type MeResponse = transport.MeResponse

// AdminPatch describes repository-level administrator changes.
type AdminPatch = contract.AdminPatch

// Repository persists administrator accounts and administrator-role assignments.
type Repository = contract.Repository

// Service manages administrator accounts and their role assignments.
type Service = adminservice.Service

// AuthorizationReader supplies the dynamic data returned by admin/me.
type AuthorizationReader = contract.AuthorizationReader

// CreateRequest is the transport request for administrator creation.
type CreateRequest = dto.CreateRequest

// UpdateRequest is the transport request for administrator updates.
type UpdateRequest = dto.UpdateRequest

// ResetPasswordRequest is the transport request for administrator password resets.
type ResetPasswordRequest = dto.ResetPasswordRequest

// SoftDeleteRequest is the transport request for administrator deletion.
type SoftDeleteRequest = dto.SoftDeleteRequest

// RoleBindingRequest is the transport request for administrator-role changes.
type RoleBindingRequest = dto.RoleBindingRequest

// MemoryRepository stores administrator data for DB-disabled execution.
type MemoryRepository = repository.MemoryRepository

// GormRepository persists administrator accounts with GORM.
type GormRepository = repository.GormRepository

// NewMemoryRepository creates an empty administrator repository.
func NewMemoryRepository() *MemoryRepository { return repository.NewMemoryRepository() }

// NewGormRepository creates a GORM-backed administrator repository.
func NewGormRepository(db *gorm.DB) *GormRepository { return repository.NewGormRepository(db) }

// NewService creates an administrator service backed by GORM or memory when db is nil.
func NewService(db *gorm.DB, deps Dependencies) *Service {
	var repo Repository
	if db == nil {
		repo = NewMemoryRepository()
	} else {
		repo = NewGormRepository(db)
	}
	return adminservice.New(repo, deps)
}

// NewServiceWithRepository creates an administrator service with an explicit repository.
func NewServiceWithRepository(repo Repository, deps Dependencies) *Service {
	return adminservice.New(repo, deps)
}

// RegisterRoutes installs the eight administrator endpoints from the Nest contract.
func RegisterRoutes(router gin.IRouter, svc *Service, authorization AuthorizationReader, guard middleware.Guard) {
	transport.RegisterRoutes(router, svc, authorization, guard)
}
