// Package middleware 提供各模块共享的 HTTP 请求策略。
package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

const (
	// Admin 标识管理员主体。
	Admin = "admin"
	// User 标识普通用户主体。
	User     = "user"
	actorKey = "xy.auth.actor"
)

// Actor 标识执行请求的当前账号。
type Actor struct {
	// ID 是账号标识。
	ID string
	// Role 是账号角色，取值为 admin 或 user。
	Role string
	// IsRoot 表示管理员是否为根管理员。
	IsRoot bool
}

// Access 描述端点要求的身份与权限。
type Access struct {
	// Role 限制可访问端点的账号角色。
	Role string
	// Root 要求调用方为根管理员。
	Root bool
	// Permission 要求调用方具备的权限编码。
	Permission string
}

// Authenticate 根据访问令牌解析已验证的主体。
type Authenticate func(ctx context.Context, token string) (Actor, error)

// HasPermission 检查管理员当前是否拥有指定权限。
type HasPermission func(ctx context.Context, adminID string, code string) (bool, error)

// Guard 为路由访问策略构造中间件。
type Guard func(Access) gin.HandlerFunc

// NewGuard 创建保护路由的认证与授权处理链。
func NewGuard(authenticate Authenticate, checkPermission HasPermission) Guard {
	return func(access Access) gin.HandlerFunc {
		return func(c *gin.Context) {
			actor, err := verifyActor(c, authenticate)
			if err == nil {
				err = authorize(c.Request.Context(), actor, access, checkPermission)
			}
			if err != nil {
				response.Fail(c, err)
				c.Abort()
				return
			}
			c.Set(actorKey, actor)
			c.Next()
		}
	}
}

func verifyActor(c *gin.Context, authenticate Authenticate) (Actor, error) {
	const bearer = "Bearer "
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, bearer) {
		return Actor{}, response.New(response.CodeUnauthorized, "请先登录")
	}
	actor, err := authenticate(c.Request.Context(), strings.TrimSpace(strings.TrimPrefix(header, bearer)))
	if err == nil && (actor.ID == "" || (actor.Role != Admin && actor.Role != User)) {
		return Actor{}, response.New(response.CodeUnauthorized, "登录状态无效")
	}
	return actor, err
}

func authorize(ctx context.Context, actor Actor, access Access, checkPermission HasPermission) error {
	if access.Role != "" && actor.Role != access.Role {
		return forbidden()
	}
	if access.Root {
		if actor.Role != Admin {
			return forbidden()
		}
		if !actor.IsRoot {
			return response.New(response.CodeForbidden, "仅根管理员可执行")
		}
		return nil
	}
	if access.Permission == "" {
		return nil
	}
	if actor.Role != Admin {
		return forbidden()
	}
	allowed, err := checkPermission(ctx, actor.ID, access.Permission)
	if err != nil {
		return err
	}
	if !allowed {
		return forbidden()
	}
	return nil
}

func forbidden() error { return response.New(response.CodeForbidden, "无权访问") }

// Current 返回路由守卫保存的已认证主体。
func Current(c *gin.Context) Actor {
	value, _ := c.Get(actorKey)
	actor, _ := value.(Actor)
	return actor
}
