package articlecategory

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
)

// RegisterRoutes registers article category endpoints under /article/category.
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	group := rg.Group("/article/category")
	group.GET("/list", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.read"}), ginext.WrapQuery(handler.List))
	group.POST("/create", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.create"}), ginext.WrapJSON(handler.Create))
	group.POST("/update", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.update"}), ginext.WrapJSON(handler.Update))
	group.POST("/soft-delete", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.delete"}), ginext.WrapJSON(handler.SoftDelete))
}

// List handles category pagination.
func (h *Handler) List(c *gin.Context, query CategoryQuery) (CategoryPage, error) {
	return h.service.List(c.Request.Context(), query)
}

// Create handles category creation.
func (h *Handler) Create(c *gin.Context, request CreateRequest) (CategoryResponse, error) {
	actor := middleware.Current(c)
	return h.service.Create(c.Request.Context(), actor.ID, request)
}

// Update handles category edits.
func (h *Handler) Update(c *gin.Context, request UpdateRequest) (CategoryResponse, error) {
	return h.service.Update(c.Request.Context(), request)
}

// SoftDelete handles category deletion.
func (h *Handler) SoftDelete(c *gin.Context, request IDRequest) (any, error) {
	if err := h.service.SoftDelete(c.Request.Context(), request.ID); err != nil {
		return nil, err
	}
	return nil, nil
}

// Options handles category selector pagination.
func (h *Handler) Options(c *gin.Context, query CategoryQuery) (OptionPage, error) {
	return h.service.Options(c.Request.Context(), query)
}
