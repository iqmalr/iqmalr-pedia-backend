package dto

import (
	"time"

	"github.com/google/uuid"
)

type UserResponse struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	FullName    string     `json:"full_name"`
	Role        string     `json:"role"`
	IsVerified  bool       `json:"is_verified"`
	AvatarURL   *string    `json:"avatar_url,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

type TokensResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

type LoginResponse struct {
	User   UserResponse   `json:"user"`
	Tokens TokensResponse `json:"tokens"`
}

type RegisterResponse struct {
	User UserResponse `json:"user"`
}

// --- Swagger response wrappers ---

type SwaggerMeta struct {
	RequestID string    `json:"request_id" example:"01926f5e-3a7b-7c2c-a1e2-4b8d9e1f3c2a"`
	Timestamp time.Time `json:"timestamp"`
}

type SwaggerErrorDetail struct {
	Field   string `json:"field,omitempty" example:"email"`
	Message string `json:"message" example:"email is required"`
}

type SwaggerError struct {
	Code    string               `json:"code" example:"VALIDATION_ERROR"`
	Message string               `json:"message" example:"Validation failed"`
	Details []SwaggerErrorDetail `json:"details,omitempty"`
}

type SwaggerSuccessResponse struct {
	Success bool        `json:"success" example:"true"`
	Message string      `json:"message" example:"Operation successful"`
	Data    interface{} `json:"data"`
	Meta    SwaggerMeta `json:"meta"`
}

type SwaggerErrorResponse struct {
	Success bool         `json:"success" example:"false"`
	Error   SwaggerError `json:"error"`
	Meta    SwaggerMeta  `json:"meta"`
}

type SwaggerRegisterData struct {
	User UserResponse `json:"user"`
}

type SwaggerLoginData struct {
	User   UserResponse   `json:"user"`
	Tokens TokensResponse `json:"tokens"`
}

type SwaggerRefreshData struct {
	AccessToken  string `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	RefreshToken string `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	TokenType    string `json:"token_type" example:"Bearer"`
	ExpiresIn    int64  `json:"expires_in" example:"900"`
}

type SwaggerMeData struct {
	User UserResponse `json:"user"`
}

// Register response wrappers
type RegisterSuccessResponse struct {
	Success bool                `json:"success" example:"true"`
	Message string              `json:"message" example:"Registration successful. Please verify your email."`
	Data    SwaggerRegisterData `json:"data"`
	Meta    SwaggerMeta         `json:"meta"`
}

// Login response wrappers
type LoginSuccessResponse struct {
	Success bool             `json:"success" example:"true"`
	Message string           `json:"message" example:"Login successful"`
	Data    SwaggerLoginData `json:"data"`
	Meta    SwaggerMeta      `json:"meta"`
}

// Refresh response wrappers
type RefreshSuccessResponse struct {
	Success bool               `json:"success" example:"true"`
	Message string             `json:"message" example:"Token refreshed successfully"`
	Data    SwaggerRefreshData `json:"data"`
	Meta    SwaggerMeta        `json:"meta"`
}

// Me response wrappers
type MeSuccessResponse struct {
	Success bool          `json:"success" example:"true"`
	Message string        `json:"message" example:"User retrieved successfully"`
	Data    SwaggerMeData `json:"data"`
	Meta    SwaggerMeta   `json:"meta"`
}

