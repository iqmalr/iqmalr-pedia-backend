package dto

// -----------------------------------------------------------------------
// Request DTOs
// -----------------------------------------------------------------------

// ListProductsRequest holds the validated query parameters for GET /admin/products.
type ListProductsRequest struct {
	Page       int    `form:"page"`
	Limit      int    `form:"limit"`
	Search     string `form:"search"`
	Status     string `form:"status"`
	VendorID   string `form:"vendor_id"`
	CategoryID string `form:"category_id"`
	Sort       string `form:"sort"`
	Order      string `form:"order"`
}

// ListModerationQueueRequest holds query parameters for GET /admin/products/moderation-queue.
type ListModerationQueueRequest struct {
	Page       int    `form:"page"`
	Limit      int    `form:"limit"`
	Status     string `form:"status"`
	VendorID   string `form:"vendor_id"`
	CategoryID string `form:"category_id"`
	From       string `form:"from"`
	To         string `form:"to"`
}

// ModerateProductRequest is the body for POST /admin/products/:id/{approve,reject,request-changes,takedown}.
// Notes are optional for approve/feature; reason is passed as notes for reject/takedown.
type ModerateProductRequest struct {
	Notes string `json:"notes"`
}

// FeatureProductRequest is the body for POST /admin/products/:id/feature.
type FeatureProductRequest struct {
	Featured bool `json:"featured"`
}

// -----------------------------------------------------------------------
// Response DTOs
// -----------------------------------------------------------------------

// ProductModerationPagination mirrors the pagination block from product-service moderation list.
type ProductModerationPagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// ProductListItemDTO is a single row in the admin product list.
type ProductListItemDTO struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Slug             string   `json:"slug"`
	VendorID         string   `json:"vendor_id"`
	CategoryID       *string  `json:"category_id"`
	Price            float64  `json:"price"`
	Status           string   `json:"status"`
	ModerationStatus string   `json:"moderation_status"`
	IsFeatured       bool     `json:"is_featured"`
	IsActive         *bool    `json:"is_active"`
	CreatedAt        string   `json:"created_at"`
}

// ProductListResponse is the payload for GET /admin/products.
type ProductListResponse struct {
	Data       []ProductListItemDTO        `json:"data"`
	Pagination ProductModerationPagination `json:"pagination"`
}

// ProductFullDTO is the full product record from product-service, including moderation fields.
type ProductFullDTO struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Slug                string   `json:"slug"`
	VendorID            string   `json:"vendor_id"`
	CategoryID          *string  `json:"category_id"`
	SKU                 *string  `json:"sku"`
	Description         *string  `json:"description"`
	ShortDesc           *string  `json:"short_desc"`
	Price               float64  `json:"price"`
	ComparePrice        *float64 `json:"compare_price"`
	Currency            string   `json:"currency"`
	StockQuantity       int      `json:"stock_quantity"`
	StockStatus         string   `json:"stock_status"`
	Status              string   `json:"status"`
	ModerationStatus    string   `json:"moderation_status"`
	ModerationNotes     *string  `json:"moderation_notes"`
	ModeratedByAdminID  *string  `json:"moderated_by_admin_id"`
	ModeratedAt         *string  `json:"moderated_at"`
	IsFeatured          bool     `json:"is_featured"`
	IsActive            *bool    `json:"is_active"`
	Brand               *string  `json:"brand"`
	RatingAvg           float64  `json:"rating_avg"`
	TotalReviews        int      `json:"total_reviews"`
	TotalSold           int      `json:"total_sold"`
	CreatedAt           string   `json:"created_at"`
	UpdatedAt           string   `json:"updated_at"`
}
