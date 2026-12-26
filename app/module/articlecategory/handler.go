package articlecategory

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/dto"
)

// Handler exposes category HTTP endpoints.
type Handler struct{ service *Service }

// NewHandler creates the category HTTP handler.
func NewHandler(service *Service) *Handler { return &Handler{service: service} }

// RegisterRoutes registers article category endpoints under /article/category.
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	group := rg.Group("/article/category")
	group.GET("/list", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.read"}), ginext.WrapQuery(handler.List))
	group.POST("/create", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.create"}), ginext.WrapJSON(handler.Create))
	group.POST("/update", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.update"}), ginext.WrapJSON(handler.Update))
	group.POST("/soft-delete", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.delete"}), ginext.WrapJSON(handler.SoftDelete))
}

// List handles category pagination.
func (h *Handler) List(c *gin.Context, query dto.CategoryQuery) (dto.CategoryPage, error) {
	return h.service.List(c.Request.Context(), query)
}

// Create handles category creation.
func (h *Handler) Create(c *gin.Context, request dto.CreateRequest) (dto.CategoryResponse, error) {
	actor := middleware.Current(c)
	return h.service.Create(c.Request.Context(), actor.ID, request)
}

// Update handles category edits.
func (h *Handler) Update(c *gin.Context, request dto.UpdateRequest) (dto.CategoryResponse, error) {
	return h.service.Update(c.Request.Context(), request)
}

// SoftDelete handles category deletion.
func (h *Handler) SoftDelete(c *gin.Context, request dto.IDRequest) (any, error) {
	if err := h.service.SoftDelete(c.Request.Context(), request.ID); err != nil {
		return nil, err
	}
	return nil, nil
}

// Options handles category selector pagination.
func (h *Handler) Options(c *gin.Context, query dto.CategoryQuery) (dto.OptionPage, error) {
	return h.service.Options(c.Request.Context(), query)
}

// SetReferences attaches article-domain reference checks after both modules are wired.
func (h *Handler) SetReferences(references ReferencePort) {
	h.service.SetReferences(references)
}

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
