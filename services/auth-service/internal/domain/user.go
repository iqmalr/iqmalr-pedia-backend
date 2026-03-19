package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRole string

const (
	RoleCustomer UserRole = "customer"
	RoleVendor   UserRole = "vendor"
	RoleAdmin    UserRole = "admin"
)

type User struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Email        string         `gorm:"not null" json:"email"`
	PasswordHash string         `gorm:"column:password;not null" json:"-"`
	Role         UserRole       `gorm:"type:user_role;not null;default:customer" json:"role"`
	IsVerified   bool           `gorm:"not null;default:false" json:"is_verified"`
	IsActive     bool           `gorm:"not null;default:true" json:"is_active"`
	FullName     *string        `json:"full_name"`
	GoogleID     *string        `gorm:"column:google_id" json:"-"` // OAuth Google sub
	LastLoginAt  *time.Time     `json:"last_login_at"`
	LoginCount   int            `gorm:"not null;default:0" json:"login_count"`
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func NewUser(email string, passwordHash string, role UserRole) *User {
	now := time.Now()
	return &User{
		ID:           uuid.Must(uuid.NewV7()),
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		IsVerified:   false,
		IsActive:     true,
		LoginCount:   0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

type RefreshToken struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	TokenHash     string     `gorm:"not null;uniqueIndex" json:"-"`
	DeviceName    *string    `json:"device_name"`
	DeviceType    *string    `json:"device_type"`
	IPAddress     *string    `json:"ip_address"`
	UserAgent     *string    `gorm:"type:text" json:"user_agent"`
	ExpiresAt     time.Time  `gorm:"not null" json:"expires_at"`
	IsRevoked     bool       `gorm:"not null;default:false" json:"is_revoked"`
	RevokedAt     *time.Time `json:"revoked_at"`
	RevokedReason *string    `gorm:"size:100" json:"revoked_reason"`
	CreatedAt     time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

func NewRefreshToken(userID uuid.UUID, tokenHash string, expiresAt time.Time) *RefreshToken {
	return &RefreshToken{
		ID:        uuid.Must(uuid.NewV7()),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		IsRevoked: false,
		CreatedAt: time.Now(),
	}
}
