package permission

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
)

// Definition is the code-owned description synchronized into permission storage.
type Definition struct {
	Code         string
	Name         string
	Description  string
	Category     string
	IsAssignable bool
	IsProtected  bool
}

// Group groups permission records by their registered category.
type Group struct {
	Category     string               `json:"category"`
	CategoryName string               `json:"categoryName"`
	Permissions  []PermissionResponse `json:"permissions"`
}

// AuditRecorder accepts permission state changes.
type AuditRecorder interface {
	Record(context.Context, audit.RecordInput) error
}

// Repository persists permission records.
type Repository interface {
	List(context.Context) ([]model.Permission, error)
	FindByID(context.Context, uint64) (*model.Permission, error)
	FindByCode(context.Context, string) (*model.Permission, error)
	FindByIDs(context.Context, []uint64) ([]model.Permission, error)
	Create(context.Context, *model.Permission) (*model.Permission, error)
	UpdateDefinition(context.Context, uint64, Definition) (*model.Permission, error)
	SetActive(context.Context, uint64, bool) (*model.Permission, error)
}

// Service manages the registered dynamic permission catalog.
type Service struct {
	repository Repository
	audit      AuditRecorder
}

// NewService creates a permission service backed by GORM or memory when db is nil.
func NewService(db *gorm.DB, auditRecorder AuditRecorder) *Service {
	if db == nil {
		return NewServiceWithRepository(NewMemoryRepository(), auditRecorder)
	}
	return NewServiceWithRepository(&gormRepository{db: db}, auditRecorder)
}

// NewServiceWithRepository creates a permission service with an explicit repository.
func NewServiceWithRepository(repository Repository, auditRecorder AuditRecorder) *Service {
	return &Service{repository: repository, audit: auditRecorder}
}

// Sync creates missing definitions and aligns code-owned fields while preserving active state.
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

// List returns the complete permission catalog.
func (s *Service) List(ctx context.Context) ([]model.Permission, error) {
	return s.repository.List(ctx)
}

// FindByID returns a permission or nil when absent.
func (s *Service) FindByID(ctx context.Context, id string) (*model.Permission, error) {
	value, err := parseID(id)
	if err != nil {
		return nil, nil
	}
	return s.repository.FindByID(ctx, value)
}

// FindByCode returns a permission or nil when absent.
func (s *Service) FindByCode(ctx context.Context, code string) (*model.Permission, error) {
	return s.repository.FindByCode(ctx, code)
}

// FindByIDs returns permissions for the supplied IDs.
func (s *Service) FindByIDs(ctx context.Context, ids []string) ([]model.Permission, error) {
	values := parseIDs(ids)
	return s.repository.FindByIDs(ctx, values)
}

// ListGroups returns all permissions grouped by category.
func (s *Service) ListGroups(ctx context.Context) ([]Group, error) {
	items, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	return group(items), nil
}

// ListAssignableGroups returns active, assignable, unprotected permissions grouped by category.
func (s *Service) ListAssignableGroups(ctx context.Context) ([]Group, error) {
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

// SetActive changes a permission's active state and records the operation.
func (s *Service) SetActive(ctx context.Context, actorID, id string, active bool) (PermissionResponse, error) {
	value, err := parseID(id)
	if err != nil {
		return PermissionResponse{}, notFound("权限")
	}
	item, err := s.repository.FindByID(ctx, value)
	if err != nil {
		return PermissionResponse{}, err
	}
	if item == nil {
		return PermissionResponse{}, notFound("权限")
	}
	updated, err := s.repository.SetActive(ctx, value, active)
	if err != nil {
		return PermissionResponse{}, err
	}
	if s.audit != nil {
		target := id
		if err := s.audit.Record(ctx, audit.RecordInput{ActorAdminID: stringPointer(actorID), Action: activeAction(active), ResourceType: "permission", TargetID: &target}); err != nil {
			return PermissionResponse{}, err
		}
	}
	return toResponse(*updated), nil
}

// RegisterRoutes installs the four permission catalog endpoints.
func RegisterRoutes(router gin.IRouter, service *Service, guard middleware.Guard) {
	root := middleware.Access{Role: middleware.Admin, Root: true}
	router.GET("/permission/list", guard(root), func(c *gin.Context) {
		items, err := service.ListGroups(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.OK(c, map[string]any{"groups": items, "total": countGroups(items)})
	})
	router.GET("/permission/assignable-list", guard(root), func(c *gin.Context) {
		items, err := service.ListAssignableGroups(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.OK(c, map[string]any{"groups": items, "total": countGroups(items)})
	})
	registerStatusRoute(router, service, guard, true)
	registerStatusRoute(router, service, guard, false)
}
