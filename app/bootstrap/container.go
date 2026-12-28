// Package bootstrap 构造共享服务依赖。
package bootstrap

import (
	"fmt"
	"github.com/nixwai/xy-go-gin-server/app/config"
	"github.com/nixwai/xy-go-gin-server/app/database"
	"github.com/nixwai/xy-go-gin-server/app/security"
	"gorm.io/gorm"
)

// Deps 保存进程级基础设施依赖。
type Deps struct {
	Config            config.Config
	DB                *gorm.DB
	PasswordTransport *security.PasswordTransport
}

// NewDeps 根据配置和数据库创建共享基础设施。
func NewDeps(cfg config.Config, db *gorm.DB) (*Deps, error) {
	transport, err := security.NewPasswordTransport(cfg.Auth.RSAPrivateKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("create password transport: %w", err)
	}
	return &Deps{Config: cfg, DB: db, PasswordTransport: transport}, nil
}

// OpenDB 打开配置指定的数据库连接。
func OpenDB(cfg config.Config) (*gorm.DB, error) { return database.Open(cfg.Database) }
