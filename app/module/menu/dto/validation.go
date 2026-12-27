package dto

import (
	"math"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Validate checks menu update input.
func (r Request) Validate() error {
	if r.ID == "" {
		return response.New(response.CodeBadRequest, "菜单 ID 不能为空")
	}
	if r.Title.Set && r.Title.Value != nil {
		if len(*r.Title.Value) == 0 || ginext.StringLength(*r.Title.Value) > 128 {
			return response.New(response.CodeBadRequest, "菜单标题长度必须为1到128个字符")
		}
	}
	if r.Order.Set {
		if number, ok := r.OrderNumber(); ok {
			if math.IsNaN(number) || math.IsInf(number, 0) || math.Trunc(number) != number {
				return response.New(response.CodeBadRequest, "菜单排序必须是整数")
			}
			if number < 0 {
				return response.New(response.CodeBadRequest, "菜单排序不能小于0")
			}
		}
	}
	return nil
}
