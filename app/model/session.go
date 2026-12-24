package model

import "time"

// Session stores one refresh-token record for either an administrator or a user.
type Session struct {
	ID                  uint64     `gorm:"primaryKey;column:id" json:"id"`
	SubjectID           uint64     `gorm:"column:subject_id;index" json:"-"`
	Role                string     `gorm:"column:role;index" json:"-"`
	SessionFamilyID     string     `gorm:"column:session_family_id;index" json:"-"`
	TokenHash           string     `gorm:"column:token_hash;uniqueIndex" json:"-"`
	ExpiresAt           time.Time  `gorm:"column:expires_at;index" json:"-"`
	RevokedAt           *time.Time `gorm:"column:revoked_at" json:"-"`
	ReplacedBySessionID *uint64    `gorm:"column:replaced_by_session_id" json:"-"`
	CreatedAt           time.Time  `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt           time.Time  `gorm:"column:updated_at" json:"updatedAt"`
	LastUsedAt          *time.Time `gorm:"column:last_used_at" json:"-"`
}

// TableName returns the refresh-token session table name.
func (Session) TableName() string { return "session" }
