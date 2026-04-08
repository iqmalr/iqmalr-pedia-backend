package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StringSlice is a []string that serializes to/from JSONB in PostgreSQL.
// It implements the sql.Scanner and driver.Valuer interfaces so GORM can
// read and write it without an external datatypes dependency.
type StringSlice []string

func (s StringSlice) Value() (interface{}, error) {
	return json.Marshal(s)
}

func (s *StringSlice) Scan(src interface{}) error {
	var b []byte
	switch v := src.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		*s = StringSlice{}
		return nil
	}
	return json.Unmarshal(b, s)
}

// AdminUser represents an admin panel user.
// This is fully separate from the auth-service user identity.
type AdminUser struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey"          json:"id"`
	Email        string         `gorm:"not null;uniqueIndex"           json:"email"`
	PasswordHash string         `gorm:"column:password_hash;not null"  json:"-"`
	Name         string         `gorm:"not null"                        json:"name"`
	RoleID       uuid.UUID      `gorm:"type:uuid;not null;index"        json:"role_id"`
	IsActive     bool           `gorm:"not null;default:true"           json:"is_active"`
	LastLoginAt  *time.Time     `json:"last_login_at"`
	CreatedAt    time.Time      `gorm:"autoCreateTime"                  json:"created_at"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime"                  json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index"                           json:"-"`

	Role *AdminRole `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

func (AdminUser) TableName() string { return "admin_users" }

// NewAdminUser constructs an AdminUser with a new V7 UUID.
func NewAdminUser(email, passwordHash, name string, roleID uuid.UUID) *AdminUser {
	now := time.Now()
	return &AdminUser{
		ID:           uuid.Must(uuid.NewV7()),
		Email:        email,
		PasswordHash: passwordHash,
		Name:         name,
		RoleID:       roleID,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}
