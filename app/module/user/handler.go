package user

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
)

// Handler exposes user HTTP endpoints.
type Handler struct {
	service *Service
}

// NewHandler constructs a user handler.
func NewHandler(service *Service) *Handler { return &Handler{service: service} }

// Register adds the current-user and administrator user-management routes.
func Register(router gin.IRouter, service *Service, guard middleware.Guard) {
	NewHandler(service).RegisterRoutes(router, guard)
}

// RegisterRoutes registers the user endpoints on the provided router.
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
