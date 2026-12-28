package dto

import (
	"time"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
)

// CreateInput describes a user created by development login or authentication.
type CreateInput struct {
	OpenID      *string
	UnionID     *string
	Nickname    *string
	AvatarURL   *string
	IsActive    bool
	LastLoginAt *time.Time
}

// WechatIdentityInput describes a user identity returned by WeChat login.
type WechatIdentityInput struct {
	OpenID      string
	UnionID     *string
	Nickname    *string
	AvatarURL   *string
	LastLoginAt *time.Time
}

// ListQuery contains filters and pagination for administrator user management.
type ListQuery struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"pageSize" json:"pageSize"`
	ID       string `form:"id" json:"id"`
	OpenID   string `form:"openId" json:"openId"`
	UnionID  string `form:"unionId" json:"unionId"`
	Nickname string `form:"nickname" json:"nickname"`
	IsActive *bool  `form:"isActive" json:"isActive"`
}

// UpdateRequest contains administrator-editable user fields.
type UpdateRequest struct {
	ID        string                `json:"id"`
	Nickname  ginext.NullableString `json:"nickname"`
	AvatarURL ginext.NullableString `json:"avatarUrl"`
	IsActive  ginext.NullableBool   `json:"isActive"`
}

// UserResponse is the public user representation returned by profile and management APIs.
type UserResponse struct {
	ID          string  `json:"id"`
	OpenID      *string `json:"openId"`
	UnionID     *string `json:"unionId"`
	Nickname    *string `json:"nickname"`
	AvatarURL   *string `json:"avatarUrl"`
	IsActive    bool    `json:"isActive"`
	LastLoginAt *string `json:"lastLoginAt"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

// ProfileResponse is the current user's public profile.
type ProfileResponse struct {
	ID        string  `json:"id"`
	Nickname  *string `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
	IsActive  bool    `json:"isActive"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

// Page contains a page of management records.
type Page struct {
	Items           []UserResponse `json:"items"`
	Total           int64          `json:"total"`
	Page            int            `json:"page"`
	PageSize        int            `json:"pageSize"`
	TotalPages      int            `json:"totalPages"`
	HasNextPage     bool           `json:"hasNextPage"`
	HasPreviousPage bool           `json:"hasPreviousPage"`
}
