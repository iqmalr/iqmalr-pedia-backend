package dto

// -----------------------------------------------------------------------
// Request DTOs
// -----------------------------------------------------------------------

// ListUsersRequest holds the validated query parameters for GET /admin/users.
type ListUsersRequest struct {
	Page   int    `form:"page"`
	Limit  int    `form:"limit"`
	Search string `form:"search"`
	Role   string `form:"role"`
	Status string `form:"status"`
	Sort   string `form:"sort"`
	Order  string `form:"order"`
}

// BanUserRequest is the body for POST /admin/users/:id/ban.
type BanUserRequest struct {
	Reason string `json:"reason" binding:"required,min=3"`
}

// UpdateUserRequest is the body for PUT /admin/users/:id.
// All fields are optional; at least one must be present (enforced in the handler).
type UpdateUserRequest struct {
	Name  *string `json:"name"`
	Phone *string `json:"phone"`
	// Role must be one of: "buyer", "seller", "admin" when provided.
	Role *string `json:"role"`
}

// -----------------------------------------------------------------------
// Response DTOs
// -----------------------------------------------------------------------

// UserListItemDTO is a single row in the admin user list response.
// order_count is enriched by admin-service via the transaction-service batch call.
type UserListItemDTO struct {
	ID           string  `json:"id"`
	Name         *string `json:"name"`
	Email        *string `json:"email"`
	Role         string  `json:"role"`
	Status       string  `json:"status"`
	RegisteredAt string  `json:"registered_at"`
	LastActiveAt *string `json:"last_active_at"`
	OrderCount   int64   `json:"order_count"`
}

// PaginationDTO is the pagination block returned with list responses.
type PaginationDTO struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// UserListResponse is the payload for GET /admin/users.
type UserListResponse struct {
	Data       []UserListItemDTO `json:"data"`
	Pagination PaginationDTO     `json:"pagination"`
}

// UserFullDTO is a passthrough of the full user profile from user-service.
// The shape mirrors repository.FullUserProfile in user-service exactly.
type UserFullDTO struct {
	ID           string        `json:"id"`
	Name         *string       `json:"name"`
	Email        *string       `json:"email"`
	Phone        *string       `json:"phone"`
	Role         string        `json:"role"`
	Status       string        `json:"status"`
	BannedAt     *string       `json:"banned_at"`
	BannedReason *string       `json:"banned_reason"`
	RegisteredAt string        `json:"registered_at"`
	LastActiveAt *string       `json:"last_active_at"`
	Addresses    []interface{} `json:"addresses"`
	ActivityLog  []interface{} `json:"activity_log"`
}
