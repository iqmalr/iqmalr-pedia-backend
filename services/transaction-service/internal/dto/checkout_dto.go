package dto

// CreateCheckoutSessionRequest starts checkout for a cart.
type CreateCheckoutSessionRequest struct {
	CartID string `json:"cart_id" binding:"required,uuid"`
}

// SetShippingAddressRequest binds PUT .../address.
type SetShippingAddressRequest struct {
	RecipientName string   `json:"recipient_name" binding:"required"`
	Phone         string   `json:"phone" binding:"required"`
	AddressLine1  string   `json:"address_line1" binding:"required"`
	AddressLine2  *string  `json:"address_line2"`
	City          string   `json:"city" binding:"required"`
	CityID        string   `json:"city_id"`
	State         string   `json:"state" binding:"required"`
	PostalCode    string   `json:"postal_code" binding:"required"`
	Country       string   `json:"country" binding:"required"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
}

// SetShippingMethodRequest binds PUT .../shipping.
type SetShippingMethodRequest struct {
	MethodID string  `json:"method_id" binding:"required"`
	Cost     float64 `json:"cost" binding:"required"`
}

// ApplyPromoRequest binds POST .../apply-promo.
type ApplyPromoRequest struct {
	Code string `json:"code" binding:"required"`
}

// ProcessCheckoutPaymentRequest binds POST .../pay.
type ProcessCheckoutPaymentRequest struct {
	PaymentMethod  string `json:"payment_method" binding:"required"`
	PaymentGateway string `json:"payment_gateway" binding:"required"`
}

// CheckoutSessionResponse is returned for checkout session reads.
type CheckoutSessionResponse struct {
	ID              string      `json:"id"`
	CartSnapshot    interface{} `json:"cart_snapshot"`
	ShippingAddress interface{} `json:"shipping_address"`
	ShippingMethod  *string     `json:"shipping_method"`
	ShippingCost    float64     `json:"shipping_cost"`
	PromoCode       *string     `json:"promo_code"`
	DiscountAmount  float64     `json:"discount_amount"`
	Subtotal        float64     `json:"subtotal"`
	GrandTotal      float64     `json:"grand_total"`
	Status          string      `json:"status"`
	ExpiresAt       string      `json:"expires_at"`
}

// ShippingOption is a selectable courier option (from shipping client).
type ShippingOption struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Carrier       string  `json:"carrier"`
	EstimatedDays string  `json:"estimated_days"`
	Cost          float64 `json:"cost"`
}

// CartSnapshotPayload is stored in checkout_sessions.cart_snapshot JSON.
type CartSnapshotPayload struct {
	Items    []CartItemSnapshot `json:"items"`
	Currency string             `json:"currency"`
}

// CartItemSnapshot mirrors cart line fields needed to rebuild order lines.
type CartItemSnapshot struct {
	ProductID     string   `json:"product_id"`
	VariantID     *string  `json:"variant_id"`
	VendorID      string   `json:"vendor_id"`
	ProductName   string   `json:"product_name"`
	ProductSlug   *string  `json:"product_slug"`
	VariantName   *string  `json:"variant_name"`
	ProductImage  *string  `json:"product_image"`
	Quantity      int      `json:"quantity"`
	Price         string   `json:"price"`
	DiscountPrice *string  `json:"discount_price"`
	Subtotal      string   `json:"subtotal"`
	Weight        *string  `json:"weight"`
	IsDigital     bool     `json:"is_digital"`
}
