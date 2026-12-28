package repository

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/role/dto"
)

// Repository persists roles and role-permission assignments.
type Repository interface {
	List(context.Context, dto.ListQuery) ([]model.Role, int64, error)
	FindByID(context.Context, uint64) (*model.Role, error)
	FindByIDs(context.Context, []uint64) ([]model.Role, error)
	FindByCode(context.Context, string) (*model.Role, error)
	FindByCodeIncludingDeleted(context.Context, string) (*model.Role, error)
	Create(context.Context, *model.Role) (*model.Role, error)
	Update(context.Context, uint64, map[string]any) (*model.Role, error)
	Restore(context.Context, uint64, map[string]any) (*model.Role, error)
	SoftDelete(context.Context, uint64) error
	BindPermissions(context.Context, uint64, []uint64) error
	UnbindPermissions(context.Context, uint64, []uint64) error
}
