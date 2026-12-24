package articlecategory

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"gorm.io/gorm"
)

// AdminNameResolver resolves an administrator display name for category snapshots.
type AdminNameResolver func(context.Context, string) (string, error)

// ReferencePort checks references owned by the article domain.
type ReferencePort interface {
	HasCategoryReferences(context.Context, uint64) (bool, error)
}

// Store defines category persistence.
type Store interface {
	List(context.Context, CategoryQuery) ([]model.ArticleCategory, int64, error)
	FindByID(context.Context, uint64, bool) (*model.ArticleCategory, error)
	FindMany(context.Context, []uint64) ([]model.ArticleCategory, error)
	Create(context.Context, *model.ArticleCategory) error
	Update(context.Context, uint64, map[string]any) error
	SoftDelete(context.Context, uint64) error
	Run(context.Context, func(context.Context, Store) error) error
}

// CategoryQuery contains category list filters.
type CategoryQuery struct {
	Page          int    `form:"page"`
	PageSize      int    `form:"pageSize"`
	Name          string `form:"name"`
	CreatedByName string `form:"createdByName"`
	CreatedFrom   string `form:"createdFrom"`
	CreatedTo     string `form:"createdTo"`
}

func (q CategoryQuery) normalized() (CategoryQuery, error) {
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 20
	}
	if q.Page < 1 || q.PageSize < 1 || q.PageSize > 100 {
		return CategoryQuery{}, badRequest("分页参数错误")
	}
	return q, nil
}

// CategoryOption is a category selector value.
type CategoryOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CategoryPage is the category list response.
// OptionPage is the category selector page.
type OptionPage struct {
	Items           []CategoryOption `json:"items"`
	Total           int64            `json:"total"`
	Page            int              `json:"page"`
	PageSize        int              `json:"pageSize"`
	TotalPages      int              `json:"totalPages"`
	HasNextPage     bool             `json:"hasNextPage"`
	HasPreviousPage bool             `json:"hasPreviousPage"`
}

// CategoryPage is the category list response.
type CategoryPage struct {
	Items           []CategoryResponse `json:"items"`
	Total           int64              `json:"total"`
	Page            int                `json:"page"`
	PageSize        int                `json:"pageSize"`
	TotalPages      int                `json:"totalPages"`
	HasNextPage     bool               `json:"hasNextPage"`
	HasPreviousPage bool               `json:"hasPreviousPage"`
}

// CategoryResponse is the public category representation.
type CategoryResponse struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	SortOrder     int    `json:"sortOrder"`
	CreatedBy     string `json:"createdBy"`
	CreatedByName string `json:"createdByName"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

// IDRequest identifies a category.
type IDRequest struct {
	ID string `json:"id"`
}

// CreateRequest creates a category.
type CreateRequest struct {
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}

// UpdateRequest updates selected category fields.
type UpdateRequest struct {
	ID        string  `json:"id"`
	Name      *string `json:"name"`
	SortOrder *int    `json:"sortOrder"`
}

// NewHandler creates the category HTTP handler.
func NewHandler(service *Service) *Handler { return &Handler{service: service} }

// Handler exposes category HTTP endpoints.
type Handler struct{ service *Service }

// NewRepository creates a GORM category repository.
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

// Repository persists categories with GORM.
type Repository struct{ db *gorm.DB }

// NewService creates the category application service.
func NewService(store Store, references ReferencePort, adminName AdminNameResolver) *Service {
	return &Service{store: store, references: references, adminName: adminName}
}

// Service manages category lifecycle and its deletion invariant.
type Service struct {
	store      Store
	references ReferencePort
	adminName  AdminNameResolver
}

// SetReferences attaches article-domain reference checks after both modules are wired.
func (h *Handler) SetReferences(references ReferencePort) { h.service.references = references }

// FindByID exposes the category read port to the article domain.
func (h *Handler) FindByID(ctx context.Context, id uint64, lock bool) (string, bool, error) {
	return h.service.FindByID(ctx, id, lock)
}

// FindMany exposes the category batch read port to the article domain.
func (h *Handler) FindMany(ctx context.Context, ids []uint64) (map[uint64]string, error) {
	return h.service.FindMany(ctx, ids)
}

// LockForReference exposes the category mutation read port to the article domain.
func (h *Handler) LockForReference(ctx context.Context, id uint64) (string, bool, error) {
	return h.service.LockForReference(ctx, id)
}

// OptionsData returns category selector data for cross-module composition.
func (h *Handler) OptionsData(ctx context.Context, query CategoryQuery) (OptionPage, error) {
	return h.service.Options(ctx, query)
}
