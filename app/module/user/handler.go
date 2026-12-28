package user

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
)

// Handler 暴露用户 HTTP 端点。
type Handler struct {
	service *Service
}

// NewHandler 创建用户处理器。
func NewHandler(service *Service) *Handler { return &Handler{service: service} }

// Register 注册当前用户和管理员用户管理路由。
func Register(router gin.IRouter, service *Service, guard middleware.Guard) {
	NewHandler(service).RegisterRoutes(router, guard)
}

// RegisterRoutes 在提供的路由器上注册用户端点。
func (h *Handler) RegisterRoutes(router gin.IRouter, guard middleware.Guard) {
	group := router.Group("/user")
	group.GET("/me", guard(middleware.Access{Role: middleware.User}), ginext.Wrap(h.me))
	group.GET("/list", guard(middleware.Access{Role: middleware.Admin, Permission: "system.user.read"}), ginext.WrapQuery(h.list))
	group.POST("/update", guard(middleware.Access{Role: middleware.Admin, Permission: "system.user.update"}), ginext.WrapJSON(h.update))
}

func (h *Handler) me(c *gin.Context) (ProfileResponse, error) {
	return h.service.GetProfile(c.Request.Context(), middleware.Current(c).ID)
}
func (h *Handler) list(c *gin.Context, query ListQuery) (Page, error) {
	return h.service.ListUsers(c.Request.Context(), query)
}
func (h *Handler) update(c *gin.Context, input UpdateRequest) (UserResponse, error) {
	return h.service.UpdateUser(c.Request.Context(), middleware.Current(c).ID, input)
}
