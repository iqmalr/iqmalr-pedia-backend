package dto

// UpdateProfileRequest for PUT /users/{id} or PUT /users/me
type UpdateProfileRequest struct {
	FullName  *string `json:"full_name"`
	AvatarURL *string `json:"avatar_url"`
	Email     *string `json:"email"`
}

// CreateAddressRequest for POST /users/me/addresses
type CreateAddressRequest struct {
	Label         *string  `json:"label"`
	RecipientName string   `json:"recipient_name" binding:"required,min=3,max=255"`
	Phone         string   `json:"phone" binding:"required"`
	AddressLine1  string   `json:"address_line1" binding:"required,min=5,max=500"`
	AddressLine2  *string  `json:"address_line2"`
	City          string   `json:"city" binding:"required,min=2,max=100"`
	State         string   `json:"state" binding:"required,min=2,max=100"`
	PostalCode    string   `json:"postal_code" binding:"required,min=3,max=10"`
	Country       string   `json:"country"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	IsDefault     bool     `json:"is_default"`
	AddressType   string   `json:"address_type"`
}

// UpdateAddressRequest for PUT /users/me/addresses/:id
type UpdateAddressRequest struct {
	Label         *string  `json:"label"`
	RecipientName *string  `json:"recipient_name"`
	Phone         *string  `json:"phone"`
	AddressLine1  *string  `json:"address_line1"`
	AddressLine2  *string  `json:"address_line2"`
	City          *string  `json:"city"`
	State         *string  `json:"state"`
	PostalCode    *string  `json:"postal_code"`
	Country       *string  `json:"country"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	IsDefault     *bool    `json:"is_default"`
	AddressType   *string  `json:"address_type"`
}
