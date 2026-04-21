package domain

import (
	"time"

	"github.com/google/uuid"
)

type EmailVerificationToken struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	TokenHash       string     `gorm:"not null;uniqueIndex" json:"-"`
	Email           string     `gorm:"not null" json:"email"`
	ExpiresAt       time.Time  `gorm:"not null" json:"expires_at"`
	UsedAt          *time.Time `json:"used_at,omitempty"`
	UsedIPAddress   *string    `gorm:"size:45" json:"-"`
	CreatedAt       time.Time  `gorm:"autoCreateTime" json:"created_at"`
}
