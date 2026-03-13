package dto

import (
	"time"

	"github.com/google/uuid"
)

// SwaggerMeta adalah metadata dalam setiap response
type SwaggerMeta struct {
	RequestID string    `json:"request_id" example:"01926f5e-3a7b-7c2c-a1e2-4b8d9e1f3c2a"`
	Timestamp time.Time `json:"timestamp"`
}

// SwaggerError adalah struktur error dalam response
type SwaggerError struct {
	Code    string `json:"code" example:"VALIDATION_ERROR"`
	Message string `json:"message" example:"Validation failed"`
}

// SwaggerSuccessResponse adalah format response sukses generik
type SwaggerSuccessResponse struct {
	Success bool        `json:"success" example:"true"`
	Message string      `json:"message" example:"Operation successful"`
	Data    interface{} `json:"data"`
	Meta    SwaggerMeta `json:"meta"`
}

// SwaggerErrorResponse adalah format response error
type SwaggerErrorResponse struct {
	Success bool         `json:"success" example:"false"`
	Error   SwaggerError `json:"error"`
	Meta    SwaggerMeta  `json:"meta"`
}

// ProfileResponse adalah data profil pengguna
type ProfileResponse struct {
	ID        uuid.UUID `json:"id" example:"01926f5e-3a7b-7c2c-a1e2-4b8d9e1f3c2a"`
	Email     *string   `json:"email,omitempty" example:"user@example.com"`
	FullName  *string   `json:"full_name,omitempty" example:"Budi Santoso"`
	AvatarURL *string   `json:"avatar_url,omitempty" example:"https://example.com/avatar.jpg"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AddressResponse adalah data alamat pengguna
type AddressResponse struct {
	ID            uuid.UUID `json:"id" example:"01926f5e-3a7b-7c2c-a1e2-4b8d9e1f3c2a"`
	UserID        uuid.UUID `json:"user_id" example:"01926f5e-3a7b-7c2c-a1e2-4b8d9e1f3c2a"`
	Label         *string   `json:"label,omitempty" example:"Rumah"`
	RecipientName string    `json:"recipient_name" example:"Budi Santoso"`
	Phone         string    `json:"phone" example:"081234567890"`
	AddressLine1  string    `json:"address_line1" example:"Jl. Sudirman No. 1"`
	AddressLine2  *string   `json:"address_line2,omitempty" example:"Lantai 5"`
	City          string    `json:"city" example:"Jakarta"`
	State         string    `json:"state" example:"DKI Jakarta"`
	PostalCode    string    `json:"postal_code" example:"10110"`
	Country       string    `json:"country" example:"Indonesia"`
	Latitude      *float64  `json:"latitude,omitempty" example:"-6.2088"`
	Longitude     *float64  `json:"longitude,omitempty" example:"106.8456"`
	IsDefault     bool      `json:"is_default" example:"true"`
	AddressType   string    `json:"address_type" example:"shipping"`
	FullAddress   string    `json:"full_address,omitempty" example:"Jl. Sudirman No. 1, Jakarta, DKI Jakarta, 10110, Indonesia"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// SwaggerAddressList adalah data list alamat
type SwaggerAddressList struct {
	Addresses []AddressResponse `json:"addresses"`
	Total     int               `json:"total" example:"2"`
}

// Profile response wrappers
type GetProfileSuccessResponse struct {
	Success bool            `json:"success" example:"true"`
	Message string          `json:"message" example:"Profile retrieved successfully"`
	Data    ProfileResponse `json:"data"`
	Meta    SwaggerMeta     `json:"meta"`
}

// Address response wrappers
type GetAddressSuccessResponse struct {
	Success bool            `json:"success" example:"true"`
	Message string          `json:"message" example:"Address retrieved successfully"`
	Data    AddressResponse `json:"data"`
	Meta    SwaggerMeta     `json:"meta"`
}

type ListAddressSuccessResponse struct {
	Success bool               `json:"success" example:"true"`
	Message string             `json:"message" example:"Addresses retrieved successfully"`
	Data    SwaggerAddressList `json:"data"`
	Meta    SwaggerMeta        `json:"meta"`
}

type CreateAddressSuccessResponse struct {
	Success bool            `json:"success" example:"true"`
	Message string          `json:"message" example:"Address created successfully"`
	Data    AddressResponse `json:"data"`
	Meta    SwaggerMeta     `json:"meta"`
}
