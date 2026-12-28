package model

import "time"

// Admin 保存管理员账号、口令哈希与盐、启用状态和根管理员标记。
type Admin struct {
	ID           uint64     `gorm:"primaryKey;autoIncrement;type:bigint unsigned" json:"id"`
	Username     string     `gorm:"size:64;not null;uniqueIndex:uk_admin_username" json:"username"`
	PasswordHash string     `gorm:"size:128;not null" json:"-"`
	PasswordSalt string     `gorm:"size:32;not null" json:"-"`
	IsActive     bool       `gorm:"not null;default:true" json:"isActive"`
	IsRoot       bool       `gorm:"column:is_root;not null;default:false" json:"isRoot"`
	DeletedAt    *time.Time `gorm:"column:deleted_at;index" json:"-"`
	CreatedAt    time.Time  `gorm:"column:gmt_create;autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time  `gorm:"column:gmt_modified;autoUpdateTime" json:"updatedAt"`
}

// TableName 返回管理员表名。
func (Admin) TableName() string { return "admin" }
