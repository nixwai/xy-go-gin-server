package router_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/bootstrap"
	"github.com/nixwai/xy-go-gin-server/app/config"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/router"
	"github.com/nixwai/xy-go-gin-server/app/security"
)

func newLocalStorageRouter(t *testing.T, environment string, oss config.OSSConfig) *middleware.HeadHandler {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	transport, err := security.NewPasswordTransport(base64.StdEncoding.EncodeToString(der))
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		App:       config.AppConfig{Environment: environment, Port: 3000, GlobalPrefix: "api", JSONBodyLimit: 2113536},
		CORS:      config.CORSConfig{Origins: []string{"http://allowed.test"}},
		Database:  config.DatabaseConfig{Enabled: false},
		JWT:       config.JWTConfig{Secret: "test-secret-with-at-least-32-characters", AccessTTL: 15 * time.Minute, RefreshTTL: 7 * 24 * time.Hour},
		Auth:      config.AuthConfig{RSAPrivateKey: key},
		Swagger:   config.SwaggerConfig{Enabled: true},
		OSS:       oss,
		Throttler: config.ThrottlerConfig{TTL: time.Minute, Limit: 1000},
		Image:     config.ImageConfig{Quality: 75, MaxWidth: 3840, MaxHeight: 2160, MaxFileSize: 30 * 1024 * 1024, MaxFiles: 50},
	}
	app, err := router.New(&bootstrap.Deps{Config: cfg, PasswordTransport: transport})
	if err != nil {
		t.Fatal(err)
	}
	return app.Server.Handler.(*middleware.HeadHandler)
}

// TestLocalUploadRoutesUseGlobalMiddlewareAndStayPublic 验证本地上传路由使用全局中间件且保持公开。
func TestLocalUploadRoutesUseGlobalMiddlewareAndStayPublic(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Join("uploads", "images"), 0o750); err != nil {
		t.Fatal(err)
	}
	content := []byte("image-bytes")
	if err := os.WriteFile(filepath.Join("uploads", "images", "photo.png"), content, 0o640); err != nil {
		t.Fatal(err)
	}
	engine := newLocalStorageRouter(t, "development", config.OSSConfig{})

	routes := map[string]bool{}
	for _, route := range engine.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	for _, route := range []string{"GET /images/*filepath", "GET /assets/*filepath"} {
		if !routes[route] {
			t.Fatalf("missing local upload route %s", route)
		}
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/images/photo.png", nil)
	req.Header.Set("Origin", "http://allowed.test")
	req.Header.Set("X-Request-ID", "req-static-1")
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != string(content) {
		t.Fatalf("static GET status=%d body=%q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Request-ID"); got != "req-static-1" {
		t.Fatalf("X-Request-ID = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://allowed.test" {
		t.Fatalf("Access-Control-Allow-Origin = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("Access-Control-Allow-Credentials = %q", got)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/images/photo.png", nil)
	engine.ServeHTTP(rec, req)
	if rec.Header().Get("X-Request-ID") == "" {
		t.Fatal("static GET without request ID did not receive generated X-Request-ID")
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodOptions, "/images/photo.png", nil)
	req.Header.Set("Origin", "http://allowed.test")
	req.Header.Set("Access-Control-Request-Headers", "Authorization, Content-Type")
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Methods") != "GET,HEAD,PUT,PATCH,POST,DELETE" || rec.Header().Get("Access-Control-Allow-Headers") != "Authorization, Content-Type" || rec.Header().Get("X-Request-ID") == "" {
		t.Fatalf("static OPTIONS status=%d headers=%v", rec.Code, rec.Header())
	}

	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/images/photo.png", nil))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("static HEAD status=%d body=%q", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/images/missing.png", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing static file status=%d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/me", nil))
	var authEnvelope struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &authEnvelope); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || authEnvelope.Code != 40100 {
		t.Fatalf("protected API status=%d code=%d", rec.Code, authEnvelope.Code)
	}

	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status=%d", rec.Code)
	}
}

// TestOSSConfiguredDisablesLocalFileRoutes 验证配置 OSS 后禁用本地文件路由。
func TestOSSConfiguredDisablesLocalFileRoutes(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Join("uploads", "images"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("uploads", "images", "photo.png"), []byte("local"), 0o640); err != nil {
		t.Fatal(err)
	}
	engine := newLocalStorageRouter(t, "development", config.OSSConfig{
		Region: "oss-cn-hangzhou", Bucket: "bucket", AccessKeyID: "id", AccessKeySecret: "secret",
	})
	for _, route := range engine.Routes() {
		if route.Path == "/images/*filepath" || route.Path == "/assets/*filepath" {
			t.Fatalf("OSS configuration must not register local route %s %s", route.Method, route.Path)
		}
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/images/photo.png", nil))
	var envelope struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil || rec.Code != http.StatusOK || envelope.Code != 40400 {
		t.Fatalf("OSS static route status=%d body=%s", rec.Code, rec.Body.String())
	}
}
