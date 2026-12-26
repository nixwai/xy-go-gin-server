package router_test

import (
	"context"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/bootstrap"
	"github.com/nixwai/xy-go-gin-server/app/config"
)

func TestBuildModulesRegistersModuleRoutesAndLifecycle(t *testing.T) {
	gin.SetMode(gin.TestMode)
	deps := &bootstrap.Deps{Config: config.Config{
		App:      config.AppConfig{Environment: "test", GlobalPrefix: "api"},
		Database: config.DatabaseConfig{Enabled: false},
		JWT:      config.JWTConfig{Secret: "01234567890123456789012345678901", AccessTTL: 15 * time.Minute, RefreshTTL: 7 * 24 * time.Hour},
		Image:    config.ImageConfig{Quality: 75, MaxWidth: 3840, MaxHeight: 2160, MaxFileSize: 30 * 1024 * 1024, MaxFiles: 50},
	}}
	modules, err := bootstrap.BuildModules(deps)
	if err != nil {
		t.Fatal(err)
	}
	if len(modules.Routes) != 12 || modules.Guard == nil || modules.Start == nil || modules.Stop == nil {
		t.Fatalf("unexpected module composition: routes=%d guard=%v start=%v stop=%v", len(modules.Routes), modules.Guard != nil, modules.Start != nil, modules.Stop != nil)
	}

	engine := gin.New()
	api := engine.Group("/api")
	for _, register := range modules.Routes {
		register(api, modules.Guard)
	}
	if len(engine.Routes()) != 76 {
		t.Fatalf("registered routes = %d, want 76", len(engine.Routes()))
	}
	routes := make(map[string]bool, len(engine.Routes()))
	for _, route := range engine.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	for _, route := range []string{
		"GET /api/health",
		"POST /api/auth/admin/login",
		"GET /api/admin/me",
		"GET /api/user/me",
		"GET /api/article/category/list",
		"GET /api/article/category-options",
		"POST /api/upload/image",
		"POST /api/asset/image/upload",
	} {
		if !routes[route] {
			t.Fatalf("missing route %s", route)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	modules.Start(ctx)
	modules.Stop()
}
