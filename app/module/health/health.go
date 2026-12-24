// Package health exposes process and dependency probes.
package health

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
)

// Service serves health probes.
type Service struct {
	Environment     string
	DB              *gorm.DB
	DatabaseEnabled bool
}

// Register adds public health routes.
func (s *Service) Register(r gin.IRouter) {
	r.GET("/health", func(c *gin.Context) { response.OK(c, map[string]any{"status": "ok", "environment": s.Environment}) })
	r.GET("/health/ready", func(c *gin.Context) {
		ready := !s.DatabaseEnabled
		if s.DatabaseEnabled && s.DB != nil {
			ready = s.DB.WithContext(context.Background()).Exec("SELECT 1").Error == nil
		}
		status := "not_ready"
		dbStatus := "down"
		if ready {
			status = "ready"
			dbStatus = "up"
		}
		response.OK(c, map[string]any{"status": status, "checks": map[string]string{"database": dbStatus}})
	})
}
