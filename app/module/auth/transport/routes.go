package transport

import (
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/service"
)

// Register 在 /auth 前缀下注册全部认证路由。
func Register(router gin.IRouter, service *service.Service) {
	NewHandler(service).Register(router)
}
