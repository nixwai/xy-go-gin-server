package bootstrap

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/health"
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
	healthModule := health.NewModule(health.Dependencies{
		Environment:     deps.Config.App.Environment,
		DB:              deps.DB,
		DatabaseEnabled: deps.Config.Database.Enabled,
	})
	return &Modules{
		Guard:      accounts.guard,
		Routes:     moduleRoutes(accounts, content, healthModule),
		LocalFiles: content.localFiles,
		Start: func(ctx context.Context) {
			accounts.auth.Start(ctx)
			content.article.Start(ctx)
		},
		Stop: func() {
			content.article.Stop()
			accounts.auth.Stop()
		},
	}, nil
}

func moduleRoutes(accounts *accountsWiring, content *contentWiring, healthModule *health.Module) []RouteRegistrar {
	return []RouteRegistrar{
		func(rg *gin.RouterGroup, _ middleware.Guard) { healthModule.RegisterRoutes(rg) },
		func(rg *gin.RouterGroup, _ middleware.Guard) { accounts.auth.RegisterRoutes(rg) },
		func(rg *gin.RouterGroup, guard middleware.Guard) {
			accounts.admin.RegisterRoutes(rg, accounts.authorization, guard)
		},
		func(rg *gin.RouterGroup, guard middleware.Guard) { accounts.user.RegisterRoutes(rg, guard) },
		func(rg *gin.RouterGroup, guard middleware.Guard) { accounts.permission.RegisterRoutes(rg, guard) },
		func(rg *gin.RouterGroup, guard middleware.Guard) { accounts.role.RegisterRoutes(rg, guard) },
		func(rg *gin.RouterGroup, guard middleware.Guard) { accounts.menu.RegisterRoutes(rg, guard) },
		func(rg *gin.RouterGroup, guard middleware.Guard) { accounts.audit.RegisterRoutes(rg, guard) },
		func(rg *gin.RouterGroup, guard middleware.Guard) { content.category.RegisterRoutes(rg, guard) },
		func(rg *gin.RouterGroup, guard middleware.Guard) { content.article.RegisterRoutes(rg, guard) },
		func(rg *gin.RouterGroup, guard middleware.Guard) { content.upload.RegisterRoutes(rg, guard) },
		func(rg *gin.RouterGroup, guard middleware.Guard) { content.asset.RegisterRoutes(rg, guard) },
	}
}
