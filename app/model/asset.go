package model

import "time"

// AssetFolder stores one active or soft-deleted resource folder.
type AssetFolder struct {
	ID             uint64     `gorm:"primaryKey;autoIncrement;type:bigint unsigned" json:"id"`
	ParentID       *uint64    `gorm:"column:parent_id;type:bigint unsigned;index" json:"parentId"`
	ParentScope    *uint64    `gorm:"column:parent_scope;->" json:"-"`
	Name           string     `gorm:"size:128;collation:utf8mb4_bin;not null" json:"name"`
	OwnerAdminID   uint64     `gorm:"column:owner_admin_id;type:bigint unsigned;not null;index" json:"ownerId"`
	CreatorAdminID uint64     `gorm:"column:creator_admin_id;type:bigint unsigned;not null" json:"creatorId"`
	DeletedAt      *time.Time `gorm:"column:deleted_at;index" json:"-"`
	CreatedAt      time.Time  `gorm:"column:gmt_create;autoCreateTime" json:"createdAt"`
	UpdatedAt      time.Time  `gorm:"column:gmt_modified;autoUpdateTime" json:"updatedAt"`
	ActiveMarker   *int       `gorm:"column:active_marker;->" json:"-"`
}

// TableName returns the asset folder table name.
func (AssetFolder) TableName() string { return "asset_folder" }

// AssetImage stores processed image metadata and its folder binding.
type AssetImage struct {
	ID             uint64     `gorm:"primaryKey;autoIncrement;type:bigint unsigned" json:"id"`
	FolderID       uint64     `gorm:"column:folder_id;type:bigint unsigned;not null;index" json:"folderId"`
	OwnerAdminID   uint64     `gorm:"column:owner_admin_id;type:bigint unsigned;not null;index" json:"ownerId"`
	CreatorAdminID uint64     `gorm:"column:creator_admin_id;type:bigint unsigned;not null" json:"creatorId"`
	OriginalName   string     `gorm:"column:original_name;size:255;not null" json:"originalName"`
	StorageKey     string     `gorm:"column:storage_key;size:512;not null;uniqueIndex" json:"-"`
	MIMEType       string     `gorm:"column:mime_type;size:64;not null" json:"mimeType"`
	Size           int64      `gorm:"not null;type:int unsigned" json:"size"`
	Width          int        `gorm:"not null;type:int unsigned" json:"width"`
	Height         int        `gorm:"not null;type:int unsigned" json:"height"`
	DeletedAt      *time.Time `gorm:"column:deleted_at;index" json:"-"`
	CreatedAt      time.Time  `gorm:"column:gmt_create;autoCreateTime" json:"createdAt"`
	UpdatedAt      time.Time  `gorm:"column:gmt_modified;autoUpdateTime" json:"updatedAt"`
}

// TableName returns the asset image table name.
func (AssetImage) TableName() string { return "asset_image" }
