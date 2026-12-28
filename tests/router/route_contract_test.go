package router_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/bootstrap"
	"github.com/nixwai/xy-go-gin-server/app/config"
	"github.com/nixwai/xy-go-gin-server/app/router"
	"github.com/nixwai/xy-go-gin-server/app/security"
	"testing"
	"time"
)

// TestRouterRegistersNestHTTPContract 验证路由表包含健康、认证、管理员、用户、公开文章与上传共 25 个关键端点，且注册总数至少为 75。
func TestRouterRegistersNestHTTPContract(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	encoded := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: mustPKCS8(t, key)})
	transport, err := security.NewPasswordTransport(string(encoded))
	if err != nil {
		t.Fatal(err)
	}
	app, err := router.New(&bootstrap.Deps{Config: config.Config{App: config.AppConfig{Environment: "test", Port: 3000, GlobalPrefix: "api", JSONBodyLimit: 2113536}, Database: config.DatabaseConfig{Enabled: false}, JWT: config.JWTConfig{Secret: "test-secret-with-at-least-32-characters", AccessTTL: 15 * time.Minute, RefreshTTL: 7 * 24 * time.Hour}, Throttler: config.ThrottlerConfig{TTL: time.Minute, Limit: 100}, Image: config.ImageConfig{Quality: 75, MaxWidth: 3840, MaxHeight: 2160, MaxFileSize: 30 * 1024 * 1024, MaxFiles: 50}, Auth: config.AuthConfig{RSAPrivateKey: key}}, PasswordTransport: transport})
	if err != nil {
		t.Fatal(err)
	}
	engine := app.Server.Handler.(interface{ Routes() gin.RoutesInfo })
	routes := map[string]bool{}
	for _, route := range engine.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	expected := []string{
		"GET /api/health", "GET /api/health/ready", "GET /api/auth/admin/public-key", "POST /api/auth/admin/login", "POST /api/auth/refresh", "POST /api/auth/logout", "POST /api/auth/wechat/login", "POST /api/auth/dev/login", "POST /api/auth/user/refresh", "POST /api/auth/user/logout",
		"GET /api/admin/me", "GET /api/admin/list", "POST /api/admin/create", "POST /api/admin/update", "POST /api/admin/reset-password", "POST /api/admin/soft-delete", "POST /api/admin/role-bind", "POST /api/admin/role-unbind",
		"GET /api/user/me", "GET /api/user/list", "POST /api/user/update", "GET /api/article/public/list", "GET /api/article/public/detail", "POST /api/upload/image", "POST /api/upload/batch-images",
	}
	for _, route := range expected {
		if !routes[route] {
			t.Errorf("missing route %s", route)
		}
	}
	if len(engine.Routes()) < 75 {
		t.Fatalf("registered route count=%d, want at least 75", len(engine.Routes()))
	}
}

func mustPKCS8(t *testing.T, key *rsa.PrivateKey) []byte {
	t.Helper()
	value, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
