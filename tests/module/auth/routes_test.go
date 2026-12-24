package auth_test

import (
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
)

func TestAuthRegisterAddsEightRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service, err := auth.NewService(auth.Options{JWTSecret: "01234567890123456789012345678901", AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	auth.Register(router, service)
	routes := map[string]bool{}
	for _, route := range router.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	expected := []string{"GET /auth/admin/public-key", "POST /auth/admin/login", "POST /auth/refresh", "POST /auth/logout", "POST /auth/wechat/login", "POST /auth/dev/login", "POST /auth/user/refresh", "POST /auth/user/logout"}
	for _, route := range expected {
		if !routes[route] {
			t.Fatalf("missing route %s", route)
		}
	}
}
