package menu

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Request struct {
	ID             string  `json:"id"`
	Title          *string `json:"title"`
	Path           *string `json:"path"`
	Order          *int    `json:"order"`
	PermissionCode *string `json:"permissionCode"`
	IsRootOnly     *bool   `json:"isRootOnly"`
}
type Response struct {
	ID             string  `json:"id"`
	MenuKey        string  `json:"menuKey"`
	ParentKey      *string `json:"parentKey"`
	Title          string  `json:"title"`
	Path           string  `json:"path"`
	Order          int     `json:"order"`
	PermissionCode *string `json:"permissionCode"`
	IsRootOnly     bool    `json:"isRootOnly"`
	IsActive       bool    `json:"isActive"`
	CreatedAt      string  `json:"createdAt"`
	UpdatedAt      string  `json:"updatedAt"`
}
type Repository interface {
	List(context.Context) ([]model.Menu, error)
	Update(context.Context, uint64, map[string]any) (*model.Menu, error)
	SetActive(context.Context, uint64, bool) (*model.Menu, error)
}
type Service struct{ repo Repository }

func NewService(db *gorm.DB) *Service {
	if db == nil {
		return &Service{repo: newMemory()}
	}
	return &Service{repo: &gormRepo{db: db}}
}
func NewServiceWithRepository(repo Repository) *Service { return &Service{repo: repo} }

// Records returns menu persistence records for authorization composition.
func (s *Service) Records(ctx context.Context) ([]model.Menu, error) { return s.repo.List(ctx) }

func (s *Service) List(ctx context.Context) ([]Response, error) {
	items, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Response, 0, len(items))
	for _, item := range items {
		out = append(out, toResponse(item))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Order == out[j].Order {
			return out[i].ID < out[j].ID
		}
		return out[i].Order < out[j].Order
	})
	return out, nil
}
func (s *Service) Update(ctx context.Context, req Request) (Response, error) {
	id, err := parseID(req.ID)
	if err != nil {
		return Response{}, err
	}
	patch := map[string]any{}
	if req.Title != nil {
		patch["title"] = strings.TrimSpace(*req.Title)
	}
	if req.Path != nil {
		patch["path"] = strings.TrimSpace(*req.Path)
	}
	if req.Order != nil {
		patch["sort_order"] = *req.Order
	}
	if req.PermissionCode != nil {
		patch["permission_code"] = req.PermissionCode
	}
	if req.IsRootOnly != nil {
		patch["is_root_only"] = *req.IsRootOnly
	}
	if len(patch) == 0 {
		return Response{}, response.New(response.CodeBadRequest, "没有可更新字段")
	}
	item, err := s.repo.Update(ctx, id, patch)
	if err != nil {
		return Response{}, err
	}
	if item == nil {
		return Response{}, notFound()
	}
	return toResponse(*item), nil
}
func (s *Service) SetActive(ctx context.Context, id string, active bool) (Response, error) {
	value, err := parseID(id)
	if err != nil {
		return Response{}, err
	}
	item, err := s.repo.SetActive(ctx, value, active)
	if err != nil {
		return Response{}, err
	}
	if item == nil {
		return Response{}, notFound()
	}
	return toResponse(*item), nil
}
func RegisterRoutes(router gin.IRouter, s *Service, guard middleware.Guard) {
	root := middleware.Access{Role: middleware.Admin, Root: true}
	router.GET("/menu/list", guard(root), ginext.Wrap(func(c *gin.Context) ([]Response, error) { return s.List(c.Request.Context()) }))
	router.POST("/menu/update", guard(root), ginext.WrapJSON(func(c *gin.Context, req Request) (Response, error) { return s.Update(c.Request.Context(), req) }))
	router.POST("/menu/enable", guard(root), ginext.WrapJSON(func(c *gin.Context, req struct {
		ID string `json:"id"`
	}) (Response, error) {
		return s.SetActive(c.Request.Context(), req.ID, true)
	}))
	router.POST("/menu/disable", guard(root), ginext.WrapJSON(func(c *gin.Context, req struct {
		ID string `json:"id"`
	}) (Response, error) {
		return s.SetActive(c.Request.Context(), req.ID, false)
	}))
}
func toResponse(item model.Menu) Response {
	return Response{ID: fmtID(item.ID), MenuKey: item.MenuKey, ParentKey: item.ParentKey, Title: item.Title, Path: item.Path, Order: item.Order, PermissionCode: item.PermissionCode, IsRootOnly: item.IsRootOnly, IsActive: item.IsActive, CreatedAt: ginext.Time(item.CreatedAt), UpdatedAt: ginext.Time(item.UpdatedAt)}
}
func fmtID(id uint64) string { return strconv.FormatUint(id, 10) }
func parseID(value string) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	if err != nil || id == 0 {
		return 0, response.New(response.CodeBadRequest, "菜单 ID 无效")
	}
	return id, nil
}
func notFound() error {
	err := response.New(response.CodeNotFound, "菜单不存在")
	err.Status = 404
	return err
}

type gormRepo struct{ db *gorm.DB }

func (r *gormRepo) List(ctx context.Context) ([]model.Menu, error) {
	var items []model.Menu
	err := r.db.WithContext(ctx).Where("is_active = 1 OR is_active = 0").Find(&items).Error
	return items, err
}
func (r *gormRepo) Update(ctx context.Context, id uint64, p map[string]any) (*model.Menu, error) {
	if err := r.db.WithContext(ctx).Model(&model.Menu{}).Where("id = ?", id).Updates(p).Error; err != nil {
		return nil, err
	}
	var item model.Menu
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}
func (r *gormRepo) SetActive(ctx context.Context, id uint64, a bool) (*model.Menu, error) {
	return r.Update(ctx, id, map[string]any{"is_active": a})
}

type memoryRepo struct {
	mu    sync.Mutex
	items map[uint64]model.Menu
}

func newMemory() Repository { return &memoryRepo{items: map[uint64]model.Menu{}} }
func (r *memoryRepo) List(_ context.Context) ([]model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]model.Menu, 0, len(r.items))
	for _, item := range r.items {
		out = append(out, item)
	}
	return out, nil
}
func (r *memoryRepo) Update(_ context.Context, id uint64, p map[string]any) (*model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	for k, v := range p {
		switch k {
		case "title":
			item.Title = v.(string)
		case "path":
			item.Path = v.(string)
		case "sort_order":
			item.Order = v.(int)
		case "permission_code":
			item.PermissionCode = v.(*string)
		case "is_root_only":
			item.IsRootOnly = v.(bool)
		}
	}
	item.UpdatedAt = time.Now().UTC()
	r.items[id] = item
	return &item, nil
}
func (r *memoryRepo) SetActive(_ context.Context, id uint64, a bool) (*model.Menu, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	item.IsActive = a
	item.UpdatedAt = time.Now().UTC()
	r.items[id] = item
	return &item, nil
}
