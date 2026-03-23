package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/pkg/jwt"
)

type VendorHandler struct {
	svc       *service.VendorService
	jwtSecret []byte
}

func NewVendorHandler(svc *service.VendorService, jwtSecret string) *VendorHandler {
	return &VendorHandler{svc: svc, jwtSecret: []byte(jwtSecret)}
}

func (h *VendorHandler) optionalViewerID(c *gin.Context) uuid.UUID {
	auth := c.GetHeader("Authorization")
	if auth == "" {
		return uuid.Nil
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return uuid.Nil
	}
	claims, err := jwt.ValidateAccessToken(parts[1], h.jwtSecret)
	if err != nil {
		return uuid.Nil
	}
	id, err := jwt.SubjectUUID(claims)
	if err != nil {
		return uuid.Nil
	}
	return id
}

func (h *VendorHandler) requireVendor(c *gin.Context) (uuid.UUID, bool) {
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
	claims, err := jwt.ValidateAccessToken(parts[1], h.jwtSecret)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "TOKEN_EXPIRED", "Invalid or expired token")
		return uuid.Nil, false
	}
	if claims.Role != "vendor" {
		ErrorResponse(c, http.StatusForbidden, "FORBIDDEN", "Vendor role required")
		return uuid.Nil, false
	}
	id, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return uuid.Nil, false
	}
	return id, true
}

func (h *VendorHandler) ListVendors(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := strings.TrimSpace(c.Query("search"))
	status := strings.TrimSpace(c.Query("status"))
	sort := strings.TrimSpace(c.Query("sort"))
	order := strings.TrimSpace(c.DefaultQuery("order", "desc"))

	data, err := h.svc.List(c.Request.Context(), page, limit, search, status, sort, order)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Vendors retrieved successfully", data)
}

func (h *VendorHandler) GetVendorBySlug(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	if slug == "" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Slug is required")
		return
	}
	viewer := h.optionalViewerID(c)
	detail, err := h.svc.GetBySlug(c.Request.Context(), slug, viewer)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			ErrorResponse(c, http.StatusNotFound, "VENDOR_NOT_FOUND", "Vendor not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Vendor retrieved successfully", detail)
}

func (h *VendorHandler) GetVendorByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	viewer := h.optionalViewerID(c)
	detail, err := h.svc.GetByID(c.Request.Context(), id, viewer)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			ErrorResponse(c, http.StatusNotFound, "VENDOR_NOT_FOUND", "Vendor not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Vendor retrieved successfully", detail)
}

func (h *VendorHandler) CreateVendor(c *gin.Context) {
	ownerID, ok := h.requireVendor(c)
	if !ok {
		return
	}
	var req dto.CreateVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	data, err := h.svc.Create(c.Request.Context(), ownerID, &req)
	if err != nil {
		if errors.Is(err, service.ErrAlreadyVendor) {
			ErrorResponse(c, http.StatusConflict, "ALREADY_VENDOR", "User already has a store")
			return
		}
		if errors.Is(err, service.ErrSlugTaken) {
			ErrorResponse(c, http.StatusConflict, "STORE_NAME_EXISTS", "Store name or slug already taken")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusCreated, "Vendor store created successfully. Awaiting approval.", data)
}
