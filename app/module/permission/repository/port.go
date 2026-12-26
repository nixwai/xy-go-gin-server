package repository

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
)

// Definition is the code-owned description synchronized into permission storage.
type Definition struct {
	Code         string
	Name         string
	Description  string
	Category     string
	IsAssignable bool
	IsProtected  bool
}

// Repository persists permission records.
type Repository interface {
	List(context.Context) ([]model.Permission, error)
	FindByID(context.Context, uint64) (*model.Permission, error)
	FindByCode(context.Context, string) (*model.Permission, error)
	FindByIDs(context.Context, []uint64) ([]model.Permission, error)
	Create(context.Context, *model.Permission) (*model.Permission, error)
	UpdateDefinition(context.Context, uint64, Definition) (*model.Permission, error)
	SetActive(context.Context, uint64, bool) (*model.Permission, error)
}
