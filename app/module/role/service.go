package role

import (
	"context"
	"errors"
	"strconv"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	auditcontract "github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/role/repository"
	"gorm.io/gorm"
)

// PermissionLookup resolves permission records for role binding validation.
type PermissionLookup interface {
	FindByIDs(context.Context, []string) ([]model.Permission, error)
}

// AuditRecorder accepts role changes.
type AuditRecorder interface {
	Record(context.Context, auditcontract.RecordInput) error
}

// Service manages roles and role-permission relationships.
type Service struct {
	repository  Repository
	permissions PermissionLookup
	audit       AuditRecorder
}

// NewService creates a role service backed by GORM or memory when db is nil.
func NewService(db *gorm.DB, permissions PermissionLookup, auditRecorder AuditRecorder) *Service {
	if db == nil {
		return NewServiceWithRepository(repository.NewMemoryRepository(), permissions, auditRecorder)
	}
	return NewServiceWithRepository(repository.NewGormRepository(db), permissions, auditRecorder)
}

// NewServiceWithRepository creates a role service with an explicit repository.
func NewServiceWithRepository(repo Repository, permissions PermissionLookup, auditRecorder AuditRecorder) *Service {
	return &Service{repository: repo, permissions: permissions, audit: auditRecorder}
}

// ListRoles returns a public role page.
func (s *Service) ListRoles(ctx context.Context, query ListQuery) (Page, error) {
	if err := normalizeLocal(&query); err != nil {
		return Page{}, err
	}
	items, total, err := s.repository.List(ctx, query)
	if err != nil {
		return Page{}, err
	}
	result := make([]Response, 0, len(items))
	for _, item := range items {
		result = append(result, toResponseLocal(item))
	}
	pages := int((total + int64(query.PageSize) - 1) / int64(query.PageSize))
	return Page{Items: result, Total: total, Page: query.Page, PageSize: query.PageSize, TotalPages: pages, HasNextPage: query.Page < pages, HasPreviousPage: query.Page > 1 && total > 0}, nil
}

// FindByID returns a role or nil when absent.
func (s *Service) FindByID(ctx context.Context, id string) (*model.Role, error) {
	value, err := parseIDLocal(id)
	if err != nil {
		return nil, nil
	}
	return s.repository.FindByID(ctx, value)
}

// FindByIDs returns roles with permission projections.
func (s *Service) FindByIDs(ctx context.Context, ids []string) ([]model.Role, error) {
	return s.repository.FindByIDs(ctx, parseIDsLocal(ids))
}

// FindByCode returns a role or nil when absent.
func (s *Service) FindByCode(ctx context.Context, code string) (*model.Role, error) {
	return s.repository.FindByCode(ctx, code)
}

// CreateRole creates a role after validating its code and name.
func (s *Service) CreateRole(ctx context.Context, actorID string, input CreateInput) (Response, error) {
	if err := validateCodeLocal(input.Code); err != nil {
		return Response{}, err
	}
	if err := validateNameLocal(input.Name); err != nil {
		return Response{}, err
	}
	if input.Description != nil && ginext.StringLength(*input.Description) > 255 {
		return Response{}, badRequestLocal("角色描述不能超过255个字符")
	}
	item, err := s.repository.Create(ctx, &model.Role{Code: input.Code, Name: input.Name, Description: input.Description, IsActive: true})
	if err != nil {
		return Response{}, err
	}
	if err := s.record(ctx, actorID, "role.create", strconv.FormatUint(item.ID, 10), map[string]any{"code": item.Code}); err != nil {
		return Response{}, err
	}
	return toResponseLocal(*item), nil
}

// UpdateRole updates mutable role fields.
func (s *Service) UpdateRole(ctx context.Context, actorID string, input UpdateInput) (Response, error) {
	id, err := parseIDLocal(input.ID)
	if err != nil {
		return Response{}, notFoundLocal("角色")
	}
	if input.Name.Set && input.Name.Value != nil {
		if err := validateNameLocal(*input.Name.Value); err != nil {
			return Response{}, err
		}
	}
	changes := map[string]any{}
	if input.Name.Set {
		if input.Name.Value == nil {
			changes["name"] = nil
		} else {
			changes["name"] = *input.Name.Value
		}
	}
	if input.Description.Set {
		if input.Description.Value != nil && ginext.StringLength(*input.Description.Value) > 255 {
			return Response{}, badRequestLocal("角色描述不能超过255个字符")
		}
		changes["description"] = input.Description.Value
	}
	if input.IsActive.Set {
		if input.IsActive.Value == nil {
			changes["is_active"] = nil
		} else {
			changes["is_active"] = *input.IsActive.Value
		}
	}
	item, err := s.repository.Update(ctx, id, changes)
	if err != nil {
		return Response{}, err
	}
	if err := s.record(ctx, actorID, "role.update", input.ID, map[string]any{"isActive": item.IsActive}); err != nil {
		return Response{}, err
	}
	return toResponseLocal(*item), nil
}

// SoftDeleteRole soft deletes a role.
func (s *Service) SoftDeleteRole(ctx context.Context, actorID, id string) error {
	value, err := parseIDLocal(id)
	if err != nil {
		return notFoundLocal("角色")
	}
	if item, findErr := s.repository.FindByID(ctx, value); findErr != nil {
		return findErr
	} else if item == nil {
		return notFoundLocal("角色")
	}
	if err := s.repository.SoftDelete(ctx, value); err != nil {
		return err
	}
	return s.record(ctx, actorID, "role.soft-delete", id, nil)
}

// BindPermissions adds validated permissions to a role.
func (s *Service) BindPermissions(ctx context.Context, actorID, roleID string, permissionIDs []string) error {
	value, err := parseIDLocal(roleID)
	if err != nil {
		return notFoundLocal("角色")
	}
	role, err := s.repository.FindByID(ctx, value)
	if err != nil {
		return err
	}
	if role == nil {
		return notFoundLocal("角色")
	}
	ids := uniqueIDsLocal(permissionIDs)
	if len(ids) == 0 {
		return nil
	}
	if s.permissions == nil {
		return errors.New("权限服务未装配")
	}
	permissions, err := s.permissions.FindByIDs(ctx, ids)
	if err != nil {
		return err
	}
	byRawID := make(map[string]model.Permission, len(permissions))
	for _, item := range permissions {
		byRawID[strconv.FormatUint(item.ID, 10)] = item
	}
	parsedIDs := make([]uint64, 0, len(ids))
	for _, rawID := range ids {
		item, ok := byRawID[rawID]
		if !ok {
			return notFoundLocal("权限")
		}
		if !item.IsActive || !item.IsAssignable || item.IsProtected {
			return forbiddenLocal("该权限不可绑定给普通角色")
		}
		parsedIDs = append(parsedIDs, item.ID)
	}
	if err := s.repository.BindPermissions(ctx, value, parsedIDs); err != nil {
		return err
	}
	return s.record(ctx, actorID, "role.permission-bind", roleID, map[string]any{"permissionIds": ids})
}

// UnbindPermissions removes role-permission assignments without checking the catalog.
func (s *Service) UnbindPermissions(ctx context.Context, actorID, roleID string, permissionIDs []string) error {
	value, err := parseIDLocal(roleID)
	if err != nil {
		return notFoundLocal("角色")
	}
	role, err := s.repository.FindByID(ctx, value)
	if err != nil {
		return err
	}
	if role == nil {
		return notFoundLocal("角色")
	}
	ids := uniqueIDsLocal(permissionIDs)
	if len(ids) == 0 {
		return nil
	}
	if parsed := parseCanonicalIDsLocal(ids); len(parsed) > 0 {
		if err := s.repository.UnbindPermissions(ctx, value, parsed); err != nil {
			return err
		}
	}
	return s.record(ctx, actorID, "role.permission-unbind", roleID, map[string]any{"permissionIds": ids})
}

// EnsureOperatorRole creates or repairs the protected default operator role.
func (s *Service) EnsureOperatorRole(ctx context.Context) (*model.Role, error) {
	item, err := s.repository.FindByCodeIncludingDeleted(ctx, "operator")
	if err != nil {
		return nil, err
	}
	if item == nil {
		protected, system, active := true, true, true
		return s.repository.Create(ctx, &model.Role{Code: "operator", Name: "普通管理员", Description: stringPtrLocal("默认普通管理员角色"), IsActive: active, IsSystem: system, IsProtected: protected})
	}
	if item.IsActive && item.IsSystem && item.IsProtected && item.DeletedAt == nil {
		return item, nil
	}
	changes := map[string]any{"is_active": true, "is_system": true, "is_protected": true}
	if item.DeletedAt != nil {
		return s.repository.Restore(ctx, item.ID, changes)
	}
	return s.repository.Update(ctx, item.ID, changes)
}

func (s *Service) record(ctx context.Context, actorID, action, target string, details map[string]any) error {
	if s.audit == nil {
		return nil
	}
	return s.audit.Record(ctx, auditcontract.RecordInput{ActorAdminID: stringPtrLocal(actorID), Action: action, ResourceType: "role", TargetID: &target, Details: details})
}
