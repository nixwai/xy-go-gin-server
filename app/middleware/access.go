// Package middleware handles the HTTP request policies shared by modules.
package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

const (
	// Admin identifies an administrator principal.
	Admin = "admin"
	// User identifies an ordinary user principal.
	User     = "user"
	actorKey = "xy.auth.actor"
)

// Actor identifies the active account executing a request.
type Actor struct {
	ID     string
	Role   string
	IsRoot bool
}

// Access describes the identity and permission required by an endpoint.
type Access struct {
	Role       string
	Root       bool
	Permission string
}

// Authenticate resolves the verified principal associated with an access token.
type Authenticate func(ctx context.Context, token string) (Actor, error)

// HasPermission checks the current permissions of an administrator.
type HasPermission func(ctx context.Context, adminID string, code string) (bool, error)

// Guard constructs middleware for a route's access policy.
type Guard func(Access) gin.HandlerFunc

// NewGuard creates an authentication and authorization chain for protected routes.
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

// Current returns the authenticated principal stored by a route guard.
func Current(c *gin.Context) Actor {
	value, _ := c.Get(actorKey)
	actor, _ := value.(Actor)
	return actor
}
