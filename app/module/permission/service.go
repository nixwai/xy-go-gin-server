package permission

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
	auditcontract "github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/permission/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/permission/repository"
	"gorm.io/gorm"
)

// AuditRecorder 接收权限状态变更。
type AuditRecorder interface {
	// Record 写入一条权限审计事件。
	Record(context.Context, auditcontract.RecordInput) error
}

// Service 管理已注册的动态权限目录。
type Service struct {
	repository Repository
	audit      AuditRecorder
}

// NewService 创建权限服务；db 为 nil 时使用内存仓储，否则使用 GORM 仓储。
func NewService(db *gorm.DB, auditRecorder AuditRecorder) *Service {
	if db == nil {
		return NewServiceWithRepository(repository.NewMemoryRepository(), auditRecorder)
	}
	return NewServiceWithRepository(repository.NewGormRepository(db), auditRecorder)
}

// NewServiceWithRepository 使用显式仓储创建权限服务。
func NewServiceWithRepository(repository Repository, auditRecorder AuditRecorder) *Service {
	return &Service{repository: repository, audit: auditRecorder}
}

// Sync 创建缺失权限并同步代码定义字段，同时保留启用状态。
func (s *Service) Sync(ctx context.Context) error {
	persisted, err := s.repository.List(ctx)
	if err != nil {
		return err
	}
	byCode := make(map[string]model.Permission, len(persisted))
	for _, item := range persisted {
		byCode[item.Code] = item
	}
	for _, definition := range RegisteredDefinitions() {
		item, exists := byCode[definition.Code]
		if !exists {
			if _, err := s.repository.Create(ctx, &model.Permission{Code: definition.Code, Name: definition.Name, Description: stringPointer(definition.Description), Category: definition.Category, IsAssignable: definition.IsAssignable, IsProtected: definition.IsProtected, IsActive: true}); err != nil {
				return err
			}
			continue
		}
		if item.Name != definition.Name || valueOf(item.Description) != definition.Description || item.Category != definition.Category || item.IsAssignable != definition.IsAssignable || item.IsProtected != definition.IsProtected {
			if _, err := s.repository.UpdateDefinition(ctx, item.ID, definition); err != nil {
				return err
			}
		}
	}
	return nil
}

// List 返回完整权限目录。
func (s *Service) List(ctx context.Context) ([]model.Permission, error) {
	return s.repository.List(ctx)
}

// FindByID 返回权限；不存在时返回 nil。
func (s *Service) FindByID(ctx context.Context, id string) (*model.Permission, error) {
	value, err := parseID(id)
	if err != nil {
		return nil, nil
	}
	return s.repository.FindByID(ctx, value)
}

// FindByCode 返回权限；不存在时返回 nil。
func (s *Service) FindByCode(ctx context.Context, code string) (*model.Permission, error) {
	return s.repository.FindByCode(ctx, code)
}

// FindByIDs 返回指定 ID 对应的权限。
func (s *Service) FindByIDs(ctx context.Context, ids []string) ([]model.Permission, error) {
	values := parseIDs(ids)
	return s.repository.FindByIDs(ctx, values)
}

// ListGroups 返回按分类分组的全部权限。
func (s *Service) ListGroups(ctx context.Context) ([]dto.Group, error) {
	items, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	return group(items), nil
}

// ListAssignableGroups 返回启用、可分配且未受保护的权限，并按分类分组。
func (s *Service) ListAssignableGroups(ctx context.Context) ([]dto.Group, error) {
	items, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	filtered := make([]model.Permission, 0, len(items))
	for _, item := range items {
		if item.IsActive && item.IsAssignable && !item.IsProtected {
			filtered = append(filtered, item)
		}
	}
	return group(filtered), nil
}

// SetActive 修改权限启用状态并记录操作。
func (s *Service) SetActive(ctx context.Context, actorID, id string, active bool) (dto.PermissionResponse, error) {
	value, err := parseID(id)
	if err != nil {
		return dto.PermissionResponse{}, notFound("权限")
	}
	item, err := s.repository.FindByID(ctx, value)
	if err != nil {
		return dto.PermissionResponse{}, err
	}
	if item == nil {
		return dto.PermissionResponse{}, notFound("权限")
	}
	updated, err := s.repository.SetActive(ctx, value, active)
	if err != nil {
		return dto.PermissionResponse{}, err
	}
	if s.audit != nil {
		target := id
		if err := s.audit.Record(ctx, auditcontract.RecordInput{ActorAdminID: stringPointer(actorID), Action: activeAction(active), ResourceType: "permission", TargetID: &target}); err != nil {
			return dto.PermissionResponse{}, err
		}
	}
	return toResponse(*updated), nil
}
