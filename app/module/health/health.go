// Package health 暴露进程与依赖探针。
package health

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/response"
	"gorm.io/gorm"
)

// Service 提供健康探针。
type Service struct {
	Environment     string
	DB              *gorm.DB
	DatabaseEnabled bool
}

// Register 注册公开健康检查路由。
func (s *Service) Register(r gin.IRouter) {
	r.GET("/health", func(c *gin.Context) { response.OK(c, map[string]any{"status": "ok", "environment": s.Environment}) })
	r.GET("/health/ready", func(c *gin.Context) {
		ready := !s.DatabaseEnabled || s.DB != nil
		status := "not_ready"
		dbStatus := "down"
		if ready {
			status = "ready"
			dbStatus = "up"
		}
		response.OK(c, map[string]any{"status": status, "checks": map[string]string{"database": dbStatus}})
	})
}
