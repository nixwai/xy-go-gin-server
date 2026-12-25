package audit

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
)

var idPattern = regexp.MustCompile(`^[0-9]+$`)

// RecordInput describes an audit event supplied by a domain consumer.
type RecordInput struct {
	ActorAdminID *string
	Action       string
	ResourceType string
	TargetID     *string
	Details      map[string]any
	Succeeded    *bool
}

// ListQuery contains the cursor and filters for audit records.
type ListQuery struct {
	Limit        int    `form:"limit" json:"limit"`
	Cursor       string `form:"cursor" json:"cursor"`
	ActorAdminID string `form:"actorAdminId" json:"actorAdminId"`
	TargetID     string `form:"targetId" json:"targetId"`
	Action       string `form:"action" json:"action"`
	ResourceType string `form:"resourceType" json:"resourceType"`
	Succeeded    *bool  `form:"succeeded" json:"succeeded"`
	CreatedFrom  string `form:"createdFrom" query:"nonempty" json:"createdFrom"`
	CreatedTo    string `form:"createdTo" query:"nonempty" json:"createdTo"`
}

// Validate checks the audit list query boundary.
func (q ListQuery) Validate() error {
	if len(q.Cursor) > 0 && len(q.Cursor) > 2048 {
		return response.New(response.CodeBadRequest, "游标格式不正确")
	}
	if len([]rune(q.ActorAdminID)) > 64 || len([]rune(q.TargetID)) > 64 || len([]rune(q.Action)) > 64 || len([]rune(q.ResourceType)) > 64 {
		return response.New(response.CodeBadRequest, "查询参数过长")
	}
	if q.CreatedFrom != "" && !ginext.ValidateISO8601(q.CreatedFrom, false) {
		return response.New(response.CodeBadRequest, "时间必须为字符串，格式应为 ISO 时间")
	}
	if q.CreatedTo != "" && !ginext.ValidateISO8601(q.CreatedTo, false) {
		return response.New(response.CodeBadRequest, "时间必须为字符串，格式应为 ISO 时间")
	}
	return nil
}

// Log is the public audit record representation.
type Log struct {
	ID            string         `json:"id"`
	ActorAdminID  *string        `json:"actorAdminId"`
	Action        string         `json:"action"`
	ActionLabel   string         `json:"actionLabel"`
	ResourceType  string         `json:"resourceType"`
	ResourceLabel string         `json:"resourceTypeLabel"`
	TargetID      *string        `json:"targetId"`
	Details       map[string]any `json:"details"`
	Succeeded     bool           `json:"succeeded"`
	CreatedAt     string         `json:"createdAt"`
	UpdatedAt     string         `json:"updatedAt"`
}

// Page is a cursor page of audit records.
type Page struct {
	Items      []Log   `json:"items"`
	NextCursor *string `json:"nextCursor"`
	HasMore    bool    `json:"hasMore"`
}

// Option is a selectable audit filter value.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Options contains the supported audit filters.
type Options struct {
	Actions   []Option `json:"actions"`
	Resources []Option `json:"resources"`
	Results   []Option `json:"results"`
}

// Repository persists audit records.
type Repository interface {
	Create(context.Context, *model.AuditLog) error
	List(context.Context, ListQuery, *Cursor) ([]model.AuditLog, error)
}

// Service records and queries administrator audit events.
type Service struct {
	repository Repository
	now        func() time.Time
}

// NewService creates an audit service backed by GORM or memory when db is nil.
func NewService(db *gorm.DB) *Service {
	if db == nil {
		return NewServiceWithRepository(NewMemoryRepository())
	}
	return NewServiceWithRepository(&gormRepository{db: db})
}

// NewServiceWithRepository creates an audit service with an explicit repository.
func NewServiceWithRepository(repository Repository) *Service {
	return &Service{repository: repository, now: time.Now}
}

// Record stores a redacted audit event.
func (s *Service) Record(ctx context.Context, input RecordInput) error {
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
	details := redact(input.Details)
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
func (s *Service) GetOptions() Options {
	return Options{
		Actions: []Option{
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
		Resources: []Option{
			{Value: "admin", Label: "管理员"},
			{Value: "role", Label: "角色"},
			{Value: "permission", Label: "权限"},
			{Value: "menu", Label: "菜单"},
		},
		Results: []Option{{Value: "succeeded", Label: "成功"}, {Value: "failed", Label: "失败"}},
	}
}

// List returns audit records in descending creation order.
func (s *Service) List(ctx context.Context, query ListQuery) (Page, error) {
	if err := query.Validate(); err != nil {
		return Page{}, err
	}
	if query.Limit == 0 {
		query.Limit = 20
	}
	if query.Limit < 1 || query.Limit > 100 {
		return Page{}, response.New(response.CodeBadRequest, "每页条数范围必须为 1-100")
	}
	position, err := decodeCursor(query.Cursor)
	if err != nil {
		return Page{}, response.New(response.CodeBadRequest, "游标格式不正确")
	}
	items, err := s.repository.List(ctx, query, position)
	if err != nil {
		return Page{}, err
	}
	hasMore := len(items) > query.Limit
	if hasMore {
		items = items[:query.Limit]
	}
	result := make([]Log, 0, len(items))
	for _, item := range items {
		result = append(result, toLog(item))
	}
	var next *string
	if hasMore && len(items) > 0 {
		value := encodeCursor(Cursor{CreatedAt: items[len(items)-1].CreatedAt.UTC(), ID: new(big.Int).SetUint64(items[len(items)-1].ID)})
		next = &value
	}
	return Page{Items: result, NextCursor: next, HasMore: hasMore}, nil
}

// RegisterRoutes installs the audit options and cursor-list endpoints.
func RegisterRoutes(router gin.IRouter, service *Service, guard middleware.Guard) {
	router.GET("/audit/options", guard(middleware.Access{Role: middleware.Admin, Permission: "system.audit.read"}), ginext.Wrap(func(*gin.Context) (Options, error) {
		return service.GetOptions(), nil
	}))
	router.GET("/audit/list", guard(middleware.Access{Role: middleware.Admin, Permission: "system.audit.read"}), ginext.Wrap(func(c *gin.Context) (Page, error) {
		var query ListQuery
		if err := ginext.Query(c, &query); err != nil {
			return Page{}, err
		}
		return service.List(c.Request.Context(), query)
	}))
}

// Cursor identifies the last record returned by a cursor page.
type Cursor struct {
	CreatedAt time.Time
	ID        *big.Int
}

type gormRepository struct{ db *gorm.DB }

func (r *gormRepository) Create(ctx context.Context, item *model.AuditLog) error {
	return database.Handle(ctx, r.db).Create(item).Error
}

func (r *gormRepository) List(ctx context.Context, query ListQuery, position *Cursor) ([]model.AuditLog, error) {
	db := database.Handle(ctx, r.db).Model(&model.AuditLog{}).Order("gmt_create DESC").Order("id DESC").Limit(query.Limit + 1)
	if position != nil {
		switch {
		case position.ID == nil || position.ID.Sign() == 0:
			db = db.Where("gmt_create < ?", position.CreatedAt)
		case position.ID.IsUint64():
			db = db.Where("(gmt_create < ? OR (gmt_create = ? AND id < ?))", position.CreatedAt, position.CreatedAt, position.ID.Uint64())
		default:
			// A cursor id larger than any MySQL BIGINT UNSIGNED matches every row at the same timestamp.
			db = db.Where("gmt_create <= ?", position.CreatedAt)
		}
	}
	if value := strings.TrimSpace(query.ActorAdminID); value != "" {
		db = db.Where("CAST(actor_admin_id AS CHAR) LIKE ?", "%"+value+"%")
	}
	if value := strings.TrimSpace(query.TargetID); value != "" {
		db = db.Where("target_id LIKE ?", "%"+value+"%")
	}
	if query.Action != "" {
		db = db.Where("action = ?", query.Action)
	}
	if query.ResourceType != "" {
		db = db.Where("resource_type = ?", query.ResourceType)
	}
	if query.Succeeded != nil {
		db = db.Where("succeeded = ?", *query.Succeeded)
	}
	if query.CreatedFrom != "" {
		if value, ok := ginext.ParseISO8601Lenient(query.CreatedFrom); ok {
			db = db.Where("gmt_create >= ?", value)
		} else {
			db = db.Where("1 = 0")
		}
	}
	if query.CreatedTo != "" {
		if value, ok := ginext.ParseISO8601Lenient(query.CreatedTo); ok {
			db = db.Where("gmt_create <= ?", value)
		} else {
			db = db.Where("1 = 0")
		}
	}
	var items []model.AuditLog
	if err := db.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// MemoryRepository stores audit records for DB-disabled execution.
type MemoryRepository struct {
	mu     sync.RWMutex
	nextID uint64
	items  []model.AuditLog
}

// NewMemoryRepository creates an empty audit repository.
func NewMemoryRepository() *MemoryRepository { return &MemoryRepository{nextID: 1} }

// Create appends a copy of an audit record.
func (r *MemoryRepository) Create(_ context.Context, item *model.AuditLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copyItem := cloneLog(*item)
	if copyItem.ID == 0 {
		copyItem.ID = r.nextID
	}
	if copyItem.ID >= r.nextID {
		r.nextID = copyItem.ID + 1
	}
	if copyItem.CreatedAt.IsZero() {
		copyItem.CreatedAt = time.Now().UTC()
	}
	if copyItem.UpdatedAt.IsZero() {
		copyItem.UpdatedAt = copyItem.CreatedAt
	}
	r.items = append(r.items, copyItem)
	return nil
}

// List returns matching records plus one look-ahead item.
func (r *MemoryRepository) List(_ context.Context, query ListQuery, position *Cursor) ([]model.AuditLog, error) {
	r.mu.RLock()
	items := make([]model.AuditLog, len(r.items))
	for i, item := range r.items {
		items[i] = cloneLog(item)
	}
	r.mu.RUnlock()
	from, to, invalid := parseTimes(query)
	if invalid {
		return []model.AuditLog{}, nil
	}
	filtered := make([]model.AuditLog, 0, len(items))
	for _, item := range items {
		if !matches(item, query, position, from, to) {
			continue
		}
		filtered = append(filtered, item)
	}
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].CreatedAt.Equal(filtered[j].CreatedAt) {
			return filtered[i].ID > filtered[j].ID
		}
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})
	limit := query.Limit + 1
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	return filtered, nil
}

func parseTimes(query ListQuery) (time.Time, time.Time, bool) {
	var from, to time.Time
	if query.CreatedFrom != "" {
		parsed, ok := ginext.ParseISO8601Lenient(query.CreatedFrom)
		if !ok {
			return time.Time{}, time.Time{}, true
		}
		from = parsed
	}
	if query.CreatedTo != "" {
		parsed, ok := ginext.ParseISO8601Lenient(query.CreatedTo)
		if !ok {
			return time.Time{}, time.Time{}, true
		}
		to = parsed
	}
	return from, to, false
}

func matches(item model.AuditLog, query ListQuery, position *Cursor, from, to time.Time) bool {
	if position != nil {
		if item.CreatedAt.After(position.CreatedAt) {
			return false
		}
		if item.CreatedAt.Equal(position.CreatedAt) {
			cursorID := position.ID
			if cursorID == nil {
				cursorID = big.NewInt(0)
			}
			if new(big.Int).SetUint64(item.ID).Cmp(cursorID) >= 0 {
				return false
			}
		}
	}
	if query.ActorAdminID != "" {
		actor := strings.ToLower(strings.TrimSpace(query.ActorAdminID))
		if item.ActorAdminID == nil || !strings.Contains(strings.ToLower(strconv.FormatUint(*item.ActorAdminID, 10)), actor) {
			return false
		}
	}
	if query.TargetID != "" {
		target := strings.ToLower(strings.TrimSpace(query.TargetID))
		if item.TargetID == nil || !strings.Contains(strings.ToLower(*item.TargetID), target) {
			return false
		}
	}
	if query.Action != "" && item.Action != query.Action {
		return false
	}
	if query.ResourceType != "" && item.ResourceType != query.ResourceType {
		return false
	}
	if query.Succeeded != nil && item.Succeeded != *query.Succeeded {
		return false
	}
	if !from.IsZero() && item.CreatedAt.Before(from) {
		return false
	}
	if !to.IsZero() && item.CreatedAt.After(to) {
		return false
	}
	return true
}

func toLog(item model.AuditLog) Log {
	var actorID, targetID *string
	if item.ActorAdminID != nil {
		value := strconv.FormatUint(*item.ActorAdminID, 10)
		actorID = &value
	}
	if item.TargetID != nil {
		value := *item.TargetID
		targetID = &value
	}
	return Log{ID: strconv.FormatUint(item.ID, 10), ActorAdminID: actorID, Action: item.Action, ActionLabel: actionLabel(item.Action), ResourceType: item.ResourceType, ResourceLabel: resourceLabel(item.ResourceType), TargetID: targetID, Details: cloneDetails(item.Details), Succeeded: item.Succeeded, CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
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

func encodeCursor(value Cursor) string {
	payload, _ := json.Marshal(struct {
		CreatedAt string `json:"createdAt"`
		ID        string `json:"id"`
	}{CreatedAt: value.CreatedAt.UTC().Format(time.RFC3339Nano), ID: value.ID.String()})
	return base64.RawURLEncoding.EncodeToString(payload)
}

func decodeCursor(value string) (*Cursor, error) {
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
	return &Cursor{CreatedAt: createdAt.UTC(), ID: id}, nil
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

func redact(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	result := make(map[string]any, len(value))
	for key, item := range value {
		lower := strings.ToLower(key)
		if strings.Contains(lower, "password") || strings.Contains(lower, "secret") || strings.Contains(lower, "token") || strings.Contains(lower, "privatekey") {
			continue
		}
		redacted := redactValue(item)
		if redacted != nil {
			result[key] = redacted
		}
	}
	return result
}

func redactValue(value any) any {
	switch item := value.(type) {
	case map[string]any:
		redacted := redact(item)
		if len(redacted) == 0 {
			return nil
		}
		return redacted
	case []any:
		result := make([]any, len(item))
		for i, value := range item {
			result[i] = redactValue(value)
		}
		return result
	default:
		return value
	}
}

func cloneLog(item model.AuditLog) model.AuditLog {
	item.Details = cloneDetails(item.Details)
	return item
}

func cloneDetails(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	result := make(map[string]any, len(value))
	for key, item := range value {
		result[key] = redactValue(item)
	}
	return result
}
