package domain

import (
	"time"

	"github.com/google/uuid"
)

type EmailVerificationToken struct {
	ID           uuid.UUID  `json:"id"`
	UserID       uuid.UUID  `json:"user_id"`
	TokenHash    string     `json:"-"`
	Email        string     `json:"email"`
	ExpiresAt    time.Time  `json:"expires_at"`
	UsedAt       *time.Time `json:"used_at,omitempty"`
	UsedIPAddress *string   `json:"-"`
	CreatedAt    time.Time  `json:"created_at"`
}
