package permission

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
)

type statusRequest struct {
	ID string `json:"id" binding:"required"`
}

func registerStatusRoute(router gin.IRouter, service *Service, guard middleware.Guard, enable bool) {
	path := "/permission/disable"
	if enable {
		path = "/permission/enable"
	}
	router.POST(path, guard(middleware.Access{Role: middleware.Admin, Root: true}), ginext.WrapJSON(func(c *gin.Context, input statusRequest) (PermissionResponse, error) {
		actor := middleware.Current(c)
		item, err := service.SetActive(c.Request.Context(), actor.ID, input.ID, enable)
		if err != nil {
			return PermissionResponse{}, err
		}
		return item, nil
	}))
}
