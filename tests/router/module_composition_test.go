package router_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/bootstrap"
	"github.com/nixwai/xy-go-gin-server/app/config"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/authorization"
)

// TestBuildModulesRegistersModuleRoutesAndLifecycle 验证 BuildModules 注册模块路由和生命周期。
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

type disabledRoleReader struct{}

func (disabledRoleReader) FindByIDs(context.Context, []string) ([]model.Role, error) {
	return []model.Role{{ID: 3, IsActive: false, PermissionIDs: []uint64{1}}}, nil
}

type disabledPermissionReader struct{}

func (disabledPermissionReader) List(context.Context) ([]model.Permission, error) {
	return []model.Permission{{ID: 1, Code: "article.read", IsActive: true, IsAssignable: true}}, nil
}
func (disabledPermissionReader) FindByIDs(_ context.Context, ids []string) ([]model.Permission, error) {
	if len(ids) == 0 {
		return []model.Permission{}, nil
	}
	return []model.Permission{{ID: 1, Code: "article.read", IsActive: true, IsAssignable: true}}, nil
}

type emptyMenuReader struct{}

func (emptyMenuReader) List(context.Context) ([]model.Menu, error) { return []model.Menu{}, nil }

// TestDisabledRoleHTTPRegressionForAdminMeAndBusinessGuard 验证停用角色在 admin/me 和业务守卫中的 HTTP 回归行为。
func TestDisabledRoleHTTPRegressionForAdminMeAndBusinessGuard(t *testing.T) {
	ctx := context.Background()
	adminRepo := admin.NewMemoryRepository()
	operator, err := adminRepo.Create(ctx, &model.Admin{Username: "operator", PasswordHash: "x", PasswordSalt: "x", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := adminRepo.BindRole(ctx, operator.ID, 3); err != nil {
		t.Fatal(err)
	}
	adminService := admin.NewServiceWithRepository(adminRepo, admin.Dependencies{})
	authorizationService := authorization.NewService(adminService, disabledRoleReader{}, disabledPermissionReader{}, emptyMenuReader{})
	guard := middleware.NewGuard(
		func(context.Context, string) (middleware.Actor, error) {
			return middleware.Actor{ID: strconv.FormatUint(operator.ID, 10), Role: middleware.Admin}, nil
		},
		authorizationService.HasPermission,
	)
	articleService := article.NewService(article.NewMemoryRepository(), nil, nil, nil)
	defer articleService.Close()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	api := engine.Group("/api")
	admin.RegisterRoutes(api, adminService, authorizationService, guard)
	article.RegisterRoutes(api, article.NewHandler(articleService, nil), guard)
	serve := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer test")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}

	meRec := serve("/api/admin/me")
	var me struct {
		Code int `json:"code"`
		Data struct {
			RoleIDs     []string `json:"roleIds"`
			Permissions []string `json:"permissions"`
			Menus       []any    `json:"menus"`
		} `json:"data"`
	}
	if err := json.Unmarshal(meRec.Body.Bytes(), &me); err != nil {
		t.Fatalf("body=%s err=%v", meRec.Body.String(), err)
	}
	if meRec.Code != http.StatusOK || me.Code != 0 || len(me.Data.RoleIDs) != 1 || me.Data.RoleIDs[0] != "3" || len(me.Data.Permissions) != 0 || len(me.Data.Menus) != 0 {
		t.Fatalf("admin/me status=%d envelope=%+v body=%s", meRec.Code, me, meRec.Body.String())
	}

	businessRec := serve("/api/article/list")
	var business struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(businessRec.Body.Bytes(), &business); err != nil {
		t.Fatalf("body=%s err=%v", businessRec.Body.String(), err)
	}
	if businessRec.Code != http.StatusOK || business.Code != 40300 {
		t.Fatalf("disabled role business guard status=%d code=%d body=%s", businessRec.Code, business.Code, businessRec.Body.String())
	}
}
