package bootstrap

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/health"
)

// RouteRegistrar 将单个模块的路由注册到应用路由组。
type RouteRegistrar func(*gin.RouterGroup, middleware.Guard)

// Modules 保存有序的模块路由、静态文件处理器和进程生命周期钩子。
type Modules struct {
	// Guard 为模块路由提供统一的访问守卫。
	Guard middleware.Guard
	// Routes 保存按注册顺序执行的模块路由。
	Routes []RouteRegistrar
	// LocalFiles 提供本地图片与静态资源处理器。
	LocalFiles http.Handler
	// Start 在 HTTP 服务启动时启动后台任务。
	Start func(context.Context)
	// Stop 在服务停止时关闭后台任务。
	Stop func()
}

// BuildModules 按依赖顺序构造所有应用模块。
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
