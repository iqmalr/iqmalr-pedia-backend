package dto

type CreateVendorRequest struct {
	Name         string `json:"name" binding:"required,min=3,max=255"`
	Description  string `json:"description"`
	ContactEmail string `json:"contact_email" binding:"required,email"`
	ContactPhone string `json:"contact_phone"`
	BusinessType string `json:"business_type" binding:"omitempty,oneof=individual company"`
	TaxID        string `json:"tax_id"`
	AddressLine1 string `json:"address_line1"`
	AddressLine2 string `json:"address_line2"`
	City         string `json:"city"`
	State        string `json:"state"`
	PostalCode   string `json:"postal_code"`
	Country      string `json:"country"`
	Website      string `json:"website"`
	Instagram    string `json:"instagram"`
}
