package dto

// -----------------------------------------------------------------------
// Request DTOs
// -----------------------------------------------------------------------

// ListDisputesRequest holds validated query parameters for GET /admin/disputes.
type ListDisputesRequest struct {
	Page    int    `form:"page"`
	Limit   int    `form:"limit"`
	OrderID string `form:"order_id"`
	UserID  string `form:"user_id"`
	Status  string `form:"status"`
	From    string `form:"from"`
	To      string `form:"to"`
}

// ResolveDisputeRequest is the body for POST /admin/disputes/:id/resolve.
type ResolveDisputeRequest struct {
	ResolutionNotes string              `json:"resolution_notes" binding:"required"`
	Refund          *DisputeRefundInput `json:"refund"`
}

// DisputeRefundInput is the optional refund block inside ResolveDisputeRequest.
type DisputeRefundInput struct {
	Amount string `json:"amount" binding:"required"`
	Reason string `json:"reason"`
}

// -----------------------------------------------------------------------
// Response DTOs
// -----------------------------------------------------------------------

// DisputeAdminPagination mirrors the pagination block from transaction-service disputes list.
type DisputeAdminPagination struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
}

// DisputeAdminListItem is one row from the admin disputes list.
// Mirrors domain.Dispute JSON output from transaction-service.
type DisputeAdminListItem struct {
	ID                 string  `json:"id"`
	OrderID            string  `json:"order_id"`
	OpenedByUserID     string  `json:"opened_by_user_id"`
	Reason             string  `json:"reason"`
	Status             string  `json:"status"`
	ResolutionNotes    *string `json:"resolution_notes"`
	ResolvedByAdminID  *string `json:"resolved_by_admin_id"`
	ResolvedAt         *string `json:"resolved_at"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

// DisputeAdminListResult holds the list and pagination for the admin disputes list.
type DisputeAdminListResult struct {
	Data       []DisputeAdminListItem `json:"data"`
	Pagination DisputeAdminPagination `json:"pagination"`
}

// DisputeResolveResult holds the dispute resolution outcome.
type DisputeResolveResult struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Refund  interface{} `json:"refund,omitempty"`
}
