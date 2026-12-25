package menu

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
)

// RegisteredEntry is one code-owned menu definition.
type RegisteredEntry struct {
	MenuKey        string
	ParentKey      *string
	Title          string
	Path           string
	Order          int
	PermissionCode *string
	IsRootOnly     bool
}

// RegisteredEntries returns the complete code-owned menu registry.
func RegisteredEntries() []RegisteredEntry {
	code := func(value string) *string { return &value }
	parent := func(value string) *string { return &value }
	return []RegisteredEntry{
		{MenuKey: "home", Title: "工作台", Path: "/home", Order: 1},
		{MenuKey: "operation", Title: "运营管理", Path: "/operation-management", Order: 1},
		{MenuKey: "operation-article", ParentKey: parent("operation"), Title: "文章列表", Path: "/operation-management/article", Order: 1, PermissionCode: code("article.read")},
		{MenuKey: "operation-article-category", ParentKey: parent("operation"), Title: "文章分类", Path: "/operation-management/article-category", Order: 1, PermissionCode: code("article.category.read")},
		{MenuKey: "operation-asset", ParentKey: parent("operation"), Title: "素材管理", Path: "/operation-management/asset", Order: 1, PermissionCode: code("asset.folder.read")},
		{MenuKey: "operation-article-edit", ParentKey: parent("operation"), Title: "文章编辑", Path: "/operation-management/article-edit", Order: 99, PermissionCode: code("article.edit")},
		{MenuKey: "system", Title: "系统管理", Path: "/system-management", Order: 1},
		{MenuKey: "system-user", ParentKey: parent("system"), Title: "用户管理", Path: "/system-management/user", Order: 1, PermissionCode: code("system.user.read")},
		{MenuKey: "system-admin", ParentKey: parent("system"), Title: "系统管理员", Path: "/system-management/admin", Order: 1, IsRootOnly: true},
		{MenuKey: "system-role", ParentKey: parent("system"), Title: "角色管理", Path: "/system-management/role", Order: 1, IsRootOnly: true},
		{MenuKey: "system-menu", ParentKey: parent("system"), Title: "菜单管理", Path: "/system-management/menu", Order: 1, IsRootOnly: true},
		{MenuKey: "system-permission", ParentKey: parent("system"), Title: "权限管理", Path: "/system-management/permission", Order: 1, IsRootOnly: true},
		{MenuKey: "system-audit", ParentKey: parent("system"), Title: "审计日志", Path: "/system-management/audit", Order: 1, PermissionCode: code("system.audit.read")},
	}
}

// PermissionLookup resolves registered permission codes.
type PermissionLookup interface {
	FindByCode(context.Context, string) (*model.Permission, error)
}

// AuditRecorder accepts menu mutation events.
type AuditRecorder interface {
	Record(context.Context, audit.RecordInput) error
}

// Request updates mutable menu display fields.
type Request struct {
	ID       string                `json:"id" binding:"required"`
	Title    ginext.NullableString `json:"title"`
	Order    ginext.NullableInt    `json:"order"`
	IsActive ginext.NullableBool   `json:"isActive"`
}

// Validate checks menu update input.
func (r Request) Validate() error {
	if r.ID == "" {
		return response.New(response.CodeBadRequest, "菜单 ID 不能为空")
	}
	if r.Title.Set && r.Title.Value != nil {
		if len(*r.Title.Value) == 0 || len([]rune(*r.Title.Value)) > 128 {
			return response.New(response.CodeBadRequest, "菜单标题长度必须为1到128个字符")
		}
	}
	if r.Order.Set && r.Order.Value != nil && *r.Order.Value < 0 {
		return response.New(response.CodeBadRequest, "菜单排序不能小于0")
	}
	return nil
}

// Response is the public menu item shape.
type Response struct {
	ID                  string  `json:"id"`
	MenuKey             string  `json:"menuKey"`
	ParentKey           *string `json:"parentKey"`
	Title               string  `json:"title"`
	Path                string  `json:"path"`
	Order               int     `json:"order"`
	PermissionCode      *string `json:"permissionCode"`
	IsRootOnly          bool    `json:"isRootOnly"`
	IsActive            bool    `json:"isActive"`
	PermissionAvailable bool    `json:"permissionAvailable"`
}

// ListResponse is the wrapped menu list response.
type ListResponse struct {
	Items []Response `json:"items"`
	Total int        `json:"total"`
}

// Repository persists menu records.
type Repository interface {
	List(context.Context) ([]model.Menu, error)
	FindByID(context.Context, uint64) (*model.Menu, error)
	FindByMenuKey(context.Context, string) (*model.Menu, error)
	Create(context.Context, *model.Menu) (*model.Menu, error)
	Update(context.Context, uint64, map[string]any) (*model.Menu, error)
}

// Service manages menu synchronization and display updates.
type Service struct {
	repo        Repository
	permissions PermissionLookup
	audit       AuditRecorder
}

// NewService creates a menu service backed by GORM or memory when db is nil.
func NewService(db *gorm.DB, permissions PermissionLookup, auditRecorder AuditRecorder) *Service {
	if db == nil {
		return NewServiceWithRepository(newMemory(), permissions, auditRecorder)
	}
	return NewServiceWithRepository(&gormRepo{db: db}, permissions, auditRecorder)
}

// NewServiceWithRepository creates a menu service with an explicit repository.
func NewServiceWithRepository(repository Repository, permissions PermissionLookup, auditRecorder AuditRecorder) *Service {
	return &Service{repo: repository, permissions: permissions, audit: auditRecorder}
}

// Records returns menu persistence records for authorization composition.
func (s *Service) Records(ctx context.Context) ([]model.Menu, error) { return s.repo.List(ctx) }

// Sync validates the registry, inserts missing menus, and blocks structural drift.
func (s *Service) Sync(ctx context.Context) error {
	registry := RegisteredEntries()
	keys := map[string]struct{}{}
	for _, entry := range registry {
		if _, exists := keys[entry.MenuKey]; exists {
			return fmt.Errorf("菜单注册表错误：%s 的 menuKey 必须唯一", entry.MenuKey)
		}
		keys[entry.MenuKey] = struct{}{}
		if entry.PermissionCode != nil {
			if s.permissions == nil {
				return fmt.Errorf("菜单注册表错误：%s 无法校验权限 %s", entry.MenuKey, *entry.PermissionCode)
			}
			permission, err := s.permissions.FindByCode(ctx, *entry.PermissionCode)
			if err != nil {
				return err
			}
			if permission == nil {
				return fmt.Errorf("菜单注册表错误：%s 的 permissionCode %s 不是已注册权限", entry.MenuKey, *entry.PermissionCode)
			}
		}
	}
	for _, entry := range registry {
		existing, err := s.repo.FindByMenuKey(ctx, entry.MenuKey)
		if err != nil {
			return err
		}
		if existing != nil {
			continue
		}
		_, err = s.repo.Create(ctx, &model.Menu{MenuKey: entry.MenuKey, ParentKey: copyString(entry.ParentKey), Title: entry.Title, Path: entry.Path, Order: entry.Order, PermissionCode: copyString(entry.PermissionCode), IsRootOnly: entry.IsRootOnly, IsActive: true})
		if err != nil {
			return err
		}
	}
	items, err := s.repo.List(ctx)
	if err != nil {
		return err
	}
	registered := make(map[string]RegisteredEntry, len(registry))
	for _, entry := range registry {
		registered[entry.MenuKey] = entry
	}
	for _, item := range items {
		definition, ok := registered[item.MenuKey]
		if !ok {
			return fmt.Errorf("菜单注册表错误：%s 是注册表之外的菜单，请通过 Migration 清理", item.MenuKey)
		}
		if !sameStringPtr(item.ParentKey, definition.ParentKey) {
			return fmt.Errorf("菜单注册表错误：%s 的 parentKey 与注册表不一致", item.MenuKey)
		}
		if item.Path != definition.Path {
			return fmt.Errorf("菜单注册表错误：%s 的 path 与注册表不一致", item.MenuKey)
		}
		if !sameStringPtr(item.PermissionCode, definition.PermissionCode) {
			return fmt.Errorf("菜单注册表错误：%s 的 permissionCode 与注册表不一致", item.MenuKey)
		}
		if item.IsRootOnly != definition.IsRootOnly {
			return fmt.Errorf("菜单注册表错误：%s 的 isRootOnly 与注册表不一致", item.MenuKey)
		}
	}
	for _, entry := range registry {
		found := false
		for _, item := range items {
			if item.MenuKey == entry.MenuKey {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("菜单注册表错误：缺少菜单 %s", entry.MenuKey)
		}
	}
	return nil
}

// List returns all menus with permission availability, ordered by order and id.
func (s *Service) List(ctx context.Context) (ListResponse, error) {
	items, err := s.repo.List(ctx)
	if err != nil {
		return ListResponse{}, err
	}
	out := make([]Response, 0, len(items))
	for _, item := range items {
		available := true
		if item.PermissionCode != nil {
			permission, findErr := s.permissions.FindByCode(ctx, *item.PermissionCode)
			if findErr != nil {
				return ListResponse{}, findErr
			}
			available = permission != nil && permission.IsActive
		}
		out = append(out, toResponse(item, available))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Order == out[j].Order {
			return compareNumericID(out[i].ID, out[j].ID)
		}
		return out[i].Order < out[j].Order
	})
	return ListResponse{Items: out, Total: len(out)}, nil
}

// Update changes mutable menu display fields and records an audit event.
func (s *Service) Update(ctx context.Context, actorID string, req Request) (Response, error) {
	if err := req.Validate(); err != nil {
		return Response{}, err
	}
	id, err := parseID(req.ID)
	if err != nil {
		return Response{}, notFound()
	}
	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Response{}, err
	}
	if current == nil {
		return Response{}, notFound()
	}
	if !req.Title.Set && !req.Order.Set && !req.IsActive.Set {
		return Response{}, response.New(response.CodeBadRequest, "至少需要更新一个菜单展示字段")
	}
	patch := map[string]any{}
	auditChanges := map[string]any{}
	if req.Title.Set {
		if req.Title.Value == nil {
			patch["title"] = nil
			auditChanges["title"] = nil
		} else {
			patch["title"] = *req.Title.Value
			auditChanges["title"] = *req.Title.Value
		}
	}
	if req.Order.Set {
		if req.Order.Value == nil {
			patch["order"] = nil
			auditChanges["order"] = nil
		} else {
			patch["order"] = *req.Order.Value
			auditChanges["order"] = *req.Order.Value
		}
	}
	if req.IsActive.Set {
		if req.IsActive.Value == nil {
			patch["is_active"] = nil
			auditChanges["isActive"] = nil
		} else {
			patch["is_active"] = *req.IsActive.Value
			auditChanges["isActive"] = *req.IsActive.Value
		}
	}
	item, err := s.repo.Update(ctx, id, patch)
	if err != nil {
		return Response{}, err
	}
	if item == nil {
		return Response{}, notFound()
	}
	if s.audit != nil {
		details := map[string]any{"menuKey": current.MenuKey, "changes": auditChanges}
		if err := s.audit.Record(ctx, audit.RecordInput{ActorAdminID: optionalString(actorID), Action: "menu.update", ResourceType: "menu", TargetID: &req.ID, Details: details}); err != nil {
			return Response{}, err
		}
	}
	available := true
	if item.PermissionCode != nil && s.permissions != nil {
		permission, findErr := s.permissions.FindByCode(ctx, *item.PermissionCode)
		if findErr != nil {
			return Response{}, findErr
		}
		available = permission != nil && permission.IsActive
	}
	return toResponse(*item, available), nil
}

// SetActive enables or disables one menu.
func (s *Service) SetActive(ctx context.Context, actorID, id string, active bool) (Response, error) {
	return s.Update(ctx, actorID, Request{ID: id, IsActive: ginext.NullableBool{Set: true, Value: &active}})
}

// RegisterRoutes installs menu management endpoints.
func RegisterRoutes(router gin.IRouter, s *Service, guard middleware.Guard) {
	root := middleware.Access{Role: middleware.Admin, Root: true}
	router.GET("/menu/list", guard(root), ginext.Wrap(func(c *gin.Context) (ListResponse, error) { return s.List(c.Request.Context()) }))
	router.POST("/menu/update", guard(root), ginext.WrapJSON(func(c *gin.Context, req Request) (Response, error) {
		return s.Update(c.Request.Context(), middleware.Current(c).ID, req)
	}))
	router.POST("/menu/enable", guard(root), ginext.WrapJSON(func(c *gin.Context, req StatusRequest) (Response, error) {
		return s.SetActive(c.Request.Context(), middleware.Current(c).ID, req.ID, true)
	}))
	router.POST("/menu/disable", guard(root), ginext.WrapJSON(func(c *gin.Context, req StatusRequest) (Response, error) {
		return s.SetActive(c.Request.Context(), middleware.Current(c).ID, req.ID, false)
	}))
}

func toResponse(item model.Menu, permissionAvailable bool) Response {
	return Response{ID: strconv.FormatUint(item.ID, 10), MenuKey: item.MenuKey, ParentKey: copyString(item.ParentKey), Title: item.Title, Path: item.Path, Order: item.Order, PermissionCode: copyString(item.PermissionCode), IsRootOnly: item.IsRootOnly, IsActive: item.IsActive, PermissionAvailable: permissionAvailable}
}
func copyString(value *string) *string {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}
func sameStringPtr(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
func optionalString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}
func compareNumericID(left, right string) bool {
	l, _ := strconv.ParseUint(left, 10, 64)
	r, _ := strconv.ParseUint(right, 10, 64)
	return l < r
}
func parseID(value string) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	if err != nil || id == 0 {
		return 0, response.New(response.CodeBadRequest, "菜单 ID 无效")
	}
	return id, nil
}
func notFound() error { return response.New(response.CodeNotFound, "菜单不存在") }

type gormRepo struct{ db *gorm.DB }

func (r *gormRepo) List(ctx context.Context) ([]model.Menu, error) {
	var items []model.Menu
	err := r.db.WithContext(ctx).Order("`order` ASC").Order("id ASC").Find(&items).Error
	return items, err
}
func (r *gormRepo) FindByID(ctx context.Context, id uint64) (*model.Menu, error) {
	var item model.Menu
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}
func (r *gormRepo) FindByMenuKey(ctx context.Context, key string) (*model.Menu, error) {
	var item model.Menu
	if err := r.db.WithContext(ctx).Where("menu_key = ?", key).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}
func (r *gormRepo) Create(ctx context.Context, item *model.Menu) (*model.Menu, error) {
	if err := r.db.WithContext(ctx).Create(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}
func (r *gormRepo) Update(ctx context.Context, id uint64, p map[string]any) (*model.Menu, error) {
	if len(p) == 0 {
		return r.FindByID(ctx, id)
	}
	if err := r.db.WithContext(ctx).Model(&model.Menu{}).Where("id = ?", id).Updates(p).Error; err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}

type memoryRepo struct {
	mu     sync.Mutex
	nextID uint64
	items  map[uint64]model.Menu
}

func newMemory() Repository { return &memoryRepo{nextID: 1, items: map[uint64]model.Menu{}} }
func (r *memoryRepo) List(_ context.Context) ([]model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]model.Menu, 0, len(r.items))
	for _, item := range r.items {
		out = append(out, cloneMenu(item))
	}
	return out, nil
}
func (r *memoryRepo) FindByID(_ context.Context, id uint64) (*model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	copied := cloneMenu(item)
	return &copied, nil
}
func (r *memoryRepo) FindByMenuKey(_ context.Context, key string) (*model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, item := range r.items {
		if item.MenuKey == key {
			copied := cloneMenu(item)
			return &copied, nil
		}
	}
	return nil, nil
}
func (r *memoryRepo) Create(_ context.Context, item *model.Menu) (*model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if item.ID == 0 {
		item.ID = r.nextID
	}
	if item.ID >= r.nextID {
		r.nextID = item.ID + 1
	}
	now := time.Now().UTC()
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = now
	}
	copied := cloneMenu(*item)
	r.items[copied.ID] = copied
	result := cloneMenu(copied)
	return &result, nil
}
func (r *memoryRepo) Update(_ context.Context, id uint64, p map[string]any) (*model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	if raw, exists := p["title"]; exists {
		value, ok := raw.(string)
		if !ok {
			return nil, errors.New("NOT NULL constraint failed: menu.title")
		}
		item.Title = value
	}
	if raw, exists := p["order"]; exists {
		value, ok := raw.(int)
		if !ok {
			return nil, errors.New("NOT NULL constraint failed: menu.order")
		}
		item.Order = value
	}
	if raw, exists := p["is_active"]; exists {
		value, ok := raw.(bool)
		if !ok {
			return nil, errors.New("NOT NULL constraint failed: menu.is_active")
		}
		item.IsActive = value
	}
	item.UpdatedAt = time.Now().UTC()
	r.items[id] = item
	result := cloneMenu(item)
	return &result, nil
}
func cloneMenu(item model.Menu) model.Menu {
	item.ParentKey = copyString(item.ParentKey)
	item.PermissionCode = copyString(item.PermissionCode)
	return item
}
