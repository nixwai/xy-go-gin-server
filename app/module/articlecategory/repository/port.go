package repository

import (
	"context"
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/dto"
)

// Store defines category persistence.
type Store interface {
	List(context.Context, dto.CategoryQuery) ([]model.ArticleCategory, int64, error)
	FindByID(context.Context, uint64, bool) (*model.ArticleCategory, error)
	FindMany(context.Context, []uint64) ([]model.ArticleCategory, error)
	Create(context.Context, *model.ArticleCategory) error
	Update(context.Context, uint64, map[string]any) error
	SoftDelete(context.Context, uint64) error
	Run(context.Context, func(context.Context, Store) error) error
}

// IsDuplicate reports a memory-repository duplicate constraint violation.
func IsDuplicate(err error) bool {
	var target duplicateError
	return errors.As(err, &target)
}
