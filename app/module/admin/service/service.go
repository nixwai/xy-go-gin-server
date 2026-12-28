package service

import (
	"context"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/admin/dto"
)

// Service 管理管理员账号及其角色绑定。
type Service struct {
	repository contract.Repository
	deps       contract.Dependencies
}

// New 使用注入的仓储创建管理员服务。
func New(repository contract.Repository, deps contract.Dependencies) *Service {
	return &Service{repository: repository, deps: deps}
}

// SetSessionRevoker 设置管理员会话撤销器。
func (s *Service) SetSessionRevoker(revoker contract.SessionRevoker) {
	s.deps.Sessions = revoker
}

// ListActive 从管理员列表第一页（最多 100 条）中返回启用记录。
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

// FindByID 返回未软删除的管理员；不存在时返回 nil。
func (s *Service) FindByID(ctx context.Context, id string) (*model.Admin, error) {
	value, err := parseID(id)
	if err != nil {
		return nil, nil
	}
	return s.repository.FindByID(ctx, value)
}

// FindByUsername 返回未软删除的管理员；不存在时返回 nil。
func (s *Service) FindByUsername(ctx context.Context, username string) (*model.Admin, error) {
	return s.repository.FindByUsername(ctx, username)
}

// ListRoleIDs 返回管理员已绑定的角色 ID。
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

// ListNonRootIDs 返回未删除的非根管理员 ID。
func (s *Service) ListNonRootIDs(ctx context.Context) ([]string, error) {
	ids, err := s.repository.ListNonRootIDs(ctx)
	if err != nil {
		return nil, err
	}
	return stringifyIDs(ids), nil
}
