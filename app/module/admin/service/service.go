package service

import (
	"context"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/repository"
	"gorm.io/gorm"
)

// Service manages administrator accounts and their role assignments.
type Service struct {
	repository contract.Repository
	deps       contract.Dependencies
}

// NewService creates an administrator service backed by GORM or memory when db is nil.
func NewService(db *gorm.DB, deps contract.Dependencies) *Service {
	if db == nil {
		return NewServiceWithRepository(repository.NewMemoryRepository(), deps)
	}
	return NewServiceWithRepository(repository.NewGormRepository(db), deps)
}

// NewServiceWithRepository creates an administrator service with an explicit repository.
func NewServiceWithRepository(repo contract.Repository, deps contract.Dependencies) *Service {
	return &Service{repository: repo, deps: deps}
}

// SetSessionRevoker completes the circular auth wiring after authentication is constructed.
func (s *Service) SetSessionRevoker(revoker contract.SessionRevoker) {
	s.deps.Sessions = revoker
}

// ListActive returns active administrators used by ownership views.
func (s *Service) ListActive(ctx context.Context) ([]model.Admin, error) {
	result, _, err := s.repository.List(ctx, dto.ListQuery{Page: 1, PageSize: 100})
	if err != nil {
		return nil, err
	}
	items := make([]model.Admin, 0, len(result))
	for _, item := range result {
		if item.IsActive {
			items = append(items, model.Admin{ID: item.ID, Username: item.Username, IsActive: item.IsActive, IsRoot: item.IsRoot, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()})
		}
	}
	return items, nil
}

// FindByID returns an active, non-deleted administrator or nil when absent.
func (s *Service) FindByID(ctx context.Context, id string) (*model.Admin, error) {
	value, err := parseID(id)
	if err != nil {
		return nil, nil
	}
	return s.repository.FindByID(ctx, value)
}

// FindByUsername returns an active, non-deleted administrator or nil when absent.
func (s *Service) FindByUsername(ctx context.Context, username string) (*model.Admin, error) {
	return s.repository.FindByUsername(ctx, username)
}

// ListRoleIDs returns the role identifiers assigned to an administrator.
func (s *Service) ListRoleIDs(ctx context.Context, id string) ([]string, error) {
	value, err := parseID(id)
	if err != nil {
		return []string{}, nil
	}
	ids, err := s.repository.ListRoleIDs(ctx, value)
	if err != nil {
		return nil, err
	}
	return stringifyIDs(ids), nil
}

// ListNonRootIDs returns active, non-deleted administrators that are not root administrators.
func (s *Service) ListNonRootIDs(ctx context.Context) ([]string, error) {
	ids, err := s.repository.ListNonRootIDs(ctx)
	if err != nil {
		return nil, err
	}
	return stringifyIDs(ids), nil
}
