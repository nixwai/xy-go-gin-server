package repository

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/user/dto"
)

// Repository persists users.
type Repository interface {
	FindByID(ctx context.Context, id string) (*model.User, error)
	FindByOpenID(ctx context.Context, openID string) (*model.User, error)
	Create(ctx context.Context, input dto.CreateInput) (*model.User, error)
	UpsertWechat(ctx context.Context, input dto.WechatIdentityInput) (*model.User, error)
	List(ctx context.Context, query dto.ListQuery) ([]model.User, int64, error)
	Update(ctx context.Context, id string, changes map[string]any) (*model.User, error)
}
