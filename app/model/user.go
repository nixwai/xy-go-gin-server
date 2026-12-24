package model

import "time"

// User stores a WeChat user and the public profile fields managed by the user module.
type User struct {
	ID          uint64     `gorm:"primaryKey;column:id" json:"id"`
	OpenID      *string    `gorm:"column:open_id;uniqueIndex" json:"openId"`
	UnionID     *string    `gorm:"column:union_id" json:"unionId"`
	Nickname    *string    `gorm:"column:nickname" json:"nickname"`
	AvatarURL   *string    `gorm:"column:avatar_url" json:"avatarUrl"`
	IsActive    bool       `gorm:"column:is_active" json:"isActive"`
	LastLoginAt *time.Time `gorm:"column:last_login_at" json:"lastLoginAt"`
	DeletedAt   *time.Time `gorm:"column:deleted_at" json:"-"`
	CreatedAt   time.Time  `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt   time.Time  `gorm:"column:updated_at" json:"updatedAt"`
}

// TableName returns the user table name.
func (User) TableName() string { return "user" }
