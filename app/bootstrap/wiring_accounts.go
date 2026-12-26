package bootstrap

import (
	"context"
	"fmt"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/module/admin"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/module/auth"
	"github.com/nixwai/xy-go-gin-server/app/module/authorization"
	"github.com/nixwai/xy-go-gin-server/app/module/menu"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/module/role"
	"github.com/nixwai/xy-go-gin-server/app/module/user"
	"github.com/nixwai/xy-go-gin-server/app/security"
)

type accountsWiring struct {
	audit         *audit.Module
	permission    *permission.Module
	role          *role.Module
	menu          *menu.Module
	admin         *admin.Module
	user          *user.Module
	auth          *auth.Module
	authorization *authorization.Service
	guard         middleware.Guard
}

func buildAccounts(deps *Deps) (*accountsWiring, error) {
	auditModule := audit.NewModule(deps.DB)
	permissionModule := permission.NewModule(deps.DB, auditModule.Service)
	if err := permissionModule.Service.Sync(context.Background()); err != nil {
		return nil, fmt.Errorf("sync permissions: %w", err)
	}
	roleModule := role.NewModule(deps.DB, permissionModule.Service, auditModule.Service)
	menuModule := menu.NewModule(deps.DB, permissionModule.Service, auditModule.Service)
	if err := menuModule.Service.Sync(context.Background()); err != nil {
		return nil, fmt.Errorf("sync menus: %w", err)
	}
	passwordHasher := admin.PasswordHasherFuncs{HashFunc: security.HashPassword, VerifyFunc: security.VerifyPassword}
	adminModule := admin.NewModule(deps.DB, admin.Dependencies{Roles: roleModule.Service, Passwords: passwordHasher, Transport: deps.PasswordTransport, Audit: auditModule.Service})
	userModule := user.NewModule(user.Dependencies{DB: deps.DB, Auditor: auditModule.Service})
	var wechatProvider auth.WechatProvider
	if deps.Config.Wechat.Enabled {
		provider, providerErr := auth.NewHTTPWechatProvider(auth.WechatOptions{AppID: deps.Config.Wechat.AppID, AppSecret: deps.Config.Wechat.AppSecret})
		if providerErr != nil {
			return nil, fmt.Errorf("create wechat provider: %w", providerErr)
		}
		wechatProvider = provider
	}
	authModule, err := auth.NewModule(auth.Dependencies{
		Options: auth.Options{
			JWTSecret:         deps.Config.JWT.Secret,
			JWTIssuer:         "xy-go-gin-server",
			AccessTokenTTL:    deps.Config.JWT.AccessTTL,
			RefreshTokenTTL:   deps.Config.JWT.RefreshTTL,
			NodeEnv:           deps.Config.App.Environment,
			Admins:            adminModule.Service,
			Users:             userModule.Service,
			Wechat:            wechatProvider,
			PasswordTransport: deps.PasswordTransport,
			DB:                deps.DB,
		},
		CleanupRetention: deps.Config.JWT.RefreshTTL,
		CleanupBatchSize: 100,
		CleanupInterval:  time.Hour,
	})
	if err != nil {
		return nil, fmt.Errorf("create auth service: %w", err)
	}
	adminModule.Service.SetSessionRevoker(authModule.Service)
	authorizationService := authorization.NewService(adminModule.Service, roleModule.Service, permissionModule.Service, menuReader{service: menuModule.Service})
	guard := middleware.NewGuard(authModule.Service.Authenticate, authorizationService.HasPermission)
	return &accountsWiring{
		audit:         auditModule,
		permission:    permissionModule,
		role:          roleModule,
		menu:          menuModule,
		admin:         adminModule,
		user:          userModule,
		auth:          authModule,
		authorization: authorizationService,
		guard:         guard,
	}, nil
}
