// Package bootstrap constructs shared service dependencies.
package bootstrap

import (
	"fmt"
	"github.com/nixwai/xy-go-gin-server/app/config"
	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/security"
	"gorm.io/gorm"
)

// Deps contains process-wide infrastructure dependencies.
type Deps struct {
	Config            config.Config
	DB                *gorm.DB
	PasswordTransport *security.PasswordTransport
}

// NewDeps creates shared infrastructure from configuration and a database.
func NewDeps(cfg config.Config, db *gorm.DB) (*Deps, error) {
	transport, err := security.NewPasswordTransport(cfg.Auth.RSAPrivateKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("create password transport: %w", err)
	}
	return &Deps{Config: cfg, DB: db, PasswordTransport: transport}, nil
}

// OpenDB opens the configured database.
func OpenDB(cfg config.Config) (*gorm.DB, error) { return database.Open(cfg.Database) }
