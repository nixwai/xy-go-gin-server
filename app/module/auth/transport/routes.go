package transport

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/service"
)

// Register adds all authentication routes under the /auth prefix.
func Register(router gin.IRouter, service *service.Service) {
	NewHandler(service).Register(router)
}
