package repository

import (
	"context"
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory/dto"
)

// Store 定义分类持久化能力。
type Store interface {
	// List 按筛选条件分页返回有效分类及总数。
	List(context.Context, dto.CategoryQuery) ([]model.ArticleCategory, int64, error)
	// FindByID 读取有效分类；lock 为 true 时获取行锁。
	FindByID(context.Context, uint64, bool) (*model.ArticleCategory, error)
	// FindMany 按 ID 批量返回有效分类。
	FindMany(context.Context, []uint64) ([]model.ArticleCategory, error)
	// Create 插入分类。
	Create(context.Context, *model.ArticleCategory) error
	// Update 更新有效分类的指定字段。
	Update(context.Context, uint64, map[string]any) error
	// SoftDelete 标记分类已删除。
	SoftDelete(context.Context, uint64) error
	// Run 在事务中执行分类仓储操作。
	Run(context.Context, func(context.Context, Store) error) error
}

// IsDuplicate 判断是否为内存仓储的唯一性约束冲突。
func IsDuplicate(err error) bool {
	var target duplicateError
	return errors.As(err, &target)
}
