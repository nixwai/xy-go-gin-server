// Package bootstrap 组装 HTTP 服务生命周期。
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Application 持有 HTTP 服务及可选的后台生命周期钩子。
type Application struct {
	// Server 是实际监听的 HTTP 服务。
	Server *http.Server
	// Start 在监听前启动后台任务。
	Start func(context.Context)
	// Stop 在服务退出时清理后台任务。
	Stop func()
}

// Run 运行 HTTP 服务直到上下文取消，并触发已配置的启动和停止钩子。
func (a *Application) Run(ctx context.Context) error {
	if a == nil || a.Server == nil {
		return errors.New("HTTP server is not initialized")
	}
	if a.Start != nil {
		a.Start(ctx)
	}
	if a.Stop != nil {
		defer a.Stop()
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- a.Server.ListenAndServe() }()
	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("HTTP server stopped unexpectedly: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		shutdownErr := a.Server.Shutdown(shutdownCtx)
		serveErr := <-serveErr
		if shutdownErr != nil {
			return fmt.Errorf("shutdown HTTP server: %w", shutdownErr)
		}
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server stopped during shutdown: %w", serveErr)
		}
		return nil
	}
}
