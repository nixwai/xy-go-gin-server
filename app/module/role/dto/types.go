package dto

import "github.com/nixwai/xy-go-gin-server/app/ginext"

// ListQuery 保存角色筛选条件和分页参数。
type ListQuery struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"pageSize" json:"pageSize"`
	Code     string `form:"code" json:"code"`
	Name     string `form:"name" json:"name"`
	IsActive *bool  `form:"isActive" json:"isActive"`
	IsSystem *bool  `form:"isSystem" json:"isSystem"`
}

// CreateInput 保存角色创建字段。
type CreateInput struct {
	Code        string
	Name        string
	Description *string
}

// UpdateInput 保存可修改的角色字段。
type UpdateInput struct {
	ID          string
	Name        ginext.NullableString
	Description ginext.NullableString
	IsActive    ginext.NullableBool
}

// BindingInput 保存角色 ID 和权限 ID 列表。
type BindingInput struct {
	RoleID        string   `json:"roleId"`
	PermissionIDs []string `json:"permissionIds"`
}

// Response 是公开的角色表示。
type Response struct {
	ID            string   `json:"id"`
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	Description   *string  `json:"description"`
	IsActive      bool     `json:"isActive"`
	IsSystem      bool     `json:"isSystem"`
	IsProtected   bool     `json:"isProtected"`
	DeletedAt     *string  `json:"deletedAt"`
	PermissionIDs []string `json:"permissionIds"`
}

// Page 是公开角色的分页结果。
type Page struct {
	Items           []Response `json:"items"`
	Total           int64      `json:"total"`
	Page            int        `json:"page"`
	PageSize        int        `json:"pageSize"`
	TotalPages      int        `json:"totalPages"`
	HasNextPage     bool       `json:"hasNextPage"`
	HasPreviousPage bool       `json:"hasPreviousPage"`
}

// CreateRequest 是角色创建接口的请求结构。
type CreateRequest struct {
	Code        string  `json:"code" binding:"required"`
	Name        string  `json:"name" binding:"required"`
	Description *string `json:"description"`
}

// UpdateRequest 是角色更新接口的请求结构。
type UpdateRequest struct {
	ID          string                `json:"id" binding:"required"`
	Name        ginext.NullableString `json:"name"`
	Description ginext.NullableString `json:"description"`
	IsActive    ginext.NullableBool   `json:"isActive"`
}

// IDRequest 标识一个角色。
type IDRequest struct {
	ID string `json:"id" binding:"required"`
}
