package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// DisputeStatus mirrors the disputes.status check constraint.
type DisputeStatus string

const (
	DisputeStatusOpen        DisputeStatus = "open"
	DisputeStatusUnderReview DisputeStatus = "under_review"
	DisputeStatusResolved    DisputeStatus = "resolved"
	DisputeStatusRejected    DisputeStatus = "rejected"
)

// Dispute represents an order dispute (table: disputes).
// This struct is used only for GORM queries — schema is managed by golang-migrate
// (migrations/000002_disputes.up.sql). Do NOT register it in AutoMigrate in main.go.
type Dispute struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primaryKey"                json:"id"`
	OrderID            uuid.UUID      `gorm:"type:uuid;not null;index"            json:"order_id"`
	OpenedByUserID     uuid.UUID      `gorm:"type:uuid;not null;index"            json:"opened_by_user_id"`
	Reason             string         `gorm:"type:text;not null"                  json:"reason"`
	Status             DisputeStatus  `gorm:"size:30;not null;default:open;index" json:"status"`
	ResolutionNotes    *string        `gorm:"type:text"                           json:"resolution_notes"`
	ResolvedByAdminID  *uuid.UUID     `gorm:"type:uuid"                           json:"resolved_by_admin_id"`
	ResolvedAt         *time.Time     `                                           json:"resolved_at"`
	CreatedAt          time.Time      `                                           json:"created_at"`
	UpdatedAt          time.Time      `                                           json:"updated_at"`

	Order *Order `gorm:"foreignKey:OrderID" json:"-"`
}

// BeforeCreate assigns UUID v7 when ID is zero.
func (d *Dispute) BeforeCreate(tx *gorm.DB) error {
	if d.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	d.ID = id
	return nil
}
