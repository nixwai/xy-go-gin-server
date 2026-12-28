package dto

import "github.com/nixwai/xy-go-gin-server/app/ginext"

// ListQuery 保存管理员列表筛选条件和分页参数。
type ListQuery struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"pageSize" json:"pageSize"`
	ID       string `form:"id" json:"id"`
	Username string `form:"username" json:"username"`
	IsActive *bool  `form:"isActive" json:"isActive"`
	IsRoot   *bool  `form:"isRoot" json:"isRoot"`
}

// CreateInput 保存密码解密后的管理员创建数据。
type CreateInput struct {
	Username        string
	Password        string
	IsRoot          bool
	CurrentPassword string
}

// UpdateInput 保存管理员可更新字段。
type UpdateInput struct {
	ID              string
	Username        *string
	UsernameSet     bool
	UsernameNull    bool
	Password        string
	IsActive        *bool
	IsActiveSet     bool
	IsActiveNull    bool
	IsRoot          *bool
	IsRootSet       bool
	IsRootNull      bool
	CurrentPassword string
}

// PublicAdmin 是不含口令材料的公开管理员表示。
type PublicAdmin struct {
	ID        string   `json:"id"`
	Username  string   `json:"username"`
	IsActive  bool     `json:"isActive"`
	IsRoot    bool     `json:"isRoot"`
	RoleIDs   []string `json:"roleIds"`
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
}

// ListResult 是公开管理员记录的分页结果。
type ListResult struct {
	Items           []PublicAdmin `json:"items"`
	Total           int64         `json:"total"`
	Page            int           `json:"page"`
	PageSize        int           `json:"pageSize"`
	TotalPages      int           `json:"totalPages"`
	HasNextPage     bool          `json:"hasNextPage"`
	HasPreviousPage bool          `json:"hasPreviousPage"`
}

// CreateRequest 是管理员创建接口的请求结构。
type CreateRequest struct {
	Username        string                `json:"username" binding:"required"`
	Password        string                `json:"password" binding:"required"`
	IsRoot          bool                  `json:"isRoot"`
	CurrentPassword ginext.NullableString `json:"currentPassword"`
}

// UpdateRequest 是管理员更新接口的请求结构。
type UpdateRequest struct {
	ID              string                `json:"id" binding:"required"`
	Username        ginext.NullableString `json:"username"`
	Password        ginext.NullableString `json:"password"`
	IsActive        ginext.NullableBool   `json:"isActive"`
	IsRoot          ginext.NullableBool   `json:"isRoot"`
	CurrentPassword ginext.NullableString `json:"currentPassword"`
}

// ResetPasswordRequest 是管理员重置密码接口的请求结构。
type ResetPasswordRequest struct {
	ID              string `json:"id" binding:"required"`
	Password        string `json:"password" binding:"required"`
	CurrentPassword string `json:"currentPassword" binding:"required"`
}

// SoftDeleteRequest 是管理员删除接口的请求结构。
type SoftDeleteRequest struct {
	ID              string                `json:"id" binding:"required"`
	CurrentPassword ginext.NullableString `json:"currentPassword"`
}

// RoleBindingRequest 是管理员角色变更接口的请求结构。
type RoleBindingRequest struct {
	AdminID string `json:"adminId"`
	RoleID  string `json:"roleId"`
}
