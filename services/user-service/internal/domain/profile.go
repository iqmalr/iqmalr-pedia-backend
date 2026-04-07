package domain

import (
	"time"

	"github.com/google/uuid"
)

// Profile maps to table user_profiles (bukan nama default "profiles").
type Profile struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Email        *string    `json:"email,omitempty"`
	FullName     *string    `json:"full_name,omitempty"`
	AvatarURL    *string    `gorm:"size:500" json:"avatar_url,omitempty"`
	Phone        *string    `gorm:"size:30" json:"phone,omitempty"`
	Role         string     `gorm:"size:50;not null;default:customer" json:"role"`
	Status       string     `gorm:"size:20;not null;default:active" json:"status"`
	BannedAt     *time.Time `json:"banned_at,omitempty"`
	BannedReason *string    `json:"banned_reason,omitempty"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Profile) TableName() string { return "user_profiles" }
