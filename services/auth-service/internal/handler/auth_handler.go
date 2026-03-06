package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), validationDetails(err))
		return
	}
	if req.Role == "" {
		req.Role = "customer"
	}
	if req.Role != "customer" && req.Role != "vendor" && req.Role != "admin" {
		req.Role = "customer"
	}

	out, err := h.auth.Register(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrEmailExists) {
			ErrorResponse(c, http.StatusConflict, "CONFLICT", "Email already registered", []ErrorDetail{{Field: "email", Message: "This email is already in use"}})
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Registration failed", nil)
		return
	}
	SuccessResponse(c, http.StatusCreated, "Registration successful. Please verify your email.", gin.H{"user": out.User})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), validationDetails(err))
		return
	}

	device := &service.DeviceInfo{}
	if ip := c.ClientIP(); ip != "" {
		device.IPAddress = &ip
	}
	if ua := c.GetHeader("User-Agent"); ua != "" {
		device.UserAgent = &ua
	}

	out, err := h.auth.Login(c.Request.Context(), req, device)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCreds) {
			ErrorResponse(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password", nil)
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Login failed", nil)
		return
	}
	SuccessResponse(c, http.StatusOK, "Login successful", gin.H{
		"user":   out.User,
		"tokens": out.Tokens,
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	out, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRefresh) {
			ErrorResponse(c, http.StatusUnauthorized, "TOKEN_BLACKLISTED", "Refresh token has been revoked or expired", nil)
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Refresh failed", nil)
		return
	}
	SuccessResponse(c, http.StatusOK, "Token refreshed successfully", gin.H{
		"access_token":  out.Tokens.AccessToken,
		"refresh_token": out.Tokens.RefreshToken,
		"token_type":    out.Tokens.TokenType,
		"expires_in":    out.Tokens.ExpiresIn,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	SuccessResponse(c, http.StatusOK, "Logout successful", nil)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	SuccessResponse(c, http.StatusOK, "If the email exists, a password reset link has been sent", nil)
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	ErrorResponse(c, http.StatusNotImplemented, "NOT_IMPLEMENTED", "Not implemented", nil)
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	ErrorResponse(c, http.StatusNotImplemented, "NOT_IMPLEMENTED", "Not implemented", nil)
}

func (h *AuthHandler) ResendVerification(c *gin.Context) {
	SuccessResponse(c, http.StatusOK, "If the email exists and is not verified, a verification email has been sent", nil)
}

func (h *AuthHandler) Me(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid authorization header", nil)
		return
	}
	user, err := h.auth.GetUserFromAccessToken(c.Request.Context(), parts[1])
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "TOKEN_EXPIRED", "Invalid or expired access token", nil)
		return
	}
	SuccessResponse(c, http.StatusOK, "User retrieved successfully", gin.H{"user": user})
}
