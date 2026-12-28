package dto

import "github.com/nixwai/xy-go-gin-server/app/ginext"

// Request 更新菜单中可修改的展示字段。
type Request struct {
	ID       string                `json:"id" binding:"required"`
	Title    ginext.NullableString `json:"title"`
	Order    ginext.NullableInt    `json:"order"`
	IsActive ginext.NullableBool   `json:"isActive"`
}

// OrderNumber 以 float64 返回排序值，并报告该字段是否提供了非 null 值。
func (r Request) OrderNumber() (float64, bool) {
	if r.Order.Value != nil {
		return float64(*r.Order.Value), true
	}
	return 0, false
}

// OrderNull 判断排序字段是否为显式 JSON null。
func (r Request) OrderNull() bool {
	return r.Order.Set && r.Order.Value == nil
}

// UpdateRequest 是保存可超出 Go int 范围排序值的菜单更新请求结构。
type UpdateRequest struct {
	ID       string                `json:"id" binding:"required"`
	Title    ginext.NullableString `json:"title"`
	Order    OrderValue            `json:"order"`
	IsActive ginext.NullableBool   `json:"isActive"`
}

// StatusRequest 是菜单启用或停用请求结构。
type StatusRequest struct {
	ID string `json:"id" binding:"required"`
}

// Response 是公开的菜单项结构。
type Response struct {
	ID                  string  `json:"id"`
	MenuKey             string  `json:"menuKey"`
	ParentKey           *string `json:"parentKey"`
	Title               string  `json:"title"`
	Path                string  `json:"path"`
	Order               int     `json:"order"`
	PermissionCode      *string `json:"permissionCode"`
	IsRootOnly          bool    `json:"isRootOnly"`
	IsActive            bool    `json:"isActive"`
	PermissionAvailable bool    `json:"permissionAvailable"`
}

// ListResponse 是带包装的菜单列表响应。
type ListResponse struct {
	Items []Response `json:"items"`
	Total int        `json:"total"`
}
