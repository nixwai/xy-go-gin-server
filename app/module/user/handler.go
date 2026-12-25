package user

import (
	"net/url"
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
	if len([]rune(q.ID)) > 64 || len([]rune(q.OpenID)) > 128 || len([]rune(q.UnionID)) > 128 || len([]rune(q.Nickname)) > 128 {
		return response.New(response.CodeBadRequest, "用户查询参数过长")
	}
	return nil
}

// Validate checks the update identifier and editable profile fields.
func (r UpdateRequest) Validate() error {
	if r.ID == "" {
		return response.New(response.CodeBadRequest, "用户 ID 无效")
	}
	if r.Nickname.Set && r.Nickname.Value != nil && len([]rune(*r.Nickname.Value)) > 128 {
		return response.New(response.CodeBadRequest, "昵称不能超过128个字符")
	}
	if r.AvatarURL.Set && r.AvatarURL.Value != nil {
		raw := *r.AvatarURL.Value
		if len([]rune(raw)) > 512 {
			return response.New(response.CodeBadRequest, "头像地址不能超过512个字符")
		}
		parsed, err := url.Parse(raw)
		if err != nil || strings.TrimSpace(raw) != raw || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return response.New(response.CodeBadRequest, "头像地址必须是合法的 HTTP(S) URL")
		}
	}
	return nil
}
