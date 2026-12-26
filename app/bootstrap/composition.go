package bootstrap

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory"
	"github.com/nixwai/xy-go-gin-server/app/module/asset"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
	"github.com/nixwai/xy-go-gin-server/app/module/health"
	"github.com/nixwai/xy-go-gin-server/app/module/menu"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/module/role"
	"github.com/nixwai/xy-go-gin-server/app/module/upload"
)

// RouteRegistrar registers one module's routes on the application router group.
type RouteRegistrar func(*gin.RouterGroup, middleware.Guard)

// Modules contains the ordered module routes and process lifecycle hooks.
type Modules struct {
	Guard      middleware.Guard
	Routes     []RouteRegistrar
	LocalFiles http.Handler
	Start      func(context.Context)
	Stop       func()
}

// BuildModules constructs all application modules in dependency order.
func BuildModules(deps *Deps) (*Modules, error) {
	if deps == nil {
		return nil, errors.New("dependencies are nil")
	}
	accounts, err := buildAccounts(deps)
	if err != nil {
		return nil, err
	}
	content, err := buildContent(deps, accounts)
	if err != nil {
		return nil, err
	}
	return &Modules{
		Guard:      accounts.guard,
		Routes:     moduleRoutes(accounts, content, deps),
		LocalFiles: content.localFiles,
		Start:      accounts.cleanup.Start,
		Stop:       accounts.cleanup.Stop,
	}, nil
}

func moduleRoutes(accounts *accountsWiring, content *contentWiring, deps *Deps) []RouteRegistrar {
	return []RouteRegistrar{
		func(rg *gin.RouterGroup, _ middleware.Guard) {
			(&health.Service{Environment: deps.Config.App.Environment, DB: deps.DB, DatabaseEnabled: deps.Config.Database.Enabled}).Register(rg)
		},
		func(rg *gin.RouterGroup, _ middleware.Guard) { auth.Register(rg, accounts.authService) },
		func(rg *gin.RouterGroup, guard middleware.Guard) {
			admin.RegisterRoutes(rg, accounts.adminService, accounts.authorizationService, guard)
		},
		func(rg *gin.RouterGroup, guard middleware.Guard) { accounts.userModule.RegisterRoutes(rg, guard) },
		func(rg *gin.RouterGroup, guard middleware.Guard) {
			permission.RegisterRoutes(rg, accounts.permissionService, guard)
		},
		func(rg *gin.RouterGroup, guard middleware.Guard) {
			role.RegisterRoutes(rg, accounts.roleService, guard)
		},
		func(rg *gin.RouterGroup, guard middleware.Guard) {
			menu.RegisterRoutes(rg, accounts.menuService, guard)
		},
		func(rg *gin.RouterGroup, guard middleware.Guard) {
			audit.RegisterRoutes(rg, accounts.auditService, guard)
		},
		func(rg *gin.RouterGroup, guard middleware.Guard) {
			articlecategory.RegisterRoutes(rg, content.categoryHandler, guard)
		},
		func(rg *gin.RouterGroup, guard middleware.Guard) {
			article.RegisterRoutes(rg, content.articleHandler, guard)
		},
		func(rg *gin.RouterGroup, guard middleware.Guard) {
			upload.RegisterRoutes(rg, content.uploadService, guard)
		},
		func(rg *gin.RouterGroup, guard middleware.Guard) {
			asset.RegisterRoutes(rg, content.assetModule.Handler, guard)
		},
	}
}
