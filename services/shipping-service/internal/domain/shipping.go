package domain

import (
	"time"

	"github.com/google/uuid"
)

// ShippingProvider represents a courier company (JNE, SiCepat, J&T, etc.).
type ShippingProvider struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	Code        string    `gorm:"uniqueIndex;not null"`
	Name        string    `gorm:"not null"`
	LogoURL     string
	Description string
	IsActive    bool      `gorm:"not null;default:true"`
	SupportsCOD bool      `gorm:"not null;default:false"`
	CreatedAt   time.Time `gorm:"not null;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"not null;autoUpdateTime"`
}

func (ShippingProvider) TableName() string { return "shipping_providers" }

// ShippingMethod represents a service tier offered by a provider (Reguler, YES, BEST, etc.).
type ShippingMethod struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProviderID       uuid.UUID `gorm:"type:uuid;not null"`
	Code             string    `gorm:"uniqueIndex;not null"`
	Name             string    `gorm:"not null"`
	Description      string
	EstimatedMinDays int     `gorm:"not null;default:1"`
	EstimatedMaxDays int     `gorm:"not null;default:7"`
	BaseWeightKg     float64 `gorm:"type:decimal(10,3);not null;default:1"`
	MaxWeightKg      float64 `gorm:"type:decimal(10,3);not null;default:30"`
	IsActive         bool    `gorm:"not null;default:true"`
	SortOrder        int     `gorm:"not null;default:0"`
	CreatedAt        time.Time
	UpdatedAt        time.Time

	Provider ShippingProvider `gorm:"foreignKey:ProviderID"`
}

func (ShippingMethod) TableName() string { return "shipping_methods" }

// ShippingOption is a calculated result returned to callers — not persisted.
// Kept for backward compatibility with existing transaction-service callers.
type ShippingOption struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Carrier       string  `json:"carrier"`
	EstimatedDays string  `json:"estimated_days"`
	Cost          float64 `json:"cost"`
}

// CourierService represents a single service tier within a courier (e.g. JNE REG).
// Used in both the calculate response and the couriers list response.
type CourierService struct {
	Code              string   `json:"code"`
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Cost              float64  `json:"cost,omitempty"`
	ETD               string   `json:"etd,omitempty"`
	ETDUnit           string   `json:"etdUnit,omitempty"`
	Insurance         float64  `json:"insurance,omitempty"`
	IsAvailable       bool     `json:"isAvailable"`
	UnavailableReason string   `json:"unavailableReason,omitempty"`
	Features          []string `json:"features,omitempty"`
}

// CourierWithServices groups a courier with its service tiers.
// Used in the calculate response (couriers[]) and the couriers list response.
type CourierWithServices struct {
	Code     string           `json:"code"`
	Name     string           `json:"name"`
	Logo     string           `json:"logo,omitempty"`
	Coverage string           `json:"coverage,omitempty"`
	IsActive bool             `json:"isActive"`
	Services []CourierService `json:"services"`
}
