package auth

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/module/auth/transport"
)

// Dependencies contains the inputs used to assemble the authentication module.
type Dependencies struct {
	Options          Options
	CleanupRetention time.Duration
	CleanupBatchSize int
	CleanupInterval  time.Duration
}

// Module contains the authentication service, cleanup lifecycle, and HTTP handler.
type Module struct {
	Service *Service
	Cleanup *CleanupService
	Handler *transport.Handler
}

// NewModule assembles the authentication module without starting background work.
func NewModule(deps Dependencies) (*Module, error) {
	service, err := NewService(deps.Options)
	if err != nil {
		return nil, err
	}
	return &Module{
		Service: service,
		Cleanup: NewCleanupService(service, deps.CleanupRetention, deps.CleanupBatchSize, deps.CleanupInterval),
		Handler: transport.NewHandler(service),
	}, nil
}

// RegisterRoutes registers the authentication module routes.
func (m *Module) RegisterRoutes(router gin.IRouter) {
	if m == nil || m.Handler == nil {
		return
	}
	m.Handler.Register(router)
}

// Start starts the session cleanup worker when configured.
func (m *Module) Start(ctx context.Context) {
	if m != nil && m.Cleanup != nil {
		m.Cleanup.Start(ctx)
	}
}

// Stop stops the session cleanup worker and waits for it to exit.
func (m *Module) Stop() {
	if m != nil && m.Cleanup != nil {
		m.Cleanup.Stop()
	}
}
