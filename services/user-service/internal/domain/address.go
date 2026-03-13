package domain

import (
	"time"

	"github.com/google/uuid"
)

type Address struct {
	ID            uuid.UUID  `json:"id"`
	UserID        uuid.UUID  `json:"user_id"`
	Label         *string    `json:"label,omitempty"`
	RecipientName string     `json:"recipient_name"`
	Phone         string     `json:"phone"`
	AddressLine1  string     `json:"address_line1"`
	AddressLine2  *string    `json:"address_line2,omitempty"`
	City          string     `json:"city"`
	State         string     `json:"state"`
	PostalCode    string     `json:"postal_code"`
	Country       string     `json:"country"`
	Latitude      *float64   `json:"latitude,omitempty"`
	Longitude     *float64   `json:"longitude,omitempty"`
	IsDefault     bool       `json:"is_default"`
	AddressType   string     `json:"address_type"`
	FullAddress   string     `json:"full_address,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// FullAddressString returns a formatted full address string.
func (a *Address) FullAddressString() string {
	s := a.AddressLine1
	if a.AddressLine2 != nil && *a.AddressLine2 != "" {
		s += ", " + *a.AddressLine2
	}
	s += ", " + a.City + ", " + a.State + ", " + a.PostalCode + ", " + a.Country
	return s
}
