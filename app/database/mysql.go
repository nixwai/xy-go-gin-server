// Package database opens MySQL and carries transaction context.
package database

import (
	"context"
	"errors"
	"fmt"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nixwai/xy-go-gin-server/app/config"
	mysqlGorm "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type transactionKey struct{}

// Open opens the configured MySQL connection.
func Open(cfg config.DatabaseConfig) (*gorm.DB, error) {
	if !cfg.Enabled {
		return nil, nil
	}
	db, err := gorm.Open(mysqlGorm.Open(cfg.DSN), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	return db, nil
}

// Handle returns the active transaction or the base database.
func Handle(ctx context.Context, db *gorm.DB) *gorm.DB {
	if ctx != nil {
		if tx, ok := ctx.Value(transactionKey{}).(*gorm.DB); ok {
			return tx
		}
	}
	if ctx == nil {
		return db
	}
	return db.WithContext(ctx)
}

// Transaction runs work in a transaction and reuses an active transaction.
func Transaction(ctx context.Context, db *gorm.DB, work func(context.Context) error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Value(transactionKey{}) != nil {
		return work(ctx)
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return work(context.WithValue(ctx, transactionKey{}, tx))
	})
}

// IsDuplicate reports a MySQL unique-key violation.
func IsDuplicate(err error) bool {
	var mysqlErr *mysqlDriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
