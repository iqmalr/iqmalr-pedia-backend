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

// ShippingZone is one zone in the zones list response.
type ShippingZone struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Provinces         []string `json:"provinces"`
	Couriers          []string `json:"couriers"`
	EstimatedDelivery struct {
		Min  int    `json:"min"`
		Max  int    `json:"max"`
		Unit string `json:"unit"`
	} `json:"estimatedDelivery"`
	IsActive bool `json:"isActive"`
}

// ShippingZonesResponse is the envelope for GET /shipping/zones.
type ShippingZonesResponse struct {
	Zones      []ShippingZone `json:"zones"`
	TotalZones int            `json:"totalZones"`
}

// CourierStat is one courier's stats in the statistics response.
type CourierStat struct {
	Courier         string  `json:"courier"`
	Count           int     `json:"count"`
	Percentage      float64 `json:"percentage"`
	AvgCost         float64 `json:"avgCost"`
	AvgDeliveryTime float64 `json:"avgDeliveryTime"`
}

// ShippingStatisticsResponse is the envelope for GET /shipping/statistics.
type ShippingStatisticsResponse struct {
	Period  string `json:"period"`
	Overview struct {
		TotalShipments     int     `json:"totalShipments"`
		TotalCost          float64 `json:"totalCost"`
		AverageCost        float64 `json:"averageCost"`
		AverageDeliveryTime float64 `json:"averageDeliveryTime"`
	} `json:"overview"`
	ByStatus map[string]int `json:"byStatus"`
	ByCourier []CourierStat `json:"byCourier"`
	DeliveryPerformance struct {
		OnTime     int     `json:"onTime"`
		Late       int     `json:"late"`
		OnTimeRate float64 `json:"onTimeRate"`
	} `json:"deliveryPerformance"`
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
