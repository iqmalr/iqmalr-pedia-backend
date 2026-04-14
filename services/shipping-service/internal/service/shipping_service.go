package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/repository"
	"go.uber.org/zap"
)

// ShippingService defines the business logic contract for shipping operations.
type ShippingService interface {
	// CalculateShipping computes available shipping options for a given request.
	CalculateShipping(ctx context.Context, req dto.CalculateShippingRequest) (*dto.CalculateShippingResponse, error)

	// ListCouriers returns all active couriers with their service tiers assembled
	// from the shipping_providers and shipping_methods tables.
	ListCouriers(ctx context.Context) (*dto.CourierListResponse, error)

	// ValidateAddress performs address validation (placeholder implementation).
	ValidateAddress(ctx context.Context, req dto.ValidateAddressRequest) (*dto.ValidateAddressResponse, error)
}

type shippingService struct {
	repo repository.ShippingRepository
	log  *zap.Logger
}

// NewShippingService constructs a ShippingService backed by the given repository.
func NewShippingService(repo repository.ShippingRepository, log *zap.Logger) ShippingService {
	return &shippingService{repo: repo, log: log}
}

// --------------------------------------------------------------------------
// ShippingService.CalculateShipping
// --------------------------------------------------------------------------

func (s *shippingService) CalculateShipping(_ context.Context, req dto.CalculateShippingRequest) (*dto.CalculateShippingResponse, error) {
	weightGrams := effectiveWeightGrams(&req)

	resp := &dto.CalculateShippingResponse{
		Options:      mockFlatOptions(weightGrams),
		Couriers:     mockCouriers(weightGrams),
		CalculatedAt: time.Now().UTC(),
		ExpiresAt:    time.Now().UTC().Add(time.Hour),
	}

	if req.Origin != nil && req.Origin.CityID != "" {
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

	return resp, nil
}

// --------------------------------------------------------------------------
// ShippingService.ListCouriers
// --------------------------------------------------------------------------

func (s *shippingService) ListCouriers(ctx context.Context) (*dto.CourierListResponse, error) {
	providers, err := s.repo.ListActiveProviders(ctx)
	if err != nil {
		return nil, fmt.Errorf("shipping_service.ListCouriers: %w", err)
	}

	if len(providers) == 0 {
		return &dto.CourierListResponse{Couriers: []domain.CourierWithServices{}}, nil
	}

	// Collect provider UUIDs for the batch methods query.
	providerIDs := make([]uuid.UUID, len(providers))
	for i, p := range providers {
		providerIDs[i] = p.ID
	}

	methods, err := s.repo.ListMethodsByProviderIDs(ctx, providerIDs)
	if err != nil {
		return nil, fmt.Errorf("shipping_service.ListCouriers: %w", err)
	}

	// Index methods by provider ID for O(1) lookup during assembly.
	methodsByProvider := make(map[uuid.UUID][]*domain.ShippingMethod, len(providers))
	for _, m := range methods {
		methodsByProvider[m.ProviderID] = append(methodsByProvider[m.ProviderID], m)
	}

	couriers := make([]domain.CourierWithServices, 0, len(providers))
	for _, p := range providers {
		provMethods := methodsByProvider[p.ID]
		services := make([]domain.CourierService, 0, len(provMethods))
		for _, m := range provMethods {
			etd := fmt.Sprintf("%d-%d hari", m.EstimatedMinDays, m.EstimatedMaxDays)
			if m.EstimatedMinDays == m.EstimatedMaxDays {
				etd = fmt.Sprintf("%d hari", m.EstimatedMinDays)
			}
			services = append(services, domain.CourierService{
				Code:        m.Code,
				Name:        m.Name,
				Description: m.Description,
				ETD:         etd,
				IsAvailable: m.IsActive,
				Features:    inferFeatures(p.Code, m.Code),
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

	return &dto.CourierListResponse{Couriers: couriers}, nil
}

// --------------------------------------------------------------------------
// ShippingService.ValidateAddress
// --------------------------------------------------------------------------

func (s *shippingService) ValidateAddress(_ context.Context, req dto.ValidateAddressRequest) (*dto.ValidateAddressResponse, error) {
	return &dto.ValidateAddressResponse{
		Valid:      true,
		Address:    req.Address,
		City:       req.City,
		Province:   req.Province,
		PostalCode: req.PostalCode,
		Message:    "Address accepted (placeholder validation)",
	}, nil
}

// --------------------------------------------------------------------------
// Internal helpers (moved from handler)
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

// totalWeightGrams sums all item weights from the nested items slice.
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

// mockCouriers returns the contract-aligned nested couriers[] with mocked costs.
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

// inferFeatures returns a best-effort features slice based on courier and service codes.
func inferFeatures(courierCode, serviceCode string) []string {
	features := []string{"tracking"}
	upper := strings.ToUpper(serviceCode)
	switch upper {
	case "OKE", "SIUNT":
		// no insurance for economy tiers
	default:
		features = append(features, "insurance")
	}
	switch upper {
	case "YES", "BEST", "SDS":
		features = append(features, "guaranteed")
	}
	_ = courierCode // reserved for future courier-specific logic
	return features
}
