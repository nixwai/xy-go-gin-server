package menu

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/menu/dto"
)

// RegisterRoutes installs menu management endpoints.
func RegisterRoutes(router gin.IRouter, s *Service, guard middleware.Guard) {
	root := middleware.Access{Role: middleware.Admin, Root: true}
	router.GET("/menu/list", guard(root), ginext.Wrap(func(c *gin.Context) (dto.ListResponse, error) { return s.List(c.Request.Context()) }))
	router.POST("/menu/update", guard(root), ginext.WrapJSON(func(c *gin.Context, req dto.UpdateRequest) (dto.Response, error) {
		return s.updateFromDTO(c.Request.Context(), middleware.Current(c).ID, req)
	}))
	router.POST("/menu/enable", guard(root), ginext.WrapJSON(func(c *gin.Context, req dto.StatusRequest) (dto.Response, error) {
		return s.SetActive(c.Request.Context(), middleware.Current(c).ID, req.ID, true)
	}))
	router.POST("/menu/disable", guard(root), ginext.WrapJSON(func(c *gin.Context, req dto.StatusRequest) (dto.Response, error) {
		return s.SetActive(c.Request.Context(), middleware.Current(c).ID, req.ID, false)
	}))
}
