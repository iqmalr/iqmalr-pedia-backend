package dto

// ProcessPaymentRequest initiates payment for an order.
type ProcessPaymentRequest struct {
	OrderID        string `json:"order_id" binding:"required,uuid"`
	PaymentMethod  string `json:"payment_method" binding:"required"`
	PaymentGateway string `json:"payment_gateway" binding:"required"`
}

// PaymentGatewayResponse is a selectable gateway under a method group.
type PaymentGatewayResponse struct {
	Code string  `json:"code"`
	Name string  `json:"name"`
	Logo string  `json:"logo"`
	Fee  float64 `json:"fee"`
}

// PaymentMethodResponse is a payment category with nested gateways.
type PaymentMethodResponse struct {
	Code        string                   `json:"code"`
	Name        string                   `json:"name"`
	Icon        string                   `json:"icon"`
	Description string                   `json:"description"`
	IsActive    bool                     `json:"is_active"`
	Gateways    []PaymentGatewayResponse `json:"gateways"`
}

// PaymentMethodsListResponse is the data envelope for GET /payments/methods.
type PaymentMethodsListResponse struct {
	Methods []PaymentMethodResponse `json:"methods"`
}

// ProcessPaymentResponse is returned after POST /payments/process.
type ProcessPaymentResponse struct {
	ID                  string   `json:"id"`
	OrderID             string   `json:"order_id"`
	OrderNumber         string   `json:"order_number"`
	PaymentMethod       string   `json:"payment_method"`
	PaymentGateway      string   `json:"payment_gateway"`
	Amount              float64  `json:"amount"`
	Status              string   `json:"status"`
	VANumber            *string  `json:"va_number"`
	VABank              *string  `json:"va_bank"`
	ExpiredAt           *string  `json:"expired_at"`
	PaymentInstructions []string `json:"payment_instructions"`
	QRString            *string  `json:"qr_string"`
	WebURL              *string  `json:"web_url"`
	CreatedAt           string   `json:"created_at"`
}

// PaymentStatusResponse is returned from GET /payments/:id.
type PaymentStatusResponse struct {
	ID            string  `json:"id"`
	OrderID       string  `json:"order_id"`
	OrderNumber   string  `json:"order_number"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
	PaymentMethod string  `json:"payment_method"`
	VANumber      *string `json:"va_number"`
	VABank        *string `json:"va_bank"`
	PaidAt        *string `json:"paid_at"`
	TransactionID *string `json:"transaction_id"`
	CreatedAt     string  `json:"created_at"`
}

// UploadPaymentProofRequest documents multipart fields (validated in handler).
type UploadPaymentProofRequest struct {
	Notes *string `json:"notes" form:"notes"`
}

// UploadPaymentProofResponse stub response for proof upload.
type UploadPaymentProofResponse struct {
	PaymentProofURL string `json:"payment_proof_url"`
	UploadedAt      string `json:"uploaded_at"`
}
