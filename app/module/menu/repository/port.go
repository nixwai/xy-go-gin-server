package repository

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
)

// Repository persists menu records.
type Repository interface {
	List(context.Context) ([]model.Menu, error)
	FindByID(context.Context, uint64) (*model.Menu, error)
	FindByMenuKey(context.Context, string) (*model.Menu, error)
	Create(context.Context, *model.Menu) (*model.Menu, error)
	Update(context.Context, uint64, map[string]any) (*model.Menu, error)
}
