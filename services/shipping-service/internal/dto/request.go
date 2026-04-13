package dto

// AddressDetail is the nested address object used by the contract-aligned
// calculate request (origin / destination).
type AddressDetail struct {
	CityID     string `json:"cityId"`
	District   string `json:"district"`
	PostalCode string `json:"postalCode"`
}

// PackageItem is one physical item in the shipment (weight + dimensions).
type PackageItem struct {
	Weight int `json:"weight"` // grams
	Length int `json:"length"` // cm
	Width  int `json:"width"`  // cm
	Height int `json:"height"` // cm
}

// CalculateShippingRequest accepts BOTH shapes:
//
//   - Nested (contract-aligned): origin, destination, items, itemValue
//   - Flat (legacy / transaction-service): address, weight_grams, vendor_id
//
// If Origin.CityID is non-empty the nested shape is used; otherwise the
// handler falls back to the flat fields.  No field is marked binding:"required"
// at the struct level so that either combination validates; the handler enforces
// the "at least one complete shape" rule itself.
type CalculateShippingRequest struct {
	// --- Nested (contract-aligned) fields ---
	Origin      *AddressDetail `json:"origin"`
	Destination *AddressDetail `json:"destination"`
	Items       []PackageItem  `json:"items"`
	ItemValue   int64          `json:"itemValue"`

	// --- Flat (legacy) fields ---
	Address     string  `json:"address"`
	WeightGrams float64 `json:"weight_grams"`
	VendorID    string  `json:"vendor_id"`
}

// ValidateAddressRequest is the body for POST /api/v1/shipping/validate-address.
type ValidateAddressRequest struct {
	Address    string `json:"address"     binding:"required"`
	City       string `json:"city"`
	Province   string `json:"province"`
	PostalCode string `json:"postal_code"`
}
