package domain

import (
	"time"

	"github.com/google/uuid"
)

type VendorUser struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey"`
	VendorID        uuid.UUID  `gorm:"type:uuid;not null;index"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index"`
	Role            string     `gorm:"type:vendor_role;not null"`
	Permissions     []byte     `gorm:"type:jsonb"`
	IsActive        bool       `gorm:"not null;default:true"`
	InvitedBy       *uuid.UUID `gorm:"type:uuid"`
	InvitedAt       *time.Time
	InvitationToken *string    `gorm:"size:255"`
	JoinedAt        *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (VendorUser) TableName() string {
	return "vendor_users"
}
