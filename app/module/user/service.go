package user

import (
	"context"
	"strconv"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
)

// Service 管理用户资料、微信身份及管理员用户操作。
type Service struct {
	repository Repository
	auditor    Auditor
}

// NewService 创建 GORM 服务；db 为 nil 时创建内存服务。
func NewService(db *gorm.DB, auditor Auditor) *Service {
	if db == nil {
		return NewServiceWithRepository(NewMemoryRepository(), auditor)
	}
	return NewServiceWithRepository(NewGormRepository(db), auditor)
}

// NewServiceWithRepository 使用显式仓储创建服务。
func NewServiceWithRepository(repository Repository, auditor Auditor) *Service {
	return &Service{repository: repository, auditor: auditor}
}

// FindByID 提供认证所需的用户查询能力。
func (s *Service) FindByID(ctx context.Context, id string) (*model.User, error) {
	return s.repository.FindByID(ctx, id)
}

// FindByOpenID 提供认证所需的微信用户查询能力。
func (s *Service) FindByOpenID(ctx context.Context, openID string) (*model.User, error) {
	return s.repository.FindByOpenID(ctx, openID)
}

// Create 提供认证所需的开发用户创建能力。
func (s *Service) Create(ctx context.Context, input CreateInput) (*model.User, error) {
	return s.repository.Create(ctx, input)
}

// UpsertWechat 提供幂等的微信身份持久化能力。
func (s *Service) UpsertWechat(ctx context.Context, input WechatIdentityInput) (*model.User, error) {
	existing, err := s.repository.FindByOpenID(ctx, input.OpenID)
	if err != nil {
		return nil, err
	}
	if existing != nil && !existing.IsActive {
		return nil, response.New(response.CodeUnauthorized, "用户已被停用")
	}
	return s.repository.UpsertWechat(ctx, input)
}

// FindActiveUser 返回启用用户；不存在或停用时返回认证错误。
func (s *Service) FindActiveUser(ctx context.Context, id string) (*model.User, error) {
	value, err := s.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if value == nil || !value.IsActive {
		return nil, response.New(response.CodeUnauthorized, "登录状态无效")
	}
	return value, nil
}

// GetProfile 返回指定用户的公开资料。
func (s *Service) GetProfile(ctx context.Context, id string) (ProfileResponse, error) {
	value, err := s.FindByID(ctx, id)
	if err != nil {
		return ProfileResponse{}, err
	}
	if value == nil {
		return ProfileResponse{}, response.New(response.CodeNotFound, "用户不存在")
	}
	return toProfile(*value), nil
}

// ListUsers 返回管理员用户管理记录。
func (s *Service) ListUsers(ctx context.Context, query ListQuery) (Page, error) {
	query, err := normalizeQuery(query)
	if err != nil {
		return Page{}, err
	}
	items, total, err := s.repository.List(ctx, query)
	if err != nil {
		return Page{}, err
	}
	result := make([]UserResponse, 0, len(items))
	for _, item := range items {
		result = append(result, toResponse(item))
	}
	pages := 0
	if total > 0 {
		pages = int((total + int64(query.PageSize) - 1) / int64(query.PageSize))
	}
	return Page{Items: result, Total: total, Page: query.Page, PageSize: query.PageSize, TotalPages: pages, HasNextPage: query.Page < pages, HasPreviousPage: query.Page > 1 && total > 0}, nil
}

// UpdateUser 应用管理员选择的资料或状态变更并记录审计事件。
func (s *Service) UpdateUser(ctx context.Context, actorID string, input UpdateRequest) (UserResponse, error) {
	if _, err := strconv.ParseUint(strings.TrimSpace(input.ID), 10, 64); err != nil {
		return UserResponse{}, response.New(response.CodeNotFound, "用户不存在")
	}
	current, err := s.FindByID(ctx, input.ID)
	if err != nil {
		return UserResponse{}, err
	}
	if current == nil {
		return UserResponse{}, response.New(response.CodeNotFound, "用户不存在")
	}
	changes := make(map[string]any)
	auditChanges := make([]string, 0, 3)
	if input.Nickname.Set {
		changes["nickname"] = normalizeNullable(input.Nickname.Value)
		auditChanges = append(auditChanges, "nickname")
	}
	if input.AvatarURL.Set {
		changes["avatar_url"] = normalizeNullable(input.AvatarURL.Value)
		auditChanges = append(auditChanges, "avatarUrl")
	}
	if input.IsActive.Set {
		if input.IsActive.Value == nil {
			changes["is_active"] = nil
		} else {
			changes["is_active"] = *input.IsActive.Value
		}
		auditChanges = append(auditChanges, "isActive")
	}
	if len(changes) == 0 {
		return UserResponse{}, response.New(response.CodeBadRequest, "至少需要更新一个用户字段")
	}
	updated, err := s.repository.Update(ctx, input.ID, changes)
	if err != nil {
		return UserResponse{}, err
	}
	if s.auditor != nil {
		var actorIDPtr *string
		if strings.TrimSpace(actorID) != "" {
			actorIDPtr = &actorID
		}
		targetID := input.ID
		if err := s.auditor.Record(ctx, AuditEvent{ActorAdminID: actorIDPtr, Action: "user.update", ResourceType: "user", TargetID: &targetID, Details: map[string]any{"changes": auditChanges}}); err != nil {
			return UserResponse{}, err
		}
	}
	return toResponse(*updated), nil
}

func normalizeQuery(query ListQuery) (ListQuery, error) {
	if query.Page == 0 {
		query.Page = 1
	}
	if query.PageSize == 0 {
		query.PageSize = 20
	}
	if query.Page < 1 || query.PageSize < 1 || query.PageSize > 100 {
		return ListQuery{}, response.New(response.CodeBadRequest, "分页参数错误")
	}
	return query, nil
}
func normalizeNullable(value *string) *string {
	if value == nil {
		return nil
	}
	normalized := strings.TrimSpace(*value)
	if normalized == "" {
		return nil
	}
	return &normalized
}
func toResponse(value model.User) UserResponse {
	result := UserResponse{ID: strconv.FormatUint(value.ID, 10), OpenID: value.OpenID, UnionID: value.UnionID, Nickname: value.Nickname, AvatarURL: value.AvatarURL, IsActive: value.IsActive, CreatedAt: ginext.Time(value.CreatedAt), UpdatedAt: ginext.Time(value.UpdatedAt)}
	if value.LastLoginAt != nil {
		formatted := ginext.Time(*value.LastLoginAt)
		result.LastLoginAt = &formatted
	}
	return result
}
func toProfile(value model.User) ProfileResponse {
	return ProfileResponse{ID: strconv.FormatUint(value.ID, 10), Nickname: value.Nickname, AvatarURL: value.AvatarURL, IsActive: value.IsActive, CreatedAt: ginext.Time(value.CreatedAt), UpdatedAt: ginext.Time(value.UpdatedAt)}
}
