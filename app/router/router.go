// Package router composes the HTTP server kernel and module route registrations.
package router

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/bootstrap"
	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/middleware"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// New creates the configured Gin application and all business modules.
func New(deps *bootstrap.Deps) (*bootstrap.Application, error) {
	if deps == nil {
		return nil, fmt.Errorf("dependencies are nil")
	}
	modules, err := bootstrap.BuildModules(deps)
	if err != nil {
		return nil, err
	}
	return newApplication(deps, modules)
}

func newApplication(deps *bootstrap.Deps, modules *bootstrap.Modules) (*bootstrap.Application, error) {
	engine := gin.New()
	engine.RedirectTrailingSlash = false
	engine.RedirectFixedPath = false
	engine.RemoveExtraSlash = false
	engine.Use(middleware.Recovery(), middleware.SecurityHeaders(), middleware.RequestID(), middleware.CORS(deps.Config.CORS.Origins), ginext.JSONBodyLimit(deps.Config.App.JSONBodyLimit), middleware.RateLimit(deps.Config.Throttler.TTL, deps.Config.Throttler.Limit, time.Now))
	development := deps.Config.App.Environment == "development"
	if development && modules.LocalFiles != nil {
		registerLocalFiles(engine, modules.LocalFiles)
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
	for _, register := range modules.Routes {
		register(api, modules.Guard)
	}
	notFound := func(c *gin.Context) {
		response.Fail(c, response.New(response.CodeNotFound, "请求的资源不存在"))
	}
	engine.HandleMethodNotAllowed = true
	engine.NoRoute(notFound)
	engine.NoMethod(notFound)
	excludedTrailingPrefixes := []string{"/" + prefix + "/docs"}
	if swaggerPath := strings.Trim(deps.Config.Swagger.Path, "/"); swaggerPath != "" {
		excludedTrailingPrefixes = append(excludedTrailingPrefixes, "/"+prefix+"/"+swaggerPath)
	}
	server := &http.Server{Addr: fmt.Sprintf(":%d", deps.Config.App.Port), Handler: middleware.HeadGET(engine, excludedTrailingPrefixes...), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	return &bootstrap.Application{Server: server, Start: modules.Start, Stop: modules.Stop}, nil
}
