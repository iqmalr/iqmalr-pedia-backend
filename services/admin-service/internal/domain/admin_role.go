package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AdminRole defines a named set of permissions granted to admin users.
type AdminRole struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey"                        json:"id"`
	Name        string         `gorm:"not null;uniqueIndex"                         json:"name"`
	Permissions StringSlice    `gorm:"type:jsonb;serializer:json;default:'[]'"       json:"permissions"`
	Description string         `                                                    json:"description"`
	CreatedAt   time.Time      `gorm:"autoCreateTime"                               json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime"                               json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index"                                        json:"-"`
}

func (AdminRole) TableName() string { return "admin_roles" }

// NewAdminRole constructs an AdminRole with a new V7 UUID.
func NewAdminRole(name string, permissions []string, description string) *AdminRole {
	now := time.Now()
	return &AdminRole{
		ID:          uuid.Must(uuid.NewV7()),
		Name:        name,
		Permissions: StringSlice(permissions),
		Description: description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}
