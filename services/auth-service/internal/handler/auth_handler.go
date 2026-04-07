package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/auth-service/config"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/oauthstate"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/randtoken"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type AuthHandler struct {
	auth *service.AuthService
	cfg  *config.Config
}

func NewAuthHandler(auth *service.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{auth: auth, cfg: cfg}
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
		if errors.Is(err, service.ErrAccountBanned) {
			ErrorResponse(c, http.StatusForbidden, "ACCOUNT_BANNED", "Your account has been banned. Please contact support.", nil)
			return
		}
		if errors.Is(err, service.ErrStatusUnavailable) {
			ErrorResponse(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Unable to verify account status, please try again.", nil)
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
// @Description  Verifikasi email menggunakan token dari link email
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.VerifyEmailRequest  true  "Token verifikasi"
// @Success      200      {object}  dto.SwaggerSuccessResponse  "Email terverifikasi"
// @Failure      400      {object}  dto.SwaggerErrorResponse    "Token tidak valid"
// @Failure      410      {object}  dto.SwaggerErrorResponse    "Token kedaluwarsa"
// @Router       /auth/verify-email [post]
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	var req dto.VerifyEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), validationDetails(err))
		return
	}
	user, err := h.auth.VerifyEmail(c.Request.Context(), req.Token)
	if err != nil {
		if errors.Is(err, service.ErrInvalidVerifyToken) {
			ErrorResponse(c, http.StatusBadRequest, "INVALID_TOKEN", "Invalid verification token", []ErrorDetail{{Field: "token", Message: "Token is invalid or already used"}})
			return
		}
		if errors.Is(err, service.ErrVerifyTokenExpired) {
			ErrorResponse(c, http.StatusGone, "TOKEN_EXPIRED", "Verification link has expired. Please request a new one.", []ErrorDetail{{Field: "token", Message: "Token has expired"}})
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Verification failed", nil)
		return
	}
	SuccessResponse(c, http.StatusOK, "Email verified successfully", gin.H{"user": user})
}

// ResendVerification godoc
// @Summary      Kirim ulang email verifikasi
// @Description  Mengirim ulang email verifikasi jika email terdaftar dan belum terverifikasi
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.ResendVerificationRequest  true  "Email pengguna"
// @Success      200      {object}  dto.SwaggerSuccessResponse     "Jika email ada dan belum terverifikasi, email verifikasi dikirim"
// @Router       /auth/resend-verification [post]
func (h *AuthHandler) ResendVerification(c *gin.Context) {
	var req dto.ResendVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), validationDetails(err))
		return
	}
	if err := h.auth.ResendVerification(c.Request.Context(), req.Email); err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to resend verification email", nil)
		return
	}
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

// googleUserInfo response dari Google OAuth2 userinfo endpoint
type googleUserInfo struct {
	Sub            string `json:"sub"`
	Email          string `json:"email"`
	EmailVerified  bool   `json:"email_verified"`
	Name           string `json:"name"`
	Picture        string `json:"picture"`
	GivenName      string `json:"given_name"`
	FamilyName     string `json:"family_name"`
}

// GoogleInit godoc
// @Summary      Inisiasi login Google
// @Description  Redirect ke Google OAuth consent screen
// @Tags         Auth
// @Produce      json
// @Success      302  "Redirect ke Google"
// @Failure      502  "Google OAuth tidak dikonfigurasi"
// @Router       /auth/google [get]
func (h *AuthHandler) GoogleInit(c *gin.Context) {
	if h.cfg.Google.ClientID == "" || h.cfg.Google.ClientSecret == "" {
		ErrorResponse(c, http.StatusBadGateway, "OAUTH_NOT_CONFIGURED", "Google OAuth is not configured", nil)
		return
	}
	state, err := randtoken.GenerateHex(16)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to generate state", nil)
		return
	}
	oauthstate.Save(state)
	conf := &oauth2.Config{
		ClientID:     h.cfg.Google.ClientID,
		ClientSecret: h.cfg.Google.ClientSecret,
		RedirectURL:  h.cfg.Google.RedirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint:     google.Endpoint,
	}
	url := conf.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"))
	c.Redirect(http.StatusFound, url)
}

// GoogleCallback godoc
// @Summary      Callback Google OAuth
// @Description  Menangani callback dari Google, tukar code dengan token, buat/link user, redirect ke frontend dengan tokens
// @Tags         Auth
// @Param        code   query  string  true   "Authorization code dari Google"
// @Param        state  query  string  true   "State untuk CSRF"
// @Success      302  "Redirect ke frontend dengan access_token, refresh_token"
// @Failure      400  "Invalid state atau code"
// @Router       /auth/google/callback [get]
func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
	if code == "" || state == "" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Missing code or state", nil)
		return
	}
	if !oauthstate.Consume(state) {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_STATE", "Invalid or expired state token", nil)
		return
	}
	if h.cfg.Google.ClientID == "" || h.cfg.Google.ClientSecret == "" {
		ErrorResponse(c, http.StatusBadGateway, "OAUTH_NOT_CONFIGURED", "Google OAuth is not configured", nil)
		return
	}
	conf := &oauth2.Config{
		ClientID:     h.cfg.Google.ClientID,
		ClientSecret: h.cfg.Google.ClientSecret,
		RedirectURL:  h.cfg.Google.RedirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint:     google.Endpoint,
	}
	tok, err := conf.Exchange(c.Request.Context(), code)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "OAUTH_EXCHANGE_FAILED", "Failed to exchange code for token", nil)
		return
	}
	client := conf.Client(c.Request.Context(), tok)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v3/userinfo")
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get user info", nil)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var info googleUserInfo
	if err := json.Unmarshal(body, &info); err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Invalid user info response", nil)
		return
	}
	if info.Sub == "" || info.Email == "" {
		ErrorResponse(c, http.StatusBadRequest, "OAUTH_INVALID_PROFILE", "Google profile missing sub or email", nil)
		return
	}
	device := &service.DeviceInfo{}
	if ip := c.ClientIP(); ip != "" {
		device.IPAddress = &ip
	}
	if ua := c.GetHeader("User-Agent"); ua != "" {
		device.UserAgent = &ua
	}
	out, err := h.auth.GoogleLoginOrRegister(c.Request.Context(), info.Sub, info.Email, info.Name, info.Picture, device)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Login failed", nil)
		return
	}
	frontendURL := h.cfg.Google.FrontendURL
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}
	q := url.Values{}
	q.Set("access_token", out.Tokens.AccessToken)
	q.Set("refresh_token", out.Tokens.RefreshToken)
	q.Set("expires_in", fmt.Sprintf("%d", out.Tokens.ExpiresIn))
	redirectURL := frontendURL + "?" + q.Encode()
	c.Redirect(http.StatusFound, redirectURL)
}
