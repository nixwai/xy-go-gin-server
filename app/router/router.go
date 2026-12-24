// Package router composes application dependencies and registers HTTP routes.
package router

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/bootstrap"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory"
	"github.com/nixwai/xy-go-gin-server/app/module/asset"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
	"github.com/nixwai/xy-go-gin-server/app/module/authorization"
	"github.com/nixwai/xy-go-gin-server/app/module/health"
	"github.com/nixwai/xy-go-gin-server/app/module/menu"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/module/role"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
	"github.com/nixwai/xy-go-gin-server/app/module/user"
	"github.com/nixwai/xy-go-gin-server/app/security"
)

// New creates the configured Gin application and all business modules.
func New(deps *bootstrap.Deps) (*bootstrap.Application, error) {
	if deps == nil {
		return nil, fmt.Errorf("dependencies are nil")
	}
	auditService := audit.NewService(deps.DB)
	permissionService := permission.NewService(deps.DB, auditService)
	if err := permissionService.Sync(context.Background()); err != nil && deps.DB != nil {
		return nil, fmt.Errorf("sync permissions: %w", err)
	}
	roleService := role.NewService(deps.DB, permissionService, auditService)
	menuService := menu.NewService(deps.DB)
	passwordHasher := admin.PasswordHasherFuncs{HashFunc: security.HashPassword, VerifyFunc: security.VerifyPassword}
	adminService := admin.NewService(deps.DB, admin.Dependencies{Roles: roleService, Passwords: passwordHasher, Transport: deps.PasswordTransport, Audit: auditService})
	userService := user.NewService(deps.DB, auditService)
	var wechatProvider auth.WechatProvider
	if deps.Config.Wechat.Enabled {
		provider, providerErr := auth.NewHTTPWechatProvider(auth.WechatOptions{AppID: deps.Config.Wechat.AppID, AppSecret: deps.Config.Wechat.AppSecret})
		if providerErr != nil {
			return nil, fmt.Errorf("create wechat provider: %w", providerErr)
		}
		wechatProvider = provider
	}
	authService, err := auth.NewService(auth.Options{JWTSecret: deps.Config.JWT.Secret, JWTIssuer: "xy-go-gin-server", AccessTokenTTL: deps.Config.JWT.AccessTTL, RefreshTokenTTL: deps.Config.JWT.RefreshTTL, NodeEnv: deps.Config.App.Environment, Admins: adminService, Users: userService, Wechat: wechatProvider, PasswordTransport: deps.PasswordTransport, DB: deps.DB})
	if err != nil {
		return nil, fmt.Errorf("create auth service: %w", err)
	}
	authorizationService := authorization.NewService(adminService, roleService, permissionService, menuReader{service: menuService})
	guard := middleware.NewGuard(authService.Authenticate, authorizationService.HasPermission)
	uploadService, err := newUploadService(deps)
	if err != nil {
		return nil, err
	}
	categoryHandler, categoryStore := articlecategory.Wire(articlecategory.Dependencies{DB: deps.DB, AdminName: articlecategory.AdminNameResolver(adminNameResolver(adminService))})
	articleHandler, articleStore := article.Wire(article.Dependencies{DB: deps.DB, Categories: categoryHandler, AdminName: adminNameResolver(adminService), Uploads: uploadService, CategoryOptions: func(ctx context.Context, query article.PageQuery) (any, error) {
		return categoryHandler.OptionsData(ctx, articlecategory.CategoryQuery{Page: query.Page, PageSize: query.PageSize})
	}})
	categoryHandler.SetReferences(articleStore)
	_ = categoryStore

	engine := gin.New()
	if localFiles := uploadService.LocalFileServer(); localFiles != nil {
		engine.GET("/images/*filepath", gin.WrapH(localFiles))
		engine.HEAD("/images/*filepath", gin.WrapH(localFiles))
		engine.GET("/assets/*filepath", gin.WrapH(localFiles))
		engine.HEAD("/assets/*filepath", gin.WrapH(localFiles))
	}
	engine.Use(gin.Recovery(), middleware.RequestID(), ginext.JSONBodyLimit(deps.Config.App.JSONBodyLimit), middleware.RateLimit(deps.Config.Throttler.TTL, deps.Config.Throttler.Limit, time.Now))
	engine.Use(cors(deps.Config.CORS.Origins))
	api := engine.Group("/" + strings.Trim(deps.Config.App.GlobalPrefix, "/"))
	if deps.Config.Swagger.Enabled {
		api.GET("/docs-json", func(c *gin.Context) { c.File("docs/openapi.yaml") })
		api.GET("/docs", func(c *gin.Context) {
			c.Data(http.StatusOK, "text/html; charset=utf-8", []byte("<!doctype html><html><head><title>API Docs</title><link rel=\"stylesheet\" href=\"https://unpkg.com/swagger-ui-dist@5/swagger-ui.css\"></head><body><div id=\"swagger-ui\"></div><script src=\"https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js\"></script><script>window.onload=function(){SwaggerUIBundle({url:\"/"+strings.Trim(deps.Config.App.GlobalPrefix, "/")+"/docs-json\",dom_id:\"#swagger-ui\"})}</script></body></html>"))
		})
	}
	(&health.Service{Environment: deps.Config.App.Environment, DB: deps.DB, DatabaseEnabled: deps.Config.Database.Enabled}).Register(api)
	auth.Register(api, authService)
	admin.RegisterRoutes(api, adminService, authorizationService, guard)
	user.Register(api, userService, guard)
	permission.RegisterRoutes(api, permissionService, guard)
	role.RegisterRoutes(api, roleService, guard)
	menu.RegisterRoutes(api, menuService, guard)
	audit.RegisterRoutes(api, auditService, guard)
	articlecategory.RegisterRoutes(api, categoryHandler, guard)
	article.RegisterRoutes(api, articleHandler, guard)
	upload.RegisterRoutes(api, uploadService, guard)
	assetModule := asset.NewGormModule(deps.DB, adminService, authorizationService, uploadService)
	asset.RegisterRoutes(api, assetModule.Handler, guard)

	server := &http.Server{Addr: fmt.Sprintf(":%d", deps.Config.App.Port), Handler: engine, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	return &bootstrap.Application{Server: server}, nil
}

type menuReader struct{ service *menu.Service }

func (r menuReader) List(ctx context.Context) ([]model.Menu, error) { return r.service.Records(ctx) }

type adminNameResolverFunc func(context.Context, string) (string, error)

func (f adminNameResolverFunc) resolve(ctx context.Context, id string) (string, error) {
	item, err := f(ctx, id)
	if err != nil {
		return "", err
	}
	return item, nil
}
func adminNameResolver(service *admin.Service) article.AdminNameResolver {
	return func(ctx context.Context, id string) (string, error) {
		item, err := service.FindByID(ctx, id)
		if err != nil || item == nil {
			return id, err
		}
		return item.Username, nil
	}
}

func newUploadService(deps *bootstrap.Deps) (*upload.Service, error) {
	options := upload.Options{Quality: deps.Config.Image.Quality, MaxWidth: deps.Config.Image.MaxWidth, MaxHeight: deps.Config.Image.MaxHeight, MaxFileSize: deps.Config.Image.MaxFileSize, MaxFiles: deps.Config.Image.MaxFiles, PublicBaseURL: deps.Config.OSS.PublicBaseURL, OSSRegion: deps.Config.OSS.Region, OSSBucket: deps.Config.OSS.Bucket}
	if deps.Config.App.Environment == "test" {
		return upload.NewService(options, upload.NewMemoryStorage(), nil)
	}
	if strings.TrimSpace(deps.Config.OSS.Region) != "" && strings.TrimSpace(deps.Config.OSS.Bucket) != "" && strings.TrimSpace(deps.Config.OSS.AccessKeyID) != "" && strings.TrimSpace(deps.Config.OSS.AccessKeySecret) != "" {
		storage, err := upload.NewAliOSSStorage(upload.OSSConfig{Region: deps.Config.OSS.Region, Bucket: deps.Config.OSS.Bucket, AccessKeyID: deps.Config.OSS.AccessKeyID, AccessKeySecret: deps.Config.OSS.AccessKeySecret, PublicBaseURL: deps.Config.OSS.PublicBaseURL})
		if err != nil {
			return nil, fmt.Errorf("configure OSS storage: %w", err)
		}
		return upload.NewService(options, storage, nil)
	}
	storage, err := upload.NewLocalStorage(upload.DefaultLocalStorageDir)
	if err != nil {
		return nil, fmt.Errorf("configure local upload storage: %w", err)
	}
	if strings.TrimSpace(options.PublicBaseURL) == "" {
		options.PublicBaseURL = "/"
	}
	return upload.NewService(options, storage, nil)
}
func cors(origins []string) gin.HandlerFunc {
	allowed := map[string]struct{}{}
	for _, origin := range origins {
		allowed[origin] = struct{}{}
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if _, ok := allowed[origin]; ok {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Vary", "Origin")
		}
		if c.Request.Method == http.MethodOptions {
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
			c.Header("Access-Control-Allow-Methods", "GET, POST, HEAD, OPTIONS")
			c.Status(http.StatusNoContent)
			c.Abort()
			return
		}
		c.Next()
	}
}
