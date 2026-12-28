package repository

import (
	"context"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/user/dto"
)

// Repository 持久化用户数据。
type Repository interface {
	// FindByID 按 ID 返回未删除的用户；不存在时返回 nil。
	FindByID(ctx context.Context, id string) (*model.User, error)
	// FindByOpenID 按微信 open ID 返回未删除的用户；不存在时返回 nil。
	FindByOpenID(ctx context.Context, openID string) (*model.User, error)
	// Create 创建用户并返回写入后的记录。
	Create(ctx context.Context, input dto.CreateInput) (*model.User, error)
	// UpsertWechat 按 open ID 创建或更新用户。
	UpsertWechat(ctx context.Context, input dto.WechatIdentityInput) (*model.User, error)
	// List 按筛选条件分页返回用户及总数。
	List(ctx context.Context, query dto.ListQuery) ([]model.User, int64, error)
	// Update 更新指定用户字段并返回最新记录。
	Update(ctx context.Context, id string, changes map[string]any) (*model.User, error)
}
