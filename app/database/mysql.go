// Package database 打开 MySQL 连接并传播事务上下文。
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

// Open 打开配置指定的 MySQL 连接。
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

// Handle 返回当前事务句柄；没有活动事务时返回基础数据库连接。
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

// Transaction 在事务中执行 work；若已存在活动事务则直接复用。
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

// IsDuplicate 判断错误是否为 MySQL 唯一键冲突。
func IsDuplicate(err error) bool {
	var mysqlErr *mysqlDriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
