package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/service"
	"go.uber.org/zap"
)

// ShippingHandler handles all shipping-related HTTP requests.
type ShippingHandler struct {
	svc service.ShippingService
	log *zap.Logger
}

// NewShippingHandler constructs a ShippingHandler.
func NewShippingHandler(svc service.ShippingService, log *zap.Logger) *ShippingHandler {
	return &ShippingHandler{svc: svc, log: log}
}

// CalculateShipping handles POST /api/v1/shipping/calculate.
//
// Accepts BOTH request shapes:
//   - Nested (contract-aligned): origin + destination + items + itemValue
//   - Flat (legacy): address + weight_grams + vendor_id
//
// Always returns BOTH response shapes so existing callers are not broken.
func (h *ShippingHandler) CalculateShipping(c *gin.Context) {
	var req dto.CalculateShippingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("calculate shipping: invalid request", zap.Error(err))
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	// Determine which shape was provided and validate the minimum required fields.
	usingNested := req.Origin != nil && req.Origin.CityID != ""
	usingFlat := req.Address != "" && req.WeightGrams > 0

	if !usingNested && !usingFlat {
		h.log.Warn("calculate shipping: neither nested nor flat fields provided")
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST",
			"provide either (origin+destination+items) or (address+weight_grams+vendor_id)")
		return
	}

	// Resolve effective weight for logging; service does its own resolution.
	var weightGrams float64
	if len(req.Items) > 0 {
		for _, it := range req.Items {
			weightGrams += float64(it.Weight)
		}
	}
	if weightGrams <= 0 {
		weightGrams = req.WeightGrams
	}
	if weightGrams <= 0 {
		h.log.Warn("calculate shipping: weight is zero or negative")
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "total item weight must be greater than 0")
		return
	}

	resp, err := h.svc.CalculateShipping(c.Request.Context(), req)
	if err != nil {
		h.log.Error("calculate shipping: service error", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to calculate shipping")
		return
	}

	logFields := []zap.Field{
		zap.Float64("weight_grams", weightGrams),
		zap.Int("options_count", len(resp.Options)),
		zap.Bool("nested_shape", usingNested),
	}
	if usingFlat {
		logFields = append(logFields,
			zap.String("address", req.Address),
			zap.String("vendor_id", req.VendorID),
		)
	} else {
		logFields = append(logFields,
			zap.String("origin_city_id", req.Origin.CityID),
		)
	}
	h.log.Info("calculate shipping", logFields...)

	SuccessResponse(c, http.StatusOK, "Shipping options calculated", resp)
}

// ListCouriers handles GET /api/v1/couriers.
//
// Returns the contract-aligned nested structure: each courier includes its
// services[] joined from the shipping_methods table.
func (h *ShippingHandler) ListCouriers(c *gin.Context) {
	resp, err := h.svc.ListCouriers(c.Request.Context())
	if err != nil {
		h.log.Error("list couriers: service error", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "DB_ERROR", "failed to retrieve couriers")
		return
	}

	SuccessResponse(c, http.StatusOK,
		fmt.Sprintf("%d couriers available", len(resp.Couriers)),
		resp,
	)
}

// ValidateAddress handles POST /api/v1/shipping/validate-address.
func (h *ShippingHandler) ValidateAddress(c *gin.Context) {
	var req dto.ValidateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("validate address: invalid request", zap.Error(err))
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	resp, err := h.svc.ValidateAddress(c.Request.Context(), req)
	if err != nil {
		h.log.Error("validate address: service error", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to validate address")
		return
	}

	SuccessResponse(c, http.StatusOK, "Address validated", resp)
}

// GetZones handles GET /api/v1/shipping/zones.
func (h *ShippingHandler) GetZones(c *gin.Context) {
	resp, err := h.svc.GetZones(c.Request.Context())
	if err != nil {
		h.log.Error("get zones: service error", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to get shipping zones")
		return
	}
	SuccessResponse(c, http.StatusOK, fmt.Sprintf("%d zones available", resp.TotalZones), resp)
}

// GetStatistics handles GET /api/v1/shipping/statistics.
func (h *ShippingHandler) GetStatistics(c *gin.Context) {
	period := c.Query("period")
	resp, err := h.svc.GetStatistics(c.Request.Context(), period)
	if err != nil {
		h.log.Error("get statistics: service error", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to get shipping statistics")
		return
	}
	SuccessResponse(c, http.StatusOK, "Shipping statistics retrieved", resp)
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
