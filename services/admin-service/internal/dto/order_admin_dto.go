package dto

// -----------------------------------------------------------------------
// Request DTOs
// -----------------------------------------------------------------------

// ListOrdersAdminRequest holds validated query parameters for GET /admin/orders.
type ListOrdersAdminRequest struct {
	Page          int    `form:"page"`
	Limit         int    `form:"limit"`
	Status        string `form:"status"`
	PaymentStatus string `form:"payment_status"`
	VendorID      string `form:"vendor_id"`
	UserID        string `form:"user_id"`
	StartDate     string `form:"start_date"`
	EndDate       string `form:"end_date"`
	Search        string `form:"search"`
	MinAmount     string `form:"min_amount"`
	MaxAmount     string `form:"max_amount"`
}

// UpdateOrderStatusRequest is the body for PUT /admin/orders/:id/status.
type UpdateOrderStatusRequest struct {
	Status         string  `json:"status" binding:"required"`
	Reason         string  `json:"reason" binding:"required"`
	TrackingNumber *string `json:"tracking_number"`
}

// RefundOrderRequest is the body for POST /admin/orders/:id/refund.
type RefundOrderRequest struct {
	Amount string `json:"amount" binding:"required"`
	Reason string `json:"reason" binding:"required"`
}

// -----------------------------------------------------------------------
// Response DTOs — mirrors upstream transaction-service shapes
// -----------------------------------------------------------------------

// OrderAdminPagination mirrors the pagination block from transaction-service admin-list.
type OrderAdminPagination struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
}

// OrderAdminListItem is one row from the admin order list.
// Mirrors the domain.Order JSON output from transaction-service.
type OrderAdminListItem struct {
	ID            string  `json:"id"`
	OrderNumber   string  `json:"order_number"`
	UserID        string  `json:"user_id"`
	Status        string  `json:"status"`
	PaymentStatus string  `json:"payment_status"`
	TotalAmount   string  `json:"total_amount"`
	Currency      string  `json:"currency"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

// OrderAdminListResult holds the list and pagination for the admin order list.
type OrderAdminListResult struct {
	Data       []OrderAdminListItem `json:"data"`
	Pagination OrderAdminPagination `json:"pagination"`
}

// OrderAdminDetail is the full order detail including items and status history.
// We pass through the raw upstream response as interface{} to avoid tight coupling.
type OrderAdminDetail = interface{}

// OrderRefundResult holds the Stripe refund outcome.
type OrderRefundResult struct {
	Message  string `json:"message"`
	RefundID string `json:"refund_id"`
	Status   string `json:"status"`
}
