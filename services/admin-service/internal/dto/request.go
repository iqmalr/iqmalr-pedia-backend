package dto

import "time"

// LoginRequest is the body for POST /api/v1/admin/auth/login.
type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

// AdminInfo is embedded in LoginResponse to give the caller enough context
// to render the admin UI without a separate profile round-trip.
type AdminInfo struct {
	ID          string   `json:"id"`
	Email       string   `json:"email"`
	Name        string   `json:"name"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
}

// LoginResponse is the success payload for POST /api/v1/admin/auth/login.
type LoginResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Admin     AdminInfo `json:"admin"`
}
