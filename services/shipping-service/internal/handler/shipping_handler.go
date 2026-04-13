package handler

import (
	"fmt"
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/dto"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ShippingHandler handles all shipping-related HTTP requests.
type ShippingHandler struct {
	db  *gorm.DB
	log *zap.Logger
}

// NewShippingHandler constructs a ShippingHandler.
func NewShippingHandler(db *gorm.DB, log *zap.Logger) *ShippingHandler {
	return &ShippingHandler{db: db, log: log}
}

// calculateOptions builds the hardcoded mock shipping options adjusted by weight.
// Cost formula: base_cost + ceil(weight_kg) * per_kg_rate
func calculateOptions(weightGrams float64) []domain.ShippingOption {
	weightKg := weightGrams / 1000.0
	// Round up to nearest full kg for billing purposes.
	billedKg := math.Ceil(weightKg)
	if billedKg < 1 {
		billedKg = 1
	}

	return []domain.ShippingOption{
		{
			ID:            "jne-reg",
			Name:          "JNE Reguler",
			Carrier:       "JNE",
			EstimatedDays: "3-5",
			Cost:          15000 + (billedKg-1)*5000,
		},
		{
			ID:            "jne-yes",
			Name:          "JNE YES",
			Carrier:       "JNE",
			EstimatedDays: "1-2",
			Cost:          35000 + (billedKg-1)*8000,
		},
		{
			ID:            "sicepat-best",
			Name:          "SiCepat BEST",
			Carrier:       "SiCepat",
			EstimatedDays: "2-4",
			Cost:          18000 + (billedKg-1)*5000,
		},
	}
}

// CalculateShipping handles POST /api/v1/shipping/calculate.
func (h *ShippingHandler) CalculateShipping(c *gin.Context) {
	var req dto.CalculateShippingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("calculate shipping: invalid request", zap.Error(err))
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	options := calculateOptions(req.WeightGrams)

	h.log.Info("calculate shipping",
		zap.String("address", req.Address),
		zap.Float64("weight_grams", req.WeightGrams),
		zap.String("vendor_id", req.VendorID),
		zap.Int("options_count", len(options)),
	)

	SuccessResponse(c, http.StatusOK, "Shipping options calculated", dto.CalculateShippingResponse{
		Options: options,
	})
}

// ListCouriers handles GET /api/v1/couriers.
func (h *ShippingHandler) ListCouriers(c *gin.Context) {
	var providers []domain.ShippingProvider
	if err := h.db.Where("is_active = ?", true).Order("created_at ASC").Find(&providers).Error; err != nil {
		h.log.Error("list couriers: db error", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "DB_ERROR", "failed to retrieve couriers")
		return
	}

	resp := make([]dto.CourierResponse, 0, len(providers))
	for _, p := range providers {
		resp = append(resp, dto.CourierResponse{
			Code:        p.Code,
			Name:        p.Name,
			Description: p.Description,
			IsActive:    p.IsActive,
			SupportsCOD: p.SupportsCOD,
		})
	}

	SuccessResponse(c, http.StatusOK, fmt.Sprintf("%d couriers available", len(resp)), resp)
}

// ValidateAddress handles POST /api/v1/shipping/validate-address.
// Placeholder: echoes the address back as valid without calling any real API.
func (h *ShippingHandler) ValidateAddress(c *gin.Context) {
	var req dto.ValidateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("validate address: invalid request", zap.Error(err))
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	SuccessResponse(c, http.StatusOK, "Address validated", dto.ValidateAddressResponse{
		Valid:      true,
		Address:    req.Address,
		City:       req.City,
		Province:   req.Province,
		PostalCode: req.PostalCode,
		Message:    "Address accepted (placeholder validation)",
	})
}

// InternalCalculateShipping handles POST /internal/shipping/calculate.
// Identical logic to the public endpoint — separated so auth middleware differs.
func (h *ShippingHandler) InternalCalculateShipping(c *gin.Context) {
	h.CalculateShipping(c)
}

// InternalListCouriers handles GET /internal/couriers.
func (h *ShippingHandler) InternalListCouriers(c *gin.Context) {
	h.ListCouriers(c)
}
