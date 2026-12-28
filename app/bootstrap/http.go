// Package bootstrap assembles the HTTP server lifecycle.
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Application owns the HTTP server and optional background lifecycle hooks.
type Application struct {
	Server *http.Server
	Start  func(context.Context)
	Stop   func()
}

// Run serves requests until the context is cancelled.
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
