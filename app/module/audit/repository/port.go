package repository

import (
	"context"
	"math/big"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/dto"
)

// Cursor 标识游标分页最后返回的记录位置。
type Cursor struct {
	CreatedAt time.Time
	// ID 是记录 ID 的任意精度值，用于跨 MySQL BIGINT UNSIGNED 边界分页。
	ID *big.Int
}

// Repository 持久化审计记录。
type Repository interface {
	// Create 保存一条审计记录。
	Create(context.Context, *model.AuditLog) error
	// List 按查询条件返回审计记录，并支持游标位置。
	List(context.Context, dto.ListQuery, *Cursor) ([]model.AuditLog, error)
}
