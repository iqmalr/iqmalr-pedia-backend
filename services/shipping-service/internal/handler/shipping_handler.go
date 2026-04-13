package handler

import (
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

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

// --------------------------------------------------------------------------
// Internal helpers
// --------------------------------------------------------------------------

// billedKgFromGrams converts weight in grams to a billing unit (ceil kg, min 1).
func billedKgFromGrams(grams float64) float64 {
	kg := grams / 1000.0
	billed := math.Ceil(kg)
	if billed < 1 {
		billed = 1
	}
	return billed
}

// totalWeightGrams sums up all item weights from the nested items slice.
// Returns 0 if the slice is empty so the caller can fall back to the flat field.
func totalWeightGrams(items []dto.PackageItem) float64 {
	var total float64
	for _, it := range items {
		total += float64(it.Weight)
	}
	return total
}

// effectiveWeightGrams resolves the weight to use from whichever request shape
// was provided.
func effectiveWeightGrams(req *dto.CalculateShippingRequest) float64 {
	if len(req.Items) > 0 {
		w := totalWeightGrams(req.Items)
		if w > 0 {
			return w
		}
	}
	return req.WeightGrams
}

// mockFlatOptions builds the legacy flat shipping options adjusted by weight.
// Cost formula: base_cost + (billedKg-1) * per_kg_rate.
func mockFlatOptions(weightGrams float64) []domain.ShippingOption {
	billed := billedKgFromGrams(weightGrams)
	return []domain.ShippingOption{
		{
			ID:            "jne-reg",
			Name:          "JNE Reguler",
			Carrier:       "JNE",
			EstimatedDays: "3-5",
			Cost:          15000 + (billed-1)*5000,
		},
		{
			ID:            "jne-yes",
			Name:          "JNE YES",
			Carrier:       "JNE",
			EstimatedDays: "1-2",
			Cost:          35000 + (billed-1)*8000,
		},
		{
			ID:            "sicepat-best",
			Name:          "SiCepat BEST",
			Carrier:       "SiCepat",
			EstimatedDays: "2-4",
			Cost:          18000 + (billed-1)*5000,
		},
	}
}

// mockCouriers returns the contract-aligned nested couriers[] with mocked
// cost values derived from the request weight.
func mockCouriers(weightGrams float64) []domain.CourierWithServices {
	billed := billedKgFromGrams(weightGrams)
	const insurance = 7500.0

	return []domain.CourierWithServices{
		{
			Code:     "jne",
			Name:     "JNE",
			IsActive: true,
			Services: []domain.CourierService{
				{
					Code:        "REG",
					Name:        "JNE Regular",
					Description: "Pengiriman reguler 3-5 hari",
					Cost:        15000 + (billed-1)*5000,
					ETD:         "3-5",
					ETDUnit:     "days",
					Insurance:   insurance,
					IsAvailable: true,
				},
				{
					Code:        "YES",
					Name:        "JNE YES",
					Description: "Yakin Esok Sampai",
					Cost:        35000 + (billed-1)*8000,
					ETD:         "1",
					ETDUnit:     "days",
					Insurance:   insurance,
					IsAvailable: true,
				},
				{
					Code:        "OKE",
					Name:        "JNE OKE",
					Description: "Ekonomi 5-7 hari",
					Cost:        12000 + (billed-1)*4000,
					ETD:         "5-7",
					ETDUnit:     "days",
					Insurance:   insurance,
					IsAvailable: true,
				},
			},
		},
		{
			Code:     "sicepat",
			Name:     "SiCepat",
			IsActive: true,
			Services: []domain.CourierService{
				{
					Code:        "REG",
					Name:        "SiCepat Regular",
					Description: "Pengiriman reguler 2-3 hari",
					Cost:        18000 + (billed-1)*5000,
					ETD:         "2-3",
					ETDUnit:     "days",
					Insurance:   insurance,
					IsAvailable: true,
				},
				{
					Code:        "BEST",
					Name:        "SiCepat BEST",
					Description: "Besok Sampai",
					Cost:        30000 + (billed-1)*7000,
					ETD:         "1",
					ETDUnit:     "days",
					Insurance:   insurance,
					IsAvailable: true,
				},
			},
		},
	}
}

// --------------------------------------------------------------------------
// Handlers
// --------------------------------------------------------------------------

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

	weightGrams := effectiveWeightGrams(&req)
	if weightGrams <= 0 {
		h.log.Warn("calculate shipping: weight is zero or negative")
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "total item weight must be greater than 0")
		return
	}

	// Build both response shapes.
	flatOptions := mockFlatOptions(weightGrams)
	nestedCouriers := mockCouriers(weightGrams)

	resp := dto.CalculateShippingResponse{
		Options:      flatOptions,
		Couriers:     nestedCouriers,
		CalculatedAt: time.Now().UTC(),
		ExpiresAt:    time.Now().UTC().Add(time.Hour),
	}

	// Populate origin/destination info when the nested request shape was used.
	if usingNested {
		resp.Origin = &dto.CalculateAddressInfo{
			CityID:   req.Origin.CityID,
			CityName: req.Origin.CityID, // placeholder — real lookup deferred to courier API integration
			Province: req.Origin.District,
		}
		if req.Destination != nil {
			resp.Destination = &dto.CalculateAddressInfo{
				CityID:   req.Destination.CityID,
				CityName: req.Destination.CityID,
				Province: req.Destination.District,
			}
		}
	}

	logFields := []zap.Field{
		zap.Float64("weight_grams", weightGrams),
		zap.Int("options_count", len(flatOptions)),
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
// services[] joined from the shipping_methods table.  For backward
// compatibility, the response envelope still uses the same SuccessResponse
// wrapper but now contains a CourierListResponse instead of a flat slice.
func (h *ShippingHandler) ListCouriers(c *gin.Context) {
	// Fetch active providers with their methods preloaded.
	var providers []domain.ShippingProvider
	if err := h.db.Where("is_active = ?", true).Order("name ASC").Find(&providers).Error; err != nil {
		h.log.Error("list couriers: db error fetching providers", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "DB_ERROR", "failed to retrieve couriers")
		return
	}

	if len(providers) == 0 {
		SuccessResponse(c, http.StatusOK, "0 couriers available", dto.CourierListResponse{
			Couriers: []domain.CourierWithServices{},
		})
		return
	}

	// Collect provider IDs then fetch all active methods in one query.
	providerIDs := make([]interface{}, len(providers))
	for i, p := range providers {
		providerIDs[i] = p.ID
	}

	var methods []domain.ShippingMethod
	if err := h.db.
		Where("provider_id IN ? AND is_active = ?", providerIDs, true).
		Order("provider_id ASC, sort_order ASC, name ASC").
		Find(&methods).Error; err != nil {
		h.log.Error("list couriers: db error fetching methods", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "DB_ERROR", "failed to retrieve courier services")
		return
	}

	// Index methods by provider ID for O(1) lookup.
	methodsByProvider := make(map[interface{}][]domain.ShippingMethod, len(providers))
	for _, m := range methods {
		methodsByProvider[m.ProviderID] = append(methodsByProvider[m.ProviderID], m)
	}

	// Build the nested couriers list.
	couriers := make([]domain.CourierWithServices, 0, len(providers))
	for _, p := range providers {
		provMethods := methodsByProvider[p.ID]
		services := make([]domain.CourierService, 0, len(provMethods))
		for _, m := range provMethods {
			etd := fmt.Sprintf("%d-%d hari", m.EstimatedMinDays, m.EstimatedMaxDays)
			if m.EstimatedMinDays == m.EstimatedMaxDays {
				etd = fmt.Sprintf("%d hari", m.EstimatedMinDays)
			}

			features := inferFeatures(p.Code, m.Code)

			services = append(services, domain.CourierService{
				Code:        m.Code,
				Name:        m.Name,
				Description: m.Description,
				ETD:         etd,
				IsAvailable: m.IsActive,
				Features:    features,
			})
		}

		couriers = append(couriers, domain.CourierWithServices{
			Code:     p.Code,
			Name:     p.Name,
			Logo:     p.LogoURL,
			Coverage: "nationwide",
			IsActive: p.IsActive,
			Services: services,
		})
	}

	SuccessResponse(c, http.StatusOK,
		fmt.Sprintf("%d couriers available", len(couriers)),
		dto.CourierListResponse{Couriers: couriers},
	)
}

// inferFeatures returns a best-effort features slice based on courier code and
// service code.  This is a placeholder until a dedicated features column is
// added to the shipping_methods table.
func inferFeatures(courierCode, serviceCode string) []string {
	features := []string{"tracking"}
	upper := strings.ToUpper(serviceCode)
	// Insurance: most couriers offer it except economy/OKE/SIUNT tiers.
	switch upper {
	case "OKE", "SIUNT":
		// no insurance
	default:
		features = append(features, "insurance")
	}
	// Guaranteed next-day delivery flags.
	switch upper {
	case "YES", "BEST", "SDS":
		features = append(features, "guaranteed")
	}
	_ = courierCode // reserved for future courier-specific logic
	return features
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
