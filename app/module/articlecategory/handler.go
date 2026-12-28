package articlecategory

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/dto"
)

// Handler 暴露分类 HTTP 端点。
type Handler struct{ service *Service }

// NewHandler 创建分类 HTTP 处理器。
func NewHandler(service *Service) *Handler { return &Handler{service: service} }

// RegisterRoutes 在 /article/category 下注册文章分类端点。
func RegisterRoutes(rg *gin.RouterGroup, handler *Handler, guard middleware.Guard) {
	group := rg.Group("/article/category")
	group.GET("/list", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.read"}), ginext.WrapQuery(handler.List))
	group.POST("/create", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.create"}), ginext.WrapJSON(handler.Create))
	group.POST("/update", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.update"}), ginext.WrapJSON(handler.Update))
	group.POST("/soft-delete", guard(middleware.Access{Role: middleware.Admin, Permission: "article.category.delete"}), ginext.WrapJSON(handler.SoftDelete))
}

// List 处理分类分页列表。
func (h *Handler) List(c *gin.Context, query dto.CategoryQuery) (dto.CategoryPage, error) {
	return h.service.List(c.Request.Context(), query)
}

// Create 处理分类创建。
func (h *Handler) Create(c *gin.Context, request dto.CreateRequest) (dto.CategoryResponse, error) {
	actor := middleware.Current(c)
	return h.service.Create(c.Request.Context(), actor.ID, request)
}

// Update 处理分类编辑。
func (h *Handler) Update(c *gin.Context, request dto.UpdateRequest) (dto.CategoryResponse, error) {
	return h.service.Update(c.Request.Context(), request)
}

// SoftDelete 处理分类删除。
func (h *Handler) SoftDelete(c *gin.Context, request dto.IDRequest) (any, error) {
	if err := h.service.SoftDelete(c.Request.Context(), request.ID); err != nil {
		return nil, err
	}
	return nil, nil
}

// Options 处理分类选择器分页查询。
func (h *Handler) Options(c *gin.Context, query dto.CategoryQuery) (dto.OptionPage, error) {
	return h.service.Options(c.Request.Context(), query)
}

// SetReferences 设置文章领域的分类引用检查能力。
func (h *Handler) SetReferences(references ReferencePort) {
	h.service.SetReferences(references)
}

// FindByID 按 ID 读取分类；不存在时返回 nil。
func (h *Handler) FindByID(ctx context.Context, id uint64, lock bool) (string, bool, error) {
	return h.service.FindByID(ctx, id, lock)
}

// FindMany 批量读取指定分类。
func (h *Handler) FindMany(ctx context.Context, ids []uint64) (map[uint64]string, error) {
	return h.service.FindMany(ctx, ids)
}

// LockForReference 读取并锁定用于文章改动的分类。
func (h *Handler) LockForReference(ctx context.Context, id uint64) (string, bool, error) {
	return h.service.LockForReference(ctx, id)
}

// OptionsData 返回分类选择器分页数据。
func (h *Handler) OptionsData(ctx context.Context, query CategoryQuery) (OptionPage, error) {
	return h.service.Options(ctx, query)
}
