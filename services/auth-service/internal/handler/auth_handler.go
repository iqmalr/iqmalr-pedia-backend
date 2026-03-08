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

// Register godoc
// @Summary      Registrasi pengguna baru
// @Description  Mendaftarkan pengguna baru dengan email, password, dan nama lengkap
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.RegisterRequest          true  "Data registrasi"
// @Success      201      {object}  dto.RegisterSuccessResponse  "Registrasi berhasil"
// @Failure      400      {object}  dto.SwaggerErrorResponse     "Validasi gagal"
// @Failure      409      {object}  dto.SwaggerErrorResponse     "Email sudah terdaftar"
// @Failure      500      {object}  dto.SwaggerErrorResponse     "Error server"
// @Router       /auth/register [post]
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

// Login godoc
// @Summary      Login pengguna
// @Description  Login dengan email dan password, mendapatkan access token dan refresh token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.LoginRequest          true  "Kredensial login"
// @Success      200      {object}  dto.LoginSuccessResponse  "Login berhasil"
// @Failure      400      {object}  dto.SwaggerErrorResponse  "Validasi gagal"
// @Failure      401      {object}  dto.SwaggerErrorResponse  "Kredensial tidak valid"
// @Failure      500      {object}  dto.SwaggerErrorResponse  "Error server"
// @Router       /auth/login [post]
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

// Refresh godoc
// @Summary      Refresh access token
// @Description  Memperbarui access token menggunakan refresh token (token rotation)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.RefreshRequest           true  "Refresh token"
// @Success      200      {object}  dto.RefreshSuccessResponse   "Token berhasil diperbarui"
// @Failure      400      {object}  dto.SwaggerErrorResponse     "Validasi gagal"
// @Failure      401      {object}  dto.SwaggerErrorResponse     "Refresh token tidak valid atau sudah kedaluwarsa"
// @Failure      500      {object}  dto.SwaggerErrorResponse     "Error server"
// @Router       /auth/refresh [post]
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

// Logout godoc
// @Summary      Logout pengguna
// @Description  Logout dari sesi aktif (stub - akan mencabut refresh token)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.SwaggerSuccessResponse  "Logout berhasil"
// @Failure      401  {object}  dto.SwaggerErrorResponse    "Tidak terautentikasi"
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	SuccessResponse(c, http.StatusOK, "Logout successful", nil)
}

// ForgotPassword godoc
// @Summary      Lupa password
// @Description  Meminta link reset password dikirim ke email (stub)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.ForgotPasswordRequest   false  "Email pengguna"
// @Success      200      {object}  dto.SwaggerSuccessResponse  "Email reset password dikirim jika terdaftar"
// @Router       /auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	SuccessResponse(c, http.StatusOK, "If the email exists, a password reset link has been sent", nil)
}

// ResetPassword godoc
// @Summary      Reset password
// @Description  Reset password menggunakan token yang dikirim ke email (belum diimplementasikan)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Success      501  {object}  dto.SwaggerErrorResponse  "Belum diimplementasikan"
// @Router       /auth/reset-password [post]
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	ErrorResponse(c, http.StatusNotImplemented, "NOT_IMPLEMENTED", "Not implemented", nil)
}

// VerifyEmail godoc
// @Summary      Verifikasi email
// @Description  Verifikasi email menggunakan token verifikasi (belum diimplementasikan)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Success      501  {object}  dto.SwaggerErrorResponse  "Belum diimplementasikan"
// @Router       /auth/verify-email [post]
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	ErrorResponse(c, http.StatusNotImplemented, "NOT_IMPLEMENTED", "Not implemented", nil)
}

// ResendVerification godoc
// @Summary      Kirim ulang email verifikasi
// @Description  Mengirim ulang email verifikasi jika belum terverifikasi (stub)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.ResendVerificationRequest  false  "Email pengguna"
// @Success      200      {object}  dto.SwaggerSuccessResponse     "Email verifikasi dikirim"
// @Router       /auth/resend-verification [post]
func (h *AuthHandler) ResendVerification(c *gin.Context) {
	SuccessResponse(c, http.StatusOK, "If the email exists and is not verified, a verification email has been sent", nil)
}

// Me godoc
// @Summary      Ambil data pengguna saat ini
// @Description  Mengambil data pengguna berdasarkan Bearer token yang diberikan
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.MeSuccessResponse       "Data pengguna berhasil diambil"
// @Failure      401  {object}  dto.SwaggerErrorResponse    "Token tidak valid atau kedaluwarsa"
// @Router       /auth/me [get]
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
