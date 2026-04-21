package domain

import (
	"time"

	"github.com/google/uuid"
)

// AdminAuditLog records every mutating action performed by an admin.
// AdminID is a nullable pointer to allow logging failed authentication attempts
// where no admin identity has been established yet.
type AdminAuditLog struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey"       json:"id"`
	AdminID      *uuid.UUID     `gorm:"type:uuid;index"             json:"admin_id"`
	Action       string         `gorm:"not null"                    json:"action"`
	ResourceType string         `                                   json:"resource_type"`
	ResourceID   string         `                                   json:"resource_id"`
	Payload      map[string]any `gorm:"type:jsonb;serializer:json"  json:"payload"`
	IP           string         `                                   json:"ip"`
	UserAgent    string         `gorm:"type:text"                  json:"user_agent"`
	CreatedAt    time.Time      `gorm:"autoCreateTime"              json:"created_at"`
}

func (AdminAuditLog) TableName() string { return "admin_audit_logs" }
