package auth_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
)

// TestAuthRegisterAddsEightRoutes 验证认证路由注册八个端点。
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

// TestAuthOptionalProfileFieldsAcceptExplicitNull 验证认证可选资料字段接受显式 null。
func TestAuthOptionalProfileFieldsAcceptExplicitNull(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, test := range []struct {
		name string
		body string
		dst  any
	}{
		{"wechat", `{"code":"wechat-code","nickname":null,"avatarUrl":null}`, &auth.WechatLoginRequest{}},
		{"development", `{"nickname":null}`, &auth.DevelopmentLoginRequest{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body))
			c.Request.Header.Set("Content-Type", "application/json")
			if err := ginext.JSON(c, test.dst); err != nil {
				t.Fatalf("explicit null optional field was rejected: %v", err)
			}
		})
	}
}
