package dto

import "github.com/iqmalr/iqmalr-pedia/shipping-service/internal/domain"

// HealthResponse is used by /health and /ready endpoints.
type HealthResponse struct {
	Status string `json:"status"`
}

// CalculateShippingResponse wraps the list of shipping options.
type CalculateShippingResponse struct {
	Options []domain.ShippingOption `json:"options"`
}

// CourierResponse represents a single courier in the GET /couriers list.
type CourierResponse struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
	SupportsCOD bool   `json:"supports_cod"`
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
