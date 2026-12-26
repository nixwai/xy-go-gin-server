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
	auditService         *audit.Service
	permissionService    *permission.Service
	roleService          *role.Service
	menuService          *menu.Service
	adminService         *admin.Service
	userModule           *user.Module
	authService          *auth.Service
	authorizationService *authorization.Service
	cleanup              *auth.CleanupService
	guard                middleware.Guard
}

func buildAccounts(deps *Deps) (*accountsWiring, error) {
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
	userModule := user.NewModule(user.Dependencies{DB: deps.DB, Auditor: auditService})
	var wechatProvider auth.WechatProvider
	if deps.Config.Wechat.Enabled {
		provider, providerErr := auth.NewHTTPWechatProvider(auth.WechatOptions{AppID: deps.Config.Wechat.AppID, AppSecret: deps.Config.Wechat.AppSecret})
		if providerErr != nil {
			return nil, fmt.Errorf("create wechat provider: %w", providerErr)
		}
		wechatProvider = provider
	}
	authService, err := auth.NewService(auth.Options{JWTSecret: deps.Config.JWT.Secret, JWTIssuer: "xy-go-gin-server", AccessTokenTTL: deps.Config.JWT.AccessTTL, RefreshTokenTTL: deps.Config.JWT.RefreshTTL, NodeEnv: deps.Config.App.Environment, Admins: adminService, Users: userModule.Service, Wechat: wechatProvider, PasswordTransport: deps.PasswordTransport, DB: deps.DB})
	if err != nil {
		return nil, fmt.Errorf("create auth service: %w", err)
	}
	adminService.SetSessionRevoker(authService)
	cleanupService := auth.NewCleanupService(authService, deps.Config.JWT.RefreshTTL, 100, time.Hour)
	authorizationService := authorization.NewService(adminService, roleService, permissionService, menuReader{service: menuService})
	guard := middleware.NewGuard(authService.Authenticate, authorizationService.HasPermission)
	return &accountsWiring{
		auditService:         auditService,
		permissionService:    permissionService,
		roleService:          roleService,
		menuService:          menuService,
		adminService:         adminService,
		userModule:           userModule,
		authService:          authService,
		authorizationService: authorizationService,
		cleanup:              cleanupService,
		guard:                guard,
	}, nil
}
