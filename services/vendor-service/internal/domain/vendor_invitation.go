package domain

import (
	"time"

	"github.com/google/uuid"
)

type VendorInvitation struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey"`
	VendorID    uuid.UUID  `gorm:"type:uuid;not null;index"`
	InvitedBy   uuid.UUID  `gorm:"type:uuid;not null"`
	Email       string     `gorm:"size:255;not null"`
	UserID      *uuid.UUID `gorm:"type:uuid"`
	Role        string     `gorm:"type:vendor_role;not null;default:staff"`
	Token       string     `gorm:"size:255;not null;uniqueIndex"`
	Status      string     `gorm:"type:invitation_status;not null;default:pending"`
	ExpiresAt   time.Time  `gorm:"not null"`
	RespondedAt *time.Time
	ResponseIP  string     `gorm:"size:45"`
	Permissions []byte     `gorm:"type:jsonb"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (VendorInvitation) TableName() string {
	return "vendor_invitations"
}
