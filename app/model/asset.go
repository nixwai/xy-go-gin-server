package model

import "time"

// AssetFolder 保存有效或已软删除的资源文件夹。
type AssetFolder struct {
	ID       uint64  `gorm:"primaryKey;autoIncrement;type:bigint unsigned" json:"id"`
	ParentID *uint64 `gorm:"column:parent_id;type:bigint unsigned;index" json:"parentId"`
	// ParentScope 是 parent_id 的零值生成列，用于建立同级文件夹唯一约束。
	ParentScope    *uint64    `gorm:"column:parent_scope;->" json:"-"`
	Name           string     `gorm:"size:128;collation:utf8mb4_bin;not null" json:"name"`
	OwnerAdminID   uint64     `gorm:"column:owner_admin_id;type:bigint unsigned;not null;index" json:"ownerId"`
	CreatorAdminID uint64     `gorm:"column:creator_admin_id;type:bigint unsigned;not null" json:"creatorId"`
	DeletedAt      *time.Time `gorm:"column:deleted_at;index" json:"-"`
	CreatedAt      time.Time  `gorm:"column:gmt_create;autoCreateTime" json:"createdAt"`
	UpdatedAt      time.Time  `gorm:"column:gmt_modified;autoUpdateTime" json:"updatedAt"`
	// ActiveMarker 在文件夹未软删除时为 1，用于建立有效记录唯一约束。
	ActiveMarker *int `gorm:"column:active_marker;->" json:"-"`
}

// TableName 返回资源文件夹表名。
func (AssetFolder) TableName() string { return "asset_folder" }

// AssetImage 保存处理后的图片元数据及其文件夹归属。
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

// TableName 返回资源图片表名。
func (AssetImage) TableName() string { return "asset_image" }
