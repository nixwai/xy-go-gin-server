package admin

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
)

// RegisterRoutes installs the eight administrator endpoints from the Nest contract.
func RegisterRoutes(router gin.IRouter, service *Service, authorization AuthorizationReader, guard middleware.Guard) {
	adminAccess := middleware.Access{Role: middleware.Admin}
	rootAccess := middleware.Access{Role: middleware.Admin, Root: true}
	router.GET("/admin/me", guard(adminAccess), ginext.Wrap(func(c *gin.Context) (MeResponse, error) {
		actor := middleware.Current(c)
		profile, err := service.GetMe(c.Request.Context(), actor.ID)
		if err != nil {
			return MeResponse{}, err
		}
		view := AuthorizationView{}
		if authorization != nil {
			view, err = authorization.GetAuthorization(c.Request.Context(), actor.ID)
			if err != nil {
				return MeResponse{}, err
			}
		}
		return MeResponse{PublicAdmin: profile, AuthorizationView: view}, nil
	}))
	router.GET("/admin/list", guard(rootAccess), ginext.Wrap(func(c *gin.Context) (ListResult, error) {
		var query ListQuery
		if err := ginext.Query(c, &query); err != nil {
			return ListResult{}, err
		}
		return service.ListAdmins(c.Request.Context(), query)
	}))
	router.POST("/admin/create", guard(rootAccess), ginext.WrapJSON(func(c *gin.Context, input CreateRequest) (PublicAdmin, error) {
		actor := middleware.Current(c)
		password, err := service.decryptRequiredPassword(input.Password, "密码")
		if err != nil {
			return PublicAdmin{}, err
		}
		current, err := service.decryptOptionalPassword(input.CurrentPassword, "当前密码")
		if err != nil {
			return PublicAdmin{}, err
		}
		return service.CreateAdmin(c.Request.Context(), actor.ID, CreateInput{Username: input.Username, Password: password, IsRoot: input.IsRoot, CurrentPassword: current})
	}))
	router.POST("/admin/update", guard(rootAccess), ginext.WrapJSON(func(c *gin.Context, input UpdateRequest) (PublicAdmin, error) {
		actor := middleware.Current(c)
		password, err := service.decryptOptionalPassword(input.Password, "密码")
		if err != nil {
			return PublicAdmin{}, err
		}
		current, err := service.decryptOptionalPassword(input.CurrentPassword, "当前密码")
		if err != nil {
			return PublicAdmin{}, err
		}
		username, usernameSet, usernameNull := nullableStringUpdate(input.Username)
		isActive, isActiveSet, isActiveNull := nullableBoolUpdate(input.IsActive)
		isRoot, isRootSet, isRootNull := nullableBoolUpdate(input.IsRoot)
		return service.UpdateAdmin(c.Request.Context(), actor.ID, UpdateInput{
			ID: input.ID, Username: username, UsernameSet: usernameSet, UsernameNull: usernameNull,
			Password: password, IsActive: isActive, IsActiveSet: isActiveSet, IsActiveNull: isActiveNull,
			IsRoot: isRoot, IsRootSet: isRootSet, IsRootNull: isRootNull, CurrentPassword: current,
		})
	}))
	router.POST("/admin/reset-password", guard(rootAccess), ginext.WrapJSON(func(c *gin.Context, input ResetPasswordRequest) (PublicAdmin, error) {
		actor := middleware.Current(c)
		password, err := service.decryptRequiredPassword(input.Password, "密码")
		if err != nil {
			return PublicAdmin{}, err
		}
		current, err := service.decryptRequiredPassword(input.CurrentPassword, "当前密码")
		if err != nil {
			return PublicAdmin{}, err
		}
		return service.ResetAdminPassword(c.Request.Context(), actor.ID, input.ID, password, current)
	}))
	router.POST("/admin/soft-delete", guard(rootAccess), ginext.WrapJSON(func(c *gin.Context, input SoftDeleteRequest) (any, error) {
		actor := middleware.Current(c)
		current, err := service.decryptOptionalPassword(input.CurrentPassword, "当前密码")
		if err != nil {
			return nil, err
		}
		return nil, service.SoftDeleteAdmin(c.Request.Context(), actor.ID, input.ID, current)
	}))
	router.POST("/admin/role-bind", guard(rootAccess), ginext.WrapJSON(func(c *gin.Context, input RoleBindingRequest) (any, error) {
		actor := middleware.Current(c)
		return nil, service.BindRole(c.Request.Context(), actor.ID, input.AdminID, input.RoleID)
	}))
	router.POST("/admin/role-unbind", guard(rootAccess), ginext.WrapJSON(func(c *gin.Context, input RoleBindingRequest) (any, error) {
		actor := middleware.Current(c)
		return nil, service.UnbindRole(c.Request.Context(), actor.ID, input.AdminID, input.RoleID)
	}))
}

func nullableStringUpdate(value ginext.NullableString) (*string, bool, bool) {
	if !value.Set {
		return nil, false, false
	}
	if value.Value == nil {
		return nil, true, true
	}
	return value.Value, true, false
}

func nullableBoolUpdate(value ginext.NullableBool) (*bool, bool, bool) {
	if !value.Set {
		return nil, false, false
	}
	if value.Value == nil {
		return nil, true, true
	}
	return value.Value, true, false
}
