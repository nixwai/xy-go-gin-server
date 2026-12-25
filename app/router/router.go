// Package router composes application dependencies and registers HTTP routes.
package router

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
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
	"go.yaml.in/yaml/v3"
)

// New creates the configured Gin application and all business modules.
func New(deps *bootstrap.Deps) (*bootstrap.Application, error) {
	if deps == nil {
		return nil, fmt.Errorf("dependencies are nil")
	}
	auditService := audit.NewService(deps.DB)
	permissionService := permission.NewService(deps.DB, auditService)
	if err := permissionService.Sync(context.Background()); err != nil {
		return nil, fmt.Errorf("sync permissions: %w", err)
	}
	roleService := role.NewService(deps.DB, permissionService, auditService)
	menuService := menu.NewService(deps.DB, permissionService, auditService)
	if err := menuService.Sync(context.Background()); err != nil {
		return nil, fmt.Errorf("sync menus: %w", err)
	}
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
	adminService.SetSessionRevoker(authService)
	cleanupService := auth.NewCleanupService(authService, deps.Config.JWT.RefreshTTL, 100, time.Hour)
	authorizationService := authorization.NewService(adminService, roleService, permissionService, menuReader{service: menuService})
	guard := middleware.NewGuard(authService.Authenticate, authorizationService.HasPermission)
	uploadService, err := newUploadService(deps)
	if err != nil {
		return nil, err
	}
	categoryHandler, categoryStore := articlecategory.Wire(articlecategory.Dependencies{DB: deps.DB, AdminName: articlecategory.AdminNameResolver(adminNameResolver(adminService))})
	articleHandler, articleStore := article.Wire(article.Dependencies{DB: deps.DB, Categories: categoryHandler, AdminName: adminNameResolver(adminService), Uploads: uploadService, CategoryOptions: func(ctx context.Context, query article.CategoryOptionsQuery) (any, error) {
		return categoryHandler.OptionsData(ctx, articlecategory.CategoryQuery{Page: query.Page, PageSize: query.PageSize, Name: query.Name, CreatedByName: query.CreatedByName, CreatedFrom: query.CreatedFrom, CreatedTo: query.CreatedTo})
	}})
	categoryHandler.SetReferences(articleStore)
	_ = categoryStore

	engine := gin.New()
	engine.Use(middleware.Recovery(), middleware.SecurityHeaders(), middleware.RequestID(), cors(deps.Config.CORS.Origins), ginext.JSONBodyLimit(deps.Config.App.JSONBodyLimit), middleware.RateLimit(deps.Config.Throttler.TTL, deps.Config.Throttler.Limit, time.Now))
	development := deps.Config.App.Environment == "development"
	if development {
		if localFiles := uploadService.LocalFileServer(); localFiles != nil {
			engine.GET("/images/*filepath", gin.WrapH(localFiles))
			engine.GET("/assets/*filepath", gin.WrapH(localFiles))
		}
	}
	prefix := strings.Trim(deps.Config.App.GlobalPrefix, "/")
	if prefix == "" {
		prefix = "api"
	}
	api := engine.Group("/" + prefix)
	if development && deps.Config.Swagger.Enabled {
		if err := registerDocs(api, deps.Config.Swagger.Path); err != nil {
			return nil, err
		}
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

	server := &http.Server{Addr: fmt.Sprintf(":%d", deps.Config.App.Port), Handler: middleware.HeadGET(engine), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	return &bootstrap.Application{Server: server, Start: cleanupService.Start, Stop: cleanupService.Stop}, nil
}

func registerDocs(api *gin.RouterGroup, configuredPath string) error {
	path := strings.Trim(configuredPath, "/")
	if path == "" {
		path = "docs"
	}
	raw, err := os.ReadFile("docs/openapi.yaml")
	if err != nil {
		raw = []byte("openapi: 3.0.0\ninfo:\n  title: API\n  version: 1.0.0\npaths: {}\n")
	}
	var document any
	if err := yaml.Unmarshal(raw, &document); err != nil {
		return fmt.Errorf("parse OpenAPI document: %w", err)
	}
	jsonDocument, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("encode OpenAPI JSON: %w", err)
	}
	api.GET("/"+path+"-json", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json; charset=utf-8", jsonDocument)
	})
	api.GET("/"+path+"-yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml; charset=utf-8", raw)
	})
	api.GET("/"+path, func(c *gin.Context) {
		html := "<!doctype html><html><head><title>API Docs</title><link rel=\"stylesheet\" href=\"https://unpkg.com/swagger-ui-dist@5/swagger-ui.css\"></head><body><div id=\"swagger-ui\"></div><script src=\"https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js\"></script><script>window.onload=function(){SwaggerUIBundle({url:\"/" + strings.TrimPrefix(api.BasePath(), "/") + "/" + path + "-json\",dom_id:\"#swagger-ui\"})}</script></body></html>"
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
	})
	return nil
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
	if deps.Config.App.Environment != "development" {
		return nil, fmt.Errorf("production upload storage requires complete OSS configuration")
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
	if len(origins) == 0 {
		return func(c *gin.Context) { c.Next() }
	}
	allowed := make(map[string]struct{}, len(origins))
	for _, origin := range origins {
		allowed[origin] = struct{}{}
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		addVary(c.Writer.Header(), "Origin")
		c.Header("Access-Control-Allow-Credentials", "true")
		if _, ok := allowed[origin]; ok {
			c.Header("Access-Control-Allow-Origin", origin)
		}
		if c.Request.Method == http.MethodOptions {
			addVary(c.Writer.Header(), "Access-Control-Request-Headers")
			c.Header("Access-Control-Allow-Methods", "GET,HEAD,PUT,PATCH,POST,DELETE")
			if requested := c.GetHeader("Access-Control-Request-Headers"); requested != "" {
				c.Header("Access-Control-Allow-Headers", requested)
			}
			c.Header("Content-Length", "0")
			c.Status(http.StatusNoContent)
			c.Abort()
			return
		}
		c.Next()
	}
}

func addVary(header http.Header, value string) {
	current := header.Values("Vary")
	for _, entry := range current {
		for _, item := range strings.Split(entry, ",") {
			if strings.EqualFold(strings.TrimSpace(item), value) {
				return
			}
		}
	}
	if len(current) == 0 {
		header.Set("Vary", value)
		return
	}
	header.Set("Vary", strings.Join(current, ", ")+", "+value)
}
