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

// --- Vendor Voucher extension DTOs ---

// ApplyVendorVoucherRequest binds POST .../apply-vendor-voucher.
type ApplyVendorVoucherRequest struct {
	Code string `json:"code" binding:"required"`
}

// AppliedPromo represents a single applied promotion/voucher on a checkout.
type AppliedPromo struct {
	Type               string  `json:"type"`
	Code               string  `json:"code"`
	VendorID           string  `json:"vendor_id"`
	VendorName         string  `json:"vendor_name"`
	DiscountAmount     float64 `json:"discount_amount"`
	ApplicableSubtotal float64 `json:"applicable_subtotal"`
}

// VendorVoucherCheckoutResponse is returned when applying/removing vendor vouchers.
type VendorVoucherCheckoutResponse struct {
	CheckoutID    string         `json:"checkout_id"`
	AppliedPromos []AppliedPromo `json:"applied_promos"`
	PromoCount    int            `json:"promo_count"`
	MaxPromos     int            `json:"max_promos"`
	TotalDiscount float64        `json:"total_discount"`
	GrandTotal    float64        `json:"grand_total"`
}

// AvailableVendorVoucher is a single voucher option for a vendor.
type AvailableVendorVoucher struct {
	ID                string  `json:"id"`
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	Type              string  `json:"type"`
	Value             float64 `json:"value"`
	MaxDiscount       *float64 `json:"max_discount,omitempty"`
	MinOrderValue     float64 `json:"min_order_value"`
	PotentialDiscount float64 `json:"potential_discount"`
	IsApplicable      bool    `json:"is_applicable"`
	EndDate           string  `json:"end_date"`
}

// VendorVoucherGroup groups vouchers by vendor for the available-vouchers endpoint.
type VendorVoucherGroup struct {
	VendorID        string                   `json:"vendor_id"`
	VendorName      string                   `json:"vendor_name"`
	VendorSubtotal  float64                  `json:"vendor_subtotal"`
	Vouchers        []AvailableVendorVoucher `json:"vouchers"`
}

// AvailableVouchersResponse is returned by GET .../available-vouchers.
type AvailableVouchersResponse struct {
	VendorVouchers []VendorVoucherGroup `json:"vendor_vouchers"`
}
