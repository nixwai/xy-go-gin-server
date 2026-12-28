package model

import "time"

// AuditLog stores an administrator or system operation record.
type AuditLog struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement;type:bigint unsigned" json:"id"`
	ActorAdminID *uint64        `gorm:"column:actor_admin_id;type:bigint unsigned;index" json:"actorAdminId"`
	Action       string         `gorm:"size:64;not null" json:"action"`
	ResourceType string         `gorm:"column:resource_type;size:64;not null;index" json:"resourceType"`
	TargetID     *string        `gorm:"column:target_id;size:64;index" json:"targetId"`
	Details      map[string]any `gorm:"serializer:json;type:json" json:"details"`
	Succeeded    bool           `gorm:"not null;default:true" json:"succeeded"`
	CreatedAt    time.Time      `gorm:"column:gmt_create;autoCreateTime;index" json:"createdAt"`
	UpdatedAt    time.Time      `gorm:"column:gmt_modified;autoUpdateTime" json:"updatedAt"`
}

// TableName returns the audit log table name.
func (AuditLog) TableName() string { return "audit_log" }
