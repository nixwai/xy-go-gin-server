package permission

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/permission/dto"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// RegisterRoutes installs the four permission catalog endpoints.
func RegisterRoutes(router gin.IRouter, service *Service, guard middleware.Guard) {
	root := middleware.Access{Role: middleware.Admin, Root: true}
	router.GET("/permission/list", guard(root), func(c *gin.Context) {
		items, err := service.ListGroups(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.OK(c, map[string]any{"groups": items, "total": countGroups(items)})
	})
	router.GET("/permission/assignable-list", guard(root), func(c *gin.Context) {
		items, err := service.ListAssignableGroups(c.Request.Context())
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.OK(c, map[string]any{"groups": items, "total": countGroups(items)})
	})
	registerStatusRoute(router, service, guard, true)
	registerStatusRoute(router, service, guard, false)
}

func registerStatusRoute(router gin.IRouter, service *Service, guard middleware.Guard, enable bool) {
	path := "/permission/disable"
	if enable {
		path = "/permission/enable"
	}
	router.POST(path, guard(middleware.Access{Role: middleware.Admin, Root: true}), ginext.WrapJSON(func(c *gin.Context, input dto.StatusRequest) (dto.PermissionResponse, error) {
		actor := middleware.Current(c)
		item, err := service.SetActive(c.Request.Context(), actor.ID, input.ID, enable)
		if err != nil {
			return dto.PermissionResponse{}, err
		}
		return item, nil
	}))
}
