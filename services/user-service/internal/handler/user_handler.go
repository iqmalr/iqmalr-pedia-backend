package handler

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/user-service/pkg/jwt"
)

type UserHandler struct {
	svc       *service.UserService
	jwtSecret []byte
}

func NewUserHandler(svc *service.UserService, jwtSecret string) *UserHandler {
	return &UserHandler{svc: svc, jwtSecret: []byte(jwtSecret)}
}

// InternalGetUserByEmail godoc
// Internal lookup by email for vendor-service (no JWT; optional X-Internal-Secret).
// @Router /internal/users/email/{email} [get]
func (h *UserHandler) InternalGetUserByEmail(c *gin.Context) {
	raw := c.Param("email")
	email, err := url.PathUnescape(raw)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid email parameter")
		return
	}
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Email is required")
		return
	}
	p, err := h.svc.GetByEmail(c.Request.Context(), email)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "User not registered")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	em := ""
	if p.Email != nil {
		em = strings.TrimSpace(*p.Email)
	}
	SuccessResponse(c, http.StatusOK, "User found", gin.H{
		"id":    p.ID,
		"email": em,
	})
}

func (h *UserHandler) userIDFromBearer(c *gin.Context) (uuid.UUID, bool) {
	auth := c.GetHeader("Authorization")
	if auth == "" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return uuid.Nil, false
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid authorization header")
		return uuid.Nil, false
	}
	sub, err := jwt.ValidateAccessToken(parts[1], h.jwtSecret)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "TOKEN_EXPIRED", "Invalid or expired token")
		return uuid.Nil, false
	}
	id, err := uuid.Parse(sub)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return uuid.Nil, false
	}
	return id, true
}

// GetMe godoc
// @Summary      Ambil profil sendiri
// @Description  Mengambil profil pengguna yang sedang login berdasarkan Bearer token
// @Tags         Users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.GetProfileSuccessResponse  "Profil berhasil diambil"
// @Failure      401  {object}  dto.SwaggerErrorResponse       "Tidak terautentikasi"
// @Failure      404  {object}  dto.SwaggerErrorResponse       "Profil tidak ditemukan"
// @Failure      500  {object}  dto.SwaggerErrorResponse       "Error server"
// @Router       /users/me [get]
func (h *UserHandler) GetMe(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	profile, err := h.svc.GetMe(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Profile not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Profile retrieved successfully", profile)
}

// GetByID godoc
// @Summary      Ambil profil pengguna berdasarkan ID
// @Description  Mengambil profil pengguna berdasarkan UUID. Memerlukan autentikasi.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string                         true  "User ID (UUID)"
// @Success      200  {object}  dto.GetProfileSuccessResponse  "Profil berhasil diambil"
// @Failure      400  {object}  dto.SwaggerErrorResponse       "ID tidak valid"
// @Failure      401  {object}  dto.SwaggerErrorResponse       "Tidak terautentikasi"
// @Failure      404  {object}  dto.SwaggerErrorResponse       "Profil tidak ditemukan"
// @Failure      500  {object}  dto.SwaggerErrorResponse       "Error server"
// @Router       /users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	if _, ok := h.userIDFromBearer(c); !ok {
		return
	}
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid user ID")
		return
	}
	profile, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Profile not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Profile retrieved successfully", profile)
}

// PutByID godoc
// @Summary      Update profil pengguna berdasarkan ID
// @Description  Memperbarui profil pengguna. Pengguna hanya dapat mengupdate profil miliknya sendiri.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                         true  "User ID (UUID)"
// @Param        request  body      dto.UpdateProfileRequest       true  "Data profil yang diupdate"
// @Success      200      {object}  dto.GetProfileSuccessResponse  "Profil berhasil diupdate"
// @Failure      400      {object}  dto.SwaggerErrorResponse       "ID tidak valid atau validasi gagal"
// @Failure      401      {object}  dto.SwaggerErrorResponse       "Tidak terautentikasi"
// @Failure      403      {object}  dto.SwaggerErrorResponse       "Tidak diizinkan mengupdate profil orang lain"
// @Failure      500      {object}  dto.SwaggerErrorResponse       "Error server"
// @Router       /users/{id} [put]
func (h *UserHandler) PutByID(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid user ID")
		return
	}
	if id != userID {
		ErrorResponse(c, http.StatusForbidden, "FORBIDDEN", "You can only update your own profile")
		return
	}
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	profile, err := h.svc.Update(c.Request.Context(), id, req.FullName, req.AvatarURL, req.Email)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Profile updated successfully", profile)
}

// PutMe godoc
// @Summary      Update profil sendiri
// @Description  Memperbarui profil pengguna yang sedang login
// @Tags         Users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      dto.UpdateProfileRequest       true  "Data profil yang diupdate"
// @Success      200      {object}  dto.GetProfileSuccessResponse  "Profil berhasil diupdate"
// @Failure      400      {object}  dto.SwaggerErrorResponse       "Validasi gagal"
// @Failure      401      {object}  dto.SwaggerErrorResponse       "Tidak terautentikasi"
// @Failure      500      {object}  dto.SwaggerErrorResponse       "Error server"
// @Router       /users/me [put]
func (h *UserHandler) PutMe(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	profile, err := h.svc.Update(c.Request.Context(), userID, req.FullName, req.AvatarURL, req.Email)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Profile updated successfully", profile)
}

func validAddressType(t string) bool {
	return t == "shipping" || t == "billing" || t == "both"
}

// ListAddresses godoc
// @Summary      List semua alamat
// @Description  Mengambil semua alamat milik pengguna yang sedang login
// @Tags         Addresses
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.ListAddressSuccessResponse  "Daftar alamat berhasil diambil"
// @Failure      401  {object}  dto.SwaggerErrorResponse        "Tidak terautentikasi"
// @Failure      500  {object}  dto.SwaggerErrorResponse        "Error server"
// @Router       /users/me/addresses [get]
func (h *UserHandler) ListAddresses(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	addrs, err := h.svc.ListAddresses(c.Request.Context(), userID)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if addrs == nil {
		addrs = []*domain.Address{}
	}
	SuccessResponse(c, http.StatusOK, "Addresses retrieved successfully", gin.H{"addresses": addrs, "total": len(addrs)})
}

// CreateAddress godoc
// @Summary      Buat alamat baru
// @Description  Membuat alamat pengiriman/penagihan baru untuk pengguna yang sedang login
// @Tags         Addresses
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      dto.CreateAddressRequest        true  "Data alamat baru"
// @Success      201      {object}  dto.CreateAddressSuccessResponse "Alamat berhasil dibuat"
// @Failure      400      {object}  dto.SwaggerErrorResponse         "Validasi gagal"
// @Failure      401      {object}  dto.SwaggerErrorResponse         "Tidak terautentikasi"
// @Failure      500      {object}  dto.SwaggerErrorResponse         "Error server"
// @Router       /users/me/addresses [post]
func (h *UserHandler) CreateAddress(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	var req dto.CreateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	if req.AddressType != "" && !validAddressType(req.AddressType) {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "address_type must be shipping, billing, or both")
		return
	}
	addr := &domain.Address{
		Label:         req.Label,
		RecipientName: req.RecipientName,
		Phone:         req.Phone,
		AddressLine1:  req.AddressLine1,
		AddressLine2:  req.AddressLine2,
		City:          req.City,
		State:         req.State,
		PostalCode:    req.PostalCode,
		Country:       req.Country,
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		IsDefault:     req.IsDefault,
		AddressType:   req.AddressType,
	}
	if addr.Country == "" {
		addr.Country = "Indonesia"
	}
	if addr.AddressType == "" {
		addr.AddressType = "shipping"
	}
	created, err := h.svc.CreateAddress(c.Request.Context(), userID, addr)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusCreated, "Address created successfully", created)
}

// GetAddress godoc
// @Summary      Ambil alamat berdasarkan ID
// @Description  Mengambil detail satu alamat milik pengguna yang sedang login
// @Tags         Addresses
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string                         true  "Address ID (UUID)"
// @Success      200  {object}  dto.GetAddressSuccessResponse  "Alamat berhasil diambil"
// @Failure      400  {object}  dto.SwaggerErrorResponse       "ID tidak valid"
// @Failure      401  {object}  dto.SwaggerErrorResponse       "Tidak terautentikasi"
// @Failure      404  {object}  dto.SwaggerErrorResponse       "Alamat tidak ditemukan"
// @Failure      500  {object}  dto.SwaggerErrorResponse       "Error server"
// @Router       /users/me/addresses/{id} [get]
func (h *UserHandler) GetAddress(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid address ID")
		return
	}
	addr, err := h.svc.GetAddress(c.Request.Context(), id, userID)
	if err != nil {
		if errors.Is(err, service.ErrAddressNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Address not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Address retrieved successfully", addr)
}

// UpdateAddress godoc
// @Summary      Update alamat
// @Description  Memperbarui alamat milik pengguna yang sedang login berdasarkan ID
// @Tags         Addresses
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                         true  "Address ID (UUID)"
// @Param        request  body      dto.UpdateAddressRequest       true  "Data alamat yang diupdate"
// @Success      200      {object}  dto.GetAddressSuccessResponse  "Alamat berhasil diupdate"
// @Failure      400      {object}  dto.SwaggerErrorResponse       "ID tidak valid atau validasi gagal"
// @Failure      401      {object}  dto.SwaggerErrorResponse       "Tidak terautentikasi"
// @Failure      404      {object}  dto.SwaggerErrorResponse       "Alamat tidak ditemukan"
// @Failure      500      {object}  dto.SwaggerErrorResponse       "Error server"
// @Router       /users/me/addresses/{id} [put]
func (h *UserHandler) UpdateAddress(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid address ID")
		return
	}
	var req dto.UpdateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	if req.AddressType != nil && !validAddressType(*req.AddressType) {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "address_type must be shipping, billing, or both")
		return
	}
	addr, err := h.svc.UpdateAddress(c.Request.Context(), id, userID, &req)
	if err != nil {
		if errors.Is(err, service.ErrAddressNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Address not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Address updated successfully", addr)
}

// DeleteAddress godoc
// @Summary      Hapus alamat
// @Description  Menghapus alamat milik pengguna yang sedang login (soft delete)
// @Tags         Addresses
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "Address ID (UUID)"
// @Success      204  "Alamat berhasil dihapus"
// @Failure      400  {object}  dto.SwaggerErrorResponse  "ID tidak valid"
// @Failure      401  {object}  dto.SwaggerErrorResponse  "Tidak terautentikasi"
// @Failure      404  {object}  dto.SwaggerErrorResponse  "Alamat tidak ditemukan"
// @Failure      500  {object}  dto.SwaggerErrorResponse  "Error server"
// @Router       /users/me/addresses/{id} [delete]
func (h *UserHandler) DeleteAddress(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid address ID")
		return
	}
	err = h.svc.DeleteAddress(c.Request.Context(), id, userID)
	if err != nil {
		if errors.Is(err, service.ErrAddressNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Address not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}

// ChangePassword handles PUT /users/me/password.
// User-service does not store passwords — returns 501 (auth-service handles this).
func (h *UserHandler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	// Password is managed by auth-service (PUT /auth/reset-password or similar).
	// This endpoint exists for API contract compliance; clients should call auth-service directly.
	ErrorResponse(c, http.StatusNotImplemented, "NOT_IMPLEMENTED",
		"Password changes are handled by auth-service. Use POST /api/v1/auth/forgot-password.")
}

// SetDefaultAddress handles PUT /users/me/addresses/:id/default.
func (h *UserHandler) SetDefaultAddress(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	addrID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid address ID")
		return
	}

	if err := h.svc.SetDefaultAddress(c.Request.Context(), addrID, userID); err != nil {
		if errors.Is(err, service.ErrAddressNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Address not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Default address updated", nil)
}

// ListWishlist handles GET /users/me/wishlists.
func (h *UserHandler) ListWishlist(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}

	page := 1
	limit := 20
	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			page = v
		}
	}
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = v
		}
	}

	items, total, err := h.svc.ListWishlist(c.Request.Context(), userID, page, limit)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	SuccessResponse(c, http.StatusOK, "Wishlist retrieved", gin.H{
		"items": items,
		"pagination": gin.H{
			"total":       total,
			"page":        page,
			"limit":       limit,
			"total_pages": totalPages,
		},
	})
}

// AddToWishlist handles POST /users/me/wishlists.
func (h *UserHandler) AddToWishlist(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	var req dto.AddWishlistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	productID, _ := uuid.Parse(req.ProductID)
	var variantID *uuid.UUID
	if req.VariantID != nil {
		v, err := uuid.Parse(*req.VariantID)
		if err == nil {
			variantID = &v
		}
	}

	item, err := h.svc.AddToWishlist(c.Request.Context(), userID, productID, variantID, req.Notes)
	if err != nil {
		if errors.Is(err, service.ErrWishlistDuplicate) {
			ErrorResponse(c, http.StatusConflict, "DUPLICATE", "Product already in wishlist")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusCreated, "Added to wishlist", item)
}

// RemoveFromWishlist handles DELETE /users/me/wishlists/:id.
func (h *UserHandler) RemoveFromWishlist(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid wishlist item ID")
		return
	}

	if err := h.svc.RemoveFromWishlist(c.Request.Context(), id, userID); err != nil {
		if errors.Is(err, service.ErrWishlistNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Wishlist item not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}

// GetPreferences handles GET /users/me/preferences.
func (h *UserHandler) GetPreferences(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}

	pref, err := h.svc.GetPreferences(c.Request.Context(), userID)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Preferences retrieved", pref)
}

// UpdatePreferences handles PUT /users/me/preferences.
func (h *UserHandler) UpdatePreferences(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	var req dto.UpdatePreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	pref, err := h.svc.UpdatePreferences(c.Request.Context(), userID, &req)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Preferences updated", pref)
}
