package model

import "time"

// Session 是管理员和用户认证流程共用的内部刷新令牌会话表示。
type Session struct {
	ID                  uint64
	SubjectID           uint64
	Role                string
	SessionFamilyID     string
	TokenHash           string
	ExpiresAt           time.Time
	RevokedAt           *time.Time
	ReplacedBySessionID *uint64
	CreatedAt           time.Time
	UpdatedAt           time.Time
	LastUsedAt          *time.Time
}

// AdminSession 保存一条管理员刷新令牌会话。
type AdminSession struct {
	ID                  uint64     `gorm:"primaryKey;autoIncrement;type:bigint unsigned"`
	AdminID             uint64     `gorm:"column:admin_id;not null;index"`
	SessionFamilyID     string     `gorm:"column:session_family_id;type:char(36);not null;index"`
	TokenHash           string     `gorm:"column:token_hash;type:char(64);not null;uniqueIndex:uk_admin_session_token_hash"`
	ExpiresAt           time.Time  `gorm:"column:expires_at;not null;index"`
	RevokedAt           *time.Time `gorm:"column:revoked_at"`
	ReplacedBySessionID *uint64    `gorm:"column:replaced_by_session_id;index"`
	CreatedAt           time.Time  `gorm:"column:gmt_create;autoCreateTime"`
	UpdatedAt           time.Time  `gorm:"column:gmt_modified;autoUpdateTime"`
	LastUsedAt          *time.Time `gorm:"column:last_used_at"`
}

// TableName 返回管理员会话表名。
func (AdminSession) TableName() string { return "admin_session" }

// UserSession 保存一条用户刷新令牌会话。
type UserSession struct {
	ID                  uint64     `gorm:"primaryKey;autoIncrement;type:bigint unsigned"`
	UserID              uint64     `gorm:"column:user_id;not null;index"`
	SessionFamilyID     string     `gorm:"column:session_family_id;type:char(36);not null;index"`
	TokenHash           string     `gorm:"column:token_hash;type:char(64);not null;uniqueIndex:uk_user_session_token_hash"`
	ExpiresAt           time.Time  `gorm:"column:expires_at;not null;index"`
	RevokedAt           *time.Time `gorm:"column:revoked_at"`
	ReplacedBySessionID *uint64    `gorm:"column:replaced_by_session_id;index"`
	CreatedAt           time.Time  `gorm:"column:gmt_create;autoCreateTime"`
	UpdatedAt           time.Time  `gorm:"column:gmt_modified;autoUpdateTime"`
	LastUsedAt          *time.Time `gorm:"column:last_used_at"`
}

// TableName 返回用户会话表名。
func (UserSession) TableName() string { return "user_session" }
