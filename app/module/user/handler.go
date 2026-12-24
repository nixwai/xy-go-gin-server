package user

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Register adds the current-user and administrator user-management routes.
func Register(router gin.IRouter, service *Service, guard middleware.Guard) {
	handler := &Handler{service: service}
	group := router.Group("/user")
	group.GET("/me", guard(middleware.Access{Role: middleware.User}), ginext.Wrap(handler.me))
	group.GET("/list", guard(middleware.Access{Role: middleware.Admin, Permission: "system.user.read"}), ginext.WrapQuery(handler.list))
	group.POST("/update", guard(middleware.Access{Role: middleware.Admin, Permission: "system.user.update"}), ginext.WrapJSON(handler.update))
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

// Validate checks user list pagination and filter values.
func (q ListQuery) Validate() error {
	if q.Page < 0 || q.PageSize < 0 || q.PageSize > 100 {
		return response.New(response.CodeBadRequest, "分页参数错误")
	}
	return nil
}

// Validate checks the update identifier before service execution.
func (r UpdateRequest) Validate() error {
	if strings.TrimSpace(r.ID) == "" {
		return response.New(response.CodeBadRequest, "用户 ID 无效")
	}
	return nil
}
