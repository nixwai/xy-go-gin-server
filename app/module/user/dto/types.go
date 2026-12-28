package dto

import (
	"time"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
)

// CreateInput 描述开发登录或认证创建的用户。
type CreateInput struct {
	OpenID      *string
	UnionID     *string
	Nickname    *string
	AvatarURL   *string
	IsActive    bool
	LastLoginAt *time.Time
}

// WechatIdentityInput 描述微信登录返回的用户身份。
type WechatIdentityInput struct {
	OpenID      string
	UnionID     *string
	Nickname    *string
	AvatarURL   *string
	LastLoginAt *time.Time
}

// ListQuery 保存管理员用户管理列表的筛选和分页参数。
type ListQuery struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"pageSize" json:"pageSize"`
	ID       string `form:"id" json:"id"`
	OpenID   string `form:"openId" json:"openId"`
	UnionID  string `form:"unionId" json:"unionId"`
	Nickname string `form:"nickname" json:"nickname"`
	IsActive *bool  `form:"isActive" json:"isActive"`
}

// UpdateRequest 保存管理员可编辑的用户字段。
type UpdateRequest struct {
	ID        string                `json:"id"`
	Nickname  ginext.NullableString `json:"nickname"`
	AvatarURL ginext.NullableString `json:"avatarUrl"`
	IsActive  ginext.NullableBool   `json:"isActive"`
}

// UserResponse 是资料和管理接口返回的公开用户表示。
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

// ProfileResponse 是当前用户的公开资料。
type ProfileResponse struct {
	ID        string  `json:"id"`
	Nickname  *string `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
	IsActive  bool    `json:"isActive"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

// Page 保存一页用户管理记录。
type Page struct {
	Items           []UserResponse `json:"items"`
	Total           int64          `json:"total"`
	Page            int            `json:"page"`
	PageSize        int            `json:"pageSize"`
	TotalPages      int            `json:"totalPages"`
	HasNextPage     bool           `json:"hasNextPage"`
	HasPreviousPage bool           `json:"hasPreviousPage"`
}
