package dto

// CalculateShippingRequest is the body for POST /api/v1/shipping/calculate
// and POST /internal/shipping/calculate.
type CalculateShippingRequest struct {
	Address     string  `json:"address"      binding:"required"`
	WeightGrams float64 `json:"weight_grams" binding:"required,gt=0"`
	VendorID    string  `json:"vendor_id"    binding:"required"`
}

// ValidateAddressRequest is the body for POST /api/v1/shipping/validate-address.
type ValidateAddressRequest struct {
	Address    string `json:"address"     binding:"required"`
	City       string `json:"city"`
	Province   string `json:"province"`
	PostalCode string `json:"postal_code"`
}
