package dto

type RegisterRequest struct {
	Email           string `json:"email" binding:"required,email,max=255" example:"user@example.com"`
	Password        string `json:"password" binding:"required,min=8,max=128" example:"secretpassword123"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=Password" example:"secretpassword123"`
	FullName        string `json:"full_name" binding:"required,min=3,max=255" example:"Budi Santoso"`
	Role            string `json:"role" example:"customer"`
}

type LoginRequest struct {
	Email      string `json:"email" binding:"required,email" example:"user@example.com"`
	Password   string `json:"password" binding:"required,min=1" example:"secretpassword123"`
	RememberMe bool   `json:"remember_me" example:"false"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email" example:"user@example.com"`
}

type ResendVerificationRequest struct {
	Email string `json:"email" binding:"required,email" example:"user@example.com"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" binding:"required" example:"verification_token_from_email"`
}

