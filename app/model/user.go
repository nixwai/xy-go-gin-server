package model

import "time"

// User 保存微信用户及用户模块维护的公开资料字段。
type User struct {
	ID          uint64     `gorm:"primaryKey;column:id" json:"id"`
	OpenID      *string    `gorm:"column:open_id;size:64;uniqueIndex:uk_user_open_id" json:"openId"`
	UnionID     *string    `gorm:"column:union_id;size:64" json:"unionId"`
	Nickname    *string    `gorm:"column:nickname;size:128" json:"nickname"`
	AvatarURL   *string    `gorm:"column:avatar_url;size:512" json:"avatarUrl"`
	IsActive    bool       `gorm:"column:is_active;not null;default:true" json:"isActive"`
	LastLoginAt *time.Time `gorm:"column:last_login_at" json:"lastLoginAt"`
	DeletedAt   *time.Time `gorm:"column:deleted_at;index" json:"-"`
	CreatedAt   time.Time  `gorm:"column:gmt_create;autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time  `gorm:"column:gmt_modified;autoUpdateTime" json:"updatedAt"`
}

// TableName 返回用户表名。
func (User) TableName() string { return "user" }
