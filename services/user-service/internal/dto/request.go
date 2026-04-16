package dto

// UpdateProfileRequest for PUT /users/{id} or PUT /users/me
type UpdateProfileRequest struct {
	FullName  *string `json:"full_name" example:"Budi Santoso"`
	AvatarURL *string `json:"avatar_url" example:"https://example.com/avatar.jpg"`
	Email     *string `json:"email" example:"user@example.com"`
}

// CreateAddressRequest for POST /users/me/addresses
type CreateAddressRequest struct {
	Label         *string  `json:"label" example:"Rumah"`
	RecipientName string   `json:"recipient_name" binding:"required,min=3,max=255" example:"Budi Santoso"`
	Phone         string   `json:"phone" binding:"required" example:"081234567890"`
	AddressLine1  string   `json:"address_line1" binding:"required,min=5,max=500" example:"Jl. Sudirman No. 1"`
	AddressLine2  *string  `json:"address_line2" example:"Lantai 5"`
	City          string   `json:"city" binding:"required,min=2,max=100" example:"Jakarta"`
	State         string   `json:"state" binding:"required,min=2,max=100" example:"DKI Jakarta"`
	PostalCode    string   `json:"postal_code" binding:"required,min=3,max=10" example:"10110"`
	Country       string   `json:"country" example:"Indonesia"`
	Latitude      *float64 `json:"latitude" example:"-6.2088"`
	Longitude     *float64 `json:"longitude" example:"106.8456"`
	IsDefault     bool     `json:"is_default" example:"false"`
	AddressType   string   `json:"address_type" example:"shipping"`
}

// ChangePasswordRequest for PUT /users/me/password
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=NewPassword"`
}

// AddWishlistRequest for POST /users/me/wishlists
type AddWishlistRequest struct {
	ProductID string  `json:"product_id" binding:"required,uuid"`
	VariantID *string `json:"variant_id"`
	Notes     *string `json:"notes"`
}

// UpdatePreferencesRequest for PUT /users/me/preferences
type UpdatePreferencesRequest struct {
	NotificationOrder  *bool   `json:"notification_order"`
	NotificationPromo  *bool   `json:"notification_promo"`
	NotificationReview *bool   `json:"notification_review"`
	NotificationPrice  *bool   `json:"notification_price"`
	Language           *string `json:"language"`
	Currency           *string `json:"currency"`
	Theme              *string `json:"theme"`
}

// UpdateAddressRequest for PUT /users/me/addresses/:id
type UpdateAddressRequest struct {
	Label         *string  `json:"label" example:"Kantor"`
	RecipientName *string  `json:"recipient_name" example:"Budi Santoso"`
	Phone         *string  `json:"phone" example:"081234567890"`
	AddressLine1  *string  `json:"address_line1" example:"Jl. Thamrin No. 5"`
	AddressLine2  *string  `json:"address_line2" example:"Lantai 3"`
	City          *string  `json:"city" example:"Jakarta"`
	State         *string  `json:"state" example:"DKI Jakarta"`
	PostalCode    *string  `json:"postal_code" example:"10350"`
	Country       *string  `json:"country" example:"Indonesia"`
	Latitude      *float64 `json:"latitude" example:"-6.1944"`
	Longitude     *float64 `json:"longitude" example:"106.8229"`
	IsDefault     *bool    `json:"is_default" example:"true"`
	AddressType   *string  `json:"address_type" example:"billing"`
}
