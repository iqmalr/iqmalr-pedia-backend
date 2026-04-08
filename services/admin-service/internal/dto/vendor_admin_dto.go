package dto

// -----------------------------------------------------------------------
// Request DTOs
// -----------------------------------------------------------------------

// ListVendorsRequest holds the validated query parameters for GET /admin/vendors.
type ListVendorsRequest struct {
	Page               int    `form:"page"`
	Limit              int    `form:"limit"`
	Search             string `form:"search"`
	VerificationStatus string `form:"verification_status"`
	Status             string `form:"status"`
	Sort               string `form:"sort"`
	Order              string `form:"order"`
}

// ApproveVendorRequest is the body for POST /admin/vendors/:id/approve.
// Notes are optional.
type ApproveVendorRequest struct {
	Notes string `json:"notes"`
}

// RejectVendorRequest is the body for POST /admin/vendors/:id/reject.
type RejectVendorRequest struct {
	Reason string `json:"reason" binding:"required,min=3"`
}

// SuspendVendorRequest is the body for POST /admin/vendors/:id/suspend.
type SuspendVendorRequest struct {
	Reason string `json:"reason" binding:"required,min=3"`
}

// UpdateCommissionRequest is the body for PUT /admin/vendors/:id/commission.
type UpdateCommissionRequest struct {
	Rate float64 `json:"rate" binding:"required,gte=0,lte=100"`
}

// -----------------------------------------------------------------------
// Response DTOs
// -----------------------------------------------------------------------

// VendorListItemDTO is a single row in the admin vendor list response.
// product_count and total_sales are enriched by admin-service via batch calls.
type VendorListItemDTO struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Slug               string  `json:"slug"`
	OwnerEmail         string  `json:"owner_email"`
	VerificationStatus string  `json:"verification_status"`
	Status             string  `json:"status"`
	Rating             float64 `json:"rating"`
	ReviewCount        int     `json:"review_count"`
	ProductCount       int64   `json:"product_count"`
	TotalSales         string  `json:"total_sales"`
	CommissionRate     float64 `json:"commission_rate"`
	CreatedAt          string  `json:"created_at"`
	VerifiedAt         *string `json:"verified_at"`
}

// VendorListResponse is the payload for GET /admin/vendors.
type VendorListResponse struct {
	Data       []VendorListItemDTO `json:"data"`
	Pagination PaginationDTO       `json:"pagination"`
}

// VendorFullDTO is a passthrough of the full vendor profile from vendor-service,
// enriched with product_count and total_sales from the respective services.
type VendorFullDTO struct {
	ID                 string      `json:"id"`
	Name               string      `json:"name"`
	Slug               string      `json:"slug"`
	OwnerEmail         string      `json:"owner_email"`
	Description        string      `json:"description"`
	VerificationStatus string      `json:"verification_status"`
	Status             string      `json:"status"`
	Rating             float64     `json:"rating"`
	ReviewCount        int         `json:"review_count"`
	ProductCount       int64       `json:"product_count"`
	TotalSales         string      `json:"total_sales"`
	CommissionRate     float64     `json:"commission_rate"`
	VerificationNotes  *string     `json:"verification_notes"`
	VerifiedAt         *string     `json:"verified_at"`
	VerifiedByAdminID  *string     `json:"verified_by_admin_id"`
	Documents          interface{} `json:"documents"`
	CreatedAt          string      `json:"created_at"`
	UpdatedAt          string      `json:"updated_at"`
}

// VendorDocumentDTO is a placeholder for vendor document objects.
// vendor-service currently returns an empty array for all vendors.
type VendorDocumentDTO struct {
	// TODO(M6): populated when vendor document storage is implemented.
}
