package audit

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/dto"
)

// RegisterRoutes installs the audit options and cursor-list endpoints.
func RegisterRoutes(router gin.IRouter, service *Service, guard middleware.Guard) {
	router.GET("/audit/options", guard(middleware.Access{Role: middleware.Admin, Permission: "system.audit.read"}), ginext.Wrap(func(*gin.Context) (dto.Options, error) {
		return service.GetOptions(), nil
	}))
	router.GET("/audit/list", guard(middleware.Access{Role: middleware.Admin, Permission: "system.audit.read"}), ginext.Wrap(func(c *gin.Context) (dto.Page, error) {
		var query dto.ListQuery
		if err := ginext.Query(c, &query); err != nil {
			return dto.Page{}, err
		}
		return service.List(c.Request.Context(), query)
	}))
}
