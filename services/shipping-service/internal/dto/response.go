package dto

import (
	"time"

	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/domain"
)

// HealthResponse is used by /health and /ready endpoints.
type HealthResponse struct {
	Status string `json:"status"`
}

// CalculateAddressInfo is the resolved city/province info included in the
// contract-aligned calculate response.
type CalculateAddressInfo struct {
	CityID   string `json:"cityId"`
	CityName string `json:"cityName"`
	Province string `json:"province"`
}

// CalculateShippingResponse is the envelope for POST /shipping/calculate.
// It contains BOTH shapes so that existing callers (transaction-service using
// the flat options[]) keep working while the frontend can adopt couriers[].
type CalculateShippingResponse struct {
	// Legacy flat list — kept for backward compatibility.
	Options []domain.ShippingOption `json:"options"`

	// Contract-aligned nested structure.
	Origin      *CalculateAddressInfo        `json:"origin,omitempty"`
	Destination *CalculateAddressInfo        `json:"destination,omitempty"`
	Couriers    []domain.CourierWithServices `json:"couriers,omitempty"`
	CalculatedAt time.Time                  `json:"calculatedAt,omitempty"`
	ExpiresAt    time.Time                  `json:"expiresAt,omitempty"`
}

// CourierListResponse is the envelope for GET /couriers (endpoint 11).
type CourierListResponse struct {
	Couriers []domain.CourierWithServices `json:"couriers"`
}

// ValidateAddressResponse echoes the address back with a validity flag.
type ValidateAddressResponse struct {
	Valid      bool   `json:"valid"`
	Address    string `json:"address"`
	City       string `json:"city"`
	Province   string `json:"province"`
	PostalCode string `json:"postal_code"`
	Message    string `json:"message"`
}
