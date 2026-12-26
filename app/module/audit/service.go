package audit

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/dto"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/repository"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
)

var idPattern = regexp.MustCompile(`^[0-9]+$`)

// Service records and queries administrator audit events.
type Service struct {
	repository Repository
	now        func() time.Time
}

// NewService creates an audit service backed by GORM or memory when db is nil.
func NewService(db *gorm.DB) *Service {
	if db == nil {
		return NewServiceWithRepository(repository.NewMemoryRepository())
	}
	return NewServiceWithRepository(repository.NewGormRepository(db))
}

// NewServiceWithRepository creates an audit service with an explicit repository.
func NewServiceWithRepository(repo Repository) *Service {
	return &Service{repository: repo, now: time.Now}
}

// Record stores a redacted audit event.
func (s *Service) Record(ctx context.Context, input contract.RecordInput) error {
	if strings.TrimSpace(input.Action) == "" || strings.TrimSpace(input.ResourceType) == "" {
		return response.New(response.CodeBadRequest, "审计动作和资源类型不能为空")
	}
	actorID, err := parseOptionalActorID(input.ActorAdminID)
	if err != nil {
		return response.New(response.CodeBadRequest, "操作者 ID 无效")
	}
	targetID, err := normalizeOptionalTarget(input.TargetID)
	if err != nil {
		return response.New(response.CodeBadRequest, "目标 ID 无效")
	}
	succeeded := true
	if input.Succeeded != nil {
		succeeded = *input.Succeeded
	}
	details := contract.Redact(input.Details)
	now := s.now().UTC()
	return s.repository.Create(ctx, &model.AuditLog{
		ActorAdminID: actorID,
		Action:       strings.TrimSpace(input.Action),
		ResourceType: strings.TrimSpace(input.ResourceType),
		TargetID:     targetID,
		Details:      details,
		Succeeded:    succeeded,
		CreatedAt:    now,
		UpdatedAt:    now,
	})
}

// GetOptions returns audit action, resource, and result filters.
func (s *Service) GetOptions() dto.Options {
	return dto.Options{
		Actions: []dto.Option{
			{Value: "admin.create", Label: "创建管理员"},
			{Value: "admin.update", Label: "更新管理员"},
			{Value: "admin.reset-password", Label: "重置管理员密码"},
			{Value: "admin.soft-delete", Label: "删除管理员"},
			{Value: "admin.role-bind", Label: "绑定管理员角色"},
			{Value: "admin.role-unbind", Label: "解绑管理员角色"},
			{Value: "role.create", Label: "创建角色"},
			{Value: "role.update", Label: "更新角色"},
			{Value: "role.soft-delete", Label: "删除角色"},
			{Value: "role.permission-bind", Label: "绑定角色权限"},
			{Value: "role.permission-unbind", Label: "解绑角色权限"},
			{Value: "permission.enable", Label: "启用权限"},
			{Value: "permission.disable", Label: "停用权限"},
			{Value: "menu.create", Label: "创建菜单"},
			{Value: "menu.update", Label: "更新菜单"},
			{Value: "menu.soft-delete", Label: "删除菜单"},
		},
		Resources: []dto.Option{
			{Value: "admin", Label: "管理员"},
			{Value: "role", Label: "角色"},
			{Value: "permission", Label: "权限"},
			{Value: "menu", Label: "菜单"},
		},
		Results: []dto.Option{{Value: "succeeded", Label: "成功"}, {Value: "failed", Label: "失败"}},
	}
}

// List returns audit records in descending creation order.
func (s *Service) List(ctx context.Context, query dto.ListQuery) (dto.Page, error) {
	if err := query.Validate(); err != nil {
		return dto.Page{}, err
	}
	if query.Limit == 0 {
		query.Limit = 20
	}
	if query.Limit < 1 || query.Limit > 100 {
		return dto.Page{}, response.New(response.CodeBadRequest, "每页条数范围必须为 1-100")
	}
	position, err := decodeCursor(query.Cursor)
	if err != nil {
		return dto.Page{}, response.New(response.CodeBadRequest, "游标格式不正确")
	}
	items, err := s.repository.List(ctx, query, position)
	if err != nil {
		return dto.Page{}, err
	}
	hasMore := len(items) > query.Limit
	if hasMore {
		items = items[:query.Limit]
	}
	result := make([]dto.Log, 0, len(items))
	for _, item := range items {
		result = append(result, toLog(item))
	}
	var next *string
	if hasMore && len(items) > 0 {
		value := encodeCursor(repository.Cursor{CreatedAt: items[len(items)-1].CreatedAt.UTC(), ID: new(big.Int).SetUint64(items[len(items)-1].ID)})
		next = &value
	}
	return dto.Page{Items: result, NextCursor: next, HasMore: hasMore}, nil
}

func toLog(item model.AuditLog) dto.Log {
	var actorID, targetID *string
	if item.ActorAdminID != nil {
		value := strconv.FormatUint(*item.ActorAdminID, 10)
		actorID = &value
	}
	if item.TargetID != nil {
		value := *item.TargetID
		targetID = &value
	}
	return dto.Log{ID: strconv.FormatUint(item.ID, 10), ActorAdminID: actorID, Action: item.Action, ActionLabel: actionLabel(item.Action), ResourceType: item.ResourceType, ResourceLabel: resourceLabel(item.ResourceType), TargetID: targetID, Details: cloneDetails(item.Details), Succeeded: item.Succeeded, CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
}

func parseOptionalActorID(value *string) (*uint64, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}
	id, err := strconv.ParseUint(strings.TrimSpace(*value), 10, 64)
	if err != nil || id == 0 {
		return nil, errors.New("invalid id")
	}
	return &id, nil
}

func normalizeOptionalTarget(value *string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	normalized := strings.TrimSpace(*value)
	if normalized == "" {
		return nil, nil
	}
	if len([]rune(normalized)) > 64 {
		return nil, errors.New("invalid target id")
	}
	return &normalized, nil
}

func encodeCursor(value repository.Cursor) string {
	payload, _ := json.Marshal(struct {
		CreatedAt string `json:"createdAt"`
		ID        string `json:"id"`
	}{CreatedAt: value.CreatedAt.UTC().Format(time.RFC3339Nano), ID: value.ID.String()})
	return base64.RawURLEncoding.EncodeToString(payload)
}

func decodeCursor(value string) (*repository.Cursor, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	payload, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	var decoded struct {
		CreatedAt string `json:"createdAt"`
		ID        string `json:"id"`
	}
	if json.Unmarshal(payload, &decoded) != nil || !idPattern.MatchString(decoded.ID) {
		return nil, errors.New("invalid cursor")
	}
	id, ok := new(big.Int).SetString(decoded.ID, 10)
	if !ok || id.Sign() < 0 {
		return nil, errors.New("invalid cursor")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, decoded.CreatedAt)
	if err != nil {
		return nil, errors.New("invalid cursor")
	}
	return &repository.Cursor{CreatedAt: createdAt.UTC(), ID: id}, nil
}

func actionLabel(value string) string {
	labels := map[string]string{"admin.create": "创建管理员", "admin.update": "更新管理员", "admin.reset-password": "重置管理员密码", "admin.soft-delete": "删除管理员", "admin.role-bind": "绑定管理员角色", "admin.role-unbind": "解绑管理员角色", "role.create": "创建角色", "role.update": "更新角色", "role.soft-delete": "删除角色", "role.permission-bind": "绑定角色权限", "role.permission-unbind": "解绑角色权限", "permission.enable": "启用权限", "permission.disable": "停用权限", "menu.create": "创建菜单", "menu.update": "更新菜单", "menu.soft-delete": "删除菜单"}
	if label, ok := labels[value]; ok {
		return label
	}
	return value
}

func resourceLabel(value string) string {
	labels := map[string]string{"admin": "管理员", "role": "角色", "permission": "权限", "menu": "菜单"}
	if label, ok := labels[value]; ok {
		return label
	}
	return value
}

func cloneDetails(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	result := make(map[string]any, len(value))
	for key, item := range value {
		result[key] = contract.RedactValue(item)
	}
	return result
}
