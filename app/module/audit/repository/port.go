package repository

import (
	"context"
	"math/big"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit/dto"
)

// Cursor identifies the last record returned by a cursor page.
type Cursor struct {
	CreatedAt time.Time
	ID        *big.Int
}

// Repository persists audit records.
type Repository interface {
	Create(context.Context, *model.AuditLog) error
	List(context.Context, dto.ListQuery, *Cursor) ([]model.AuditLog, error)
}
