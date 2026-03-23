package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Address struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	UserID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	Label         *string        `gorm:"size:100" json:"label,omitempty"`
	RecipientName string         `gorm:"size:255;not null" json:"recipient_name"`
	Phone         string         `gorm:"size:20;not null" json:"phone"`
	AddressLine1  string         `gorm:"size:500;not null" json:"address_line1"`
	AddressLine2  *string        `gorm:"size:500" json:"address_line2,omitempty"`
	City          string         `gorm:"size:100;not null" json:"city"`
	State         string         `gorm:"size:100;not null" json:"state"`
	PostalCode    string         `gorm:"size:10;not null" json:"postal_code"`
	Country       string         `gorm:"size:100;not null;default:Indonesia" json:"country"`
	Latitude      *float64       `gorm:"type:decimal(10,8)" json:"latitude,omitempty"`
	Longitude     *float64       `gorm:"type:decimal(11,8)" json:"longitude,omitempty"`
	IsDefault     bool           `gorm:"not null;default:false" json:"is_default"`
	AddressType   string         `gorm:"size:20;not null;default:shipping" json:"address_type"`
	FullAddress   string         `gorm:"-" json:"full_address,omitempty"`
	CreatedAt     time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Address) TableName() string { return "user_addresses" }

// FullAddressString returns a formatted full address string.
func (a *Address) FullAddressString() string {
	s := a.AddressLine1
	if a.AddressLine2 != nil && *a.AddressLine2 != "" {
		s += ", " + *a.AddressLine2
	}
	s += ", " + a.City + ", " + a.State + ", " + a.PostalCode + ", " + a.Country
	return s
}
