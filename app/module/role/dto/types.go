package dto

import "github.com/nixwai/xy-go-gin-server/app/ginext"

// ListQuery contains role filters and page settings.
type ListQuery struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"pageSize" json:"pageSize"`
	Code     string `form:"code" json:"code"`
	Name     string `form:"name" json:"name"`
	IsActive *bool  `form:"isActive" json:"isActive"`
	IsSystem *bool  `form:"isSystem" json:"isSystem"`
}

// CreateInput contains role creation fields.
type CreateInput struct {
	Code        string
	Name        string
	Description *string
}

// UpdateInput contains mutable role fields.
type UpdateInput struct {
	ID          string
	Name        ginext.NullableString
	Description ginext.NullableString
	IsActive    ginext.NullableBool
}

// BindingInput contains a role and permission ID list.
type BindingInput struct {
	RoleID        string   `json:"roleId"`
	PermissionIDs []string `json:"permissionIds"`
}

// Response is the public role representation.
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

// Page is a page of public roles.
type Page struct {
	Items           []Response `json:"items"`
	Total           int64      `json:"total"`
	Page            int        `json:"page"`
	PageSize        int        `json:"pageSize"`
	TotalPages      int        `json:"totalPages"`
	HasNextPage     bool       `json:"hasNextPage"`
	HasPreviousPage bool       `json:"hasPreviousPage"`
}

// CreateRequest is the transport request for role creation.
type CreateRequest struct {
	Code        string  `json:"code" binding:"required"`
	Name        string  `json:"name" binding:"required"`
	Description *string `json:"description"`
}

// UpdateRequest is the transport request for role updates.
type UpdateRequest struct {
	ID          string                `json:"id" binding:"required"`
	Name        ginext.NullableString `json:"name"`
	Description ginext.NullableString `json:"description"`
	IsActive    ginext.NullableBool   `json:"isActive"`
}

// IDRequest identifies a role.
type IDRequest struct {
	ID string `json:"id" binding:"required"`
}
