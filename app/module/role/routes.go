package role

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/role/dto"
)

// RegisterRoutes installs role list and mutation endpoints.
func RegisterRoutes(router gin.IRouter, service *Service, guard middleware.Guard) {
	root := middleware.Access{Role: middleware.Admin, Root: true}
	router.GET("/role/list", guard(root), ginext.Wrap(func(c *gin.Context) (dto.Page, error) {
		var query dto.ListQuery
		if err := ginext.Query(c, &query); err != nil {
			return dto.Page{}, err
		}
		return service.ListRoles(c.Request.Context(), query)
	}))
	router.POST("/role/create", guard(root), ginext.WrapJSON(func(c *gin.Context, input dto.CreateRequest) (dto.Response, error) {
		return service.CreateRole(c.Request.Context(), middleware.Current(c).ID, dto.CreateInput{Code: input.Code, Name: input.Name, Description: input.Description})
	}))
	router.POST("/role/update", guard(root), ginext.WrapJSON(func(c *gin.Context, input dto.UpdateRequest) (dto.Response, error) {
		return service.UpdateRole(c.Request.Context(), middleware.Current(c).ID, dto.UpdateInput{ID: input.ID, Name: input.Name, Description: input.Description, IsActive: input.IsActive})
	}))
	router.POST("/role/soft-delete", guard(root), ginext.WrapJSON(func(c *gin.Context, input dto.IDRequest) (any, error) {
		return nil, service.SoftDeleteRole(c.Request.Context(), middleware.Current(c).ID, input.ID)
	}))
	router.POST("/role/permission-bind", guard(root), ginext.WrapJSON(func(c *gin.Context, input dto.BindingInput) (any, error) {
		return nil, service.BindPermissions(c.Request.Context(), middleware.Current(c).ID, input.RoleID, input.PermissionIDs)
	}))
	router.POST("/role/permission-unbind", guard(root), ginext.WrapJSON(func(c *gin.Context, input dto.BindingInput) (any, error) {
		return nil, service.UnbindPermissions(c.Request.Context(), middleware.Current(c).ID, input.RoleID, input.PermissionIDs)
	}))
}
