package dto

import "github.com/nixwai/xy-go-gin-server/app/ginext"

// ListQuery contains administrator list filters and page settings.
type ListQuery struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"pageSize" json:"pageSize"`
	ID       string `form:"id" json:"id"`
	Username string `form:"username" json:"username"`
	IsActive *bool  `form:"isActive" json:"isActive"`
	IsRoot   *bool  `form:"isRoot" json:"isRoot"`
}

// CreateInput contains administrator creation data after password transport decryption.
type CreateInput struct {
	Username        string
	Password        string
	IsRoot          bool
	CurrentPassword string
}

// UpdateInput contains administrator fields that may be changed.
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

// PublicAdmin is the administrator response without password material.
type PublicAdmin struct {
	ID        string   `json:"id"`
	Username  string   `json:"username"`
	IsActive  bool     `json:"isActive"`
	IsRoot    bool     `json:"isRoot"`
	RoleIDs   []string `json:"roleIds"`
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
}

// ListResult is a page of public administrator records.
type ListResult struct {
	Items           []PublicAdmin `json:"items"`
	Total           int64         `json:"total"`
	Page            int           `json:"page"`
	PageSize        int           `json:"pageSize"`
	TotalPages      int           `json:"totalPages"`
	HasNextPage     bool          `json:"hasNextPage"`
	HasPreviousPage bool          `json:"hasPreviousPage"`
}

// CreateRequest is the transport request for administrator creation.
type CreateRequest struct {
	Username        string                `json:"username" binding:"required"`
	Password        string                `json:"password" binding:"required"`
	IsRoot          bool                  `json:"isRoot"`
	CurrentPassword ginext.NullableString `json:"currentPassword"`
}

// UpdateRequest is the transport request for administrator updates.
type UpdateRequest struct {
	ID              string                `json:"id" binding:"required"`
	Username        ginext.NullableString `json:"username"`
	Password        ginext.NullableString `json:"password"`
	IsActive        ginext.NullableBool   `json:"isActive"`
	IsRoot          ginext.NullableBool   `json:"isRoot"`
	CurrentPassword ginext.NullableString `json:"currentPassword"`
}

// ResetPasswordRequest is the transport request for administrator password resets.
type ResetPasswordRequest struct {
	ID              string `json:"id" binding:"required"`
	Password        string `json:"password" binding:"required"`
	CurrentPassword string `json:"currentPassword" binding:"required"`
}

// SoftDeleteRequest is the transport request for administrator deletion.
type SoftDeleteRequest struct {
	ID              string                `json:"id" binding:"required"`
	CurrentPassword ginext.NullableString `json:"currentPassword"`
}

// RoleBindingRequest is the transport request for administrator-role changes.
type RoleBindingRequest struct {
	AdminID string `json:"adminId"`
	RoleID  string `json:"roleId"`
}
