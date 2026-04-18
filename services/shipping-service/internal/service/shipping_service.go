package service

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/repository"
	"go.uber.org/zap"
)

// Supported couriers for RajaOngkir starter tier.
var supportedCouriers = []string{"jne", "pos", "tiki"}

const (
	costCacheTTL     = 1 * time.Hour
	locationCacheTTL = 7 * 24 * time.Hour
)

// ShippingService defines the business logic contract for shipping operations.
type ShippingService interface {
	CalculateShipping(ctx context.Context, req dto.CalculateShippingRequest) (*dto.CalculateShippingResponse, error)
	ListCouriers(ctx context.Context) (*dto.CourierListResponse, error)
	ValidateAddress(ctx context.Context, req dto.ValidateAddressRequest) (*dto.ValidateAddressResponse, error)
	GetZones(ctx context.Context) (*dto.ShippingZonesResponse, error)
	GetStatistics(ctx context.Context, period string) (*dto.ShippingStatisticsResponse, error)
	SyncLocations(ctx context.Context) error
}

type shippingService struct {
	repo       repository.ShippingRepository
	rajaOngkir client.RajaOngkirClient
	cache      cache.Cache
	log        *zap.Logger
}

// NewShippingService constructs a ShippingService.
func NewShippingService(
	repo repository.ShippingRepository,
	rajaOngkir client.RajaOngkirClient,
	appCache cache.Cache,
	log *zap.Logger,
) ShippingService {
	return &shippingService{
		repo:       repo,
		rajaOngkir: rajaOngkir,
		cache:      appCache,
		log:        log,
	}
}

// --------------------------------------------------------------------------
// CalculateShipping
// --------------------------------------------------------------------------

func (s *shippingService) CalculateShipping(ctx context.Context, req dto.CalculateShippingRequest) (*dto.CalculateShippingResponse, error) {
	weightGrams := effectiveWeightGrams(&req)
	weightInt := int(math.Ceil(weightGrams))
	if weightInt < 1 {
		weightInt = 1
	}

	// Resolve origin and destination city IDs.
	originCityID, destCityID, err := s.resolveCityIDs(ctx, &req)
	if err != nil {
		s.log.Warn("failed to resolve city IDs, falling back to mock", zap.Error(err))
		return s.fallbackCalculate(weightGrams, &req), nil
	}

	if originCityID == "" || destCityID == "" {
		s.log.Warn("missing city IDs, falling back to mock",
			zap.String("origin", originCityID), zap.String("dest", destCityID))
		return s.fallbackCalculate(weightGrams, &req), nil
	}

	// Try cache first.
	cacheKey := fmt.Sprintf("shipping:cost:%s:%s:%d", originCityID, destCityID, weightInt)
	var cached dto.CalculateShippingResponse
	if hit, _ := s.cache.Get(ctx, cacheKey, &cached); hit {
		s.log.Debug("cache hit for shipping cost", zap.String("key", cacheKey))
		return &cached, nil
	}

	// Call RajaOngkir for each supported courier.
	var allCouriers []domain.CourierWithServices
	var allOptions []domain.ShippingOption

	for _, courier := range supportedCouriers {
		results, err := s.rajaOngkir.GetCost(ctx, originCityID, destCityID, weightInt, courier)
		if err != nil {
			s.log.Warn("rajaongkir GetCost failed for courier",
				zap.String("courier", courier), zap.Error(err))
			continue
		}

		for _, r := range results {
			cws := domain.CourierWithServices{
				Code:     strings.ToLower(r.Code),
				Name:     r.Name,
				IsActive: true,
			}
			for _, svc := range r.Costs {
				if len(svc.Cost) == 0 {
					continue
				}
				cost := float64(svc.Cost[0].Value)
				etd := svc.Cost[0].ETD

				cs := domain.CourierService{
					Code:        svc.Service,
					Name:        fmt.Sprintf("%s %s", r.Name, svc.Service),
					Description: svc.Description,
					Cost:        cost,
					ETD:         etd,
					ETDUnit:     "days",
					IsAvailable: true,
				}
				cws.Services = append(cws.Services, cs)

				// Build flat option for backward compatibility.
				allOptions = append(allOptions, domain.ShippingOption{
					ID:            fmt.Sprintf("%s-%s", strings.ToLower(r.Code), strings.ToLower(svc.Service)),
					Name:          fmt.Sprintf("%s %s", r.Name, svc.Service),
					Carrier:       r.Name,
					EstimatedDays: etd,
					Cost:          cost,
				})
			}
			if len(cws.Services) > 0 {
				allCouriers = append(allCouriers, cws)
			}
		}
	}

	// If RajaOngkir returned no results at all, fall back to mock.
	if len(allCouriers) == 0 {
		s.log.Warn("no results from rajaongkir, falling back to mock")
		return s.fallbackCalculate(weightGrams, &req), nil
	}

	// Look up city names for origin/destination.
	originInfo := s.lookupCityInfo(ctx, originCityID)
	destInfo := s.lookupCityInfo(ctx, destCityID)

	now := time.Now().UTC()
	resp := &dto.CalculateShippingResponse{
		Options:      allOptions,
		Couriers:     allCouriers,
		Origin:       originInfo,
		Destination:  destInfo,
		CalculatedAt: now,
		ExpiresAt:    now.Add(costCacheTTL),
	}

	// Cache the result.
	if err := s.cache.Set(ctx, cacheKey, resp, costCacheTTL); err != nil {
		s.log.Warn("failed to cache shipping cost", zap.Error(err))
	}

	return resp, nil
}

// resolveCityIDs extracts city IDs from the request.
// Nested format: use cityId directly.
// Flat format: try to parse city name from address and look up in DB.
func (s *shippingService) resolveCityIDs(ctx context.Context, req *dto.CalculateShippingRequest) (origin, dest string, err error) {
	// Nested format.
	if req.Origin != nil && req.Origin.CityID != "" {
		origin = req.Origin.CityID
		if req.Destination != nil {
			dest = req.Destination.CityID
		}
		return origin, dest, nil
	}

	// Flat format — try to extract city name from address string.
	// Format: "AddressLine1, City, State PostalCode"
	if req.Address != "" {
		parts := strings.Split(req.Address, ",")
		if len(parts) >= 2 {
			cityName := strings.TrimSpace(parts[1])
			city, lookupErr := s.repo.FindCityByName(ctx, cityName)
			if lookupErr == nil {
				dest = strconv.Itoa(city.ID)
			} else {
				s.log.Debug("city lookup failed for flat address", zap.String("city", cityName))
			}
		}
		// Default origin: Jakarta Pusat (city_id=152) when not specified.
		origin = "152"
		return origin, dest, nil
	}

	return "", "", fmt.Errorf("no address information in request")
}

// lookupCityInfo resolves a city ID to a CalculateAddressInfo.
func (s *shippingService) lookupCityInfo(ctx context.Context, cityID string) *dto.CalculateAddressInfo {
	id, err := strconv.Atoi(cityID)
	if err != nil {
		return &dto.CalculateAddressInfo{CityID: cityID}
	}
	city, err := s.repo.GetCityByID(ctx, id)
	if err != nil {
		return &dto.CalculateAddressInfo{CityID: cityID}
	}
	return &dto.CalculateAddressInfo{
		CityID:   cityID,
		CityName: fmt.Sprintf("%s %s", city.Type, city.Name),
		Province: city.Province,
	}
}

// fallbackCalculate returns mock data when RajaOngkir is unavailable.
func (s *shippingService) fallbackCalculate(weightGrams float64, req *dto.CalculateShippingRequest) *dto.CalculateShippingResponse {
	now := time.Now().UTC()
	resp := &dto.CalculateShippingResponse{
		Options:      mockFlatOptions(weightGrams),
		Couriers:     mockCouriers(weightGrams),
		CalculatedAt: now,
		ExpiresAt:    now.Add(time.Hour),
	}
	if req.Origin != nil && req.Origin.CityID != "" {
		resp.Origin = &dto.CalculateAddressInfo{
			CityID:   req.Origin.CityID,
			CityName: req.Origin.CityID,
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
	return resp
}

// --------------------------------------------------------------------------
// ListCouriers
// --------------------------------------------------------------------------

func (s *shippingService) ListCouriers(ctx context.Context) (*dto.CourierListResponse, error) {
	providers, err := s.repo.ListActiveProviders(ctx)
	if err != nil {
		return nil, fmt.Errorf("shipping_service.ListCouriers: %w", err)
	}

	if len(providers) == 0 {
		return &dto.CourierListResponse{Couriers: []domain.CourierWithServices{}}, nil
	}

	providerIDs := make([]uuid.UUID, len(providers))
	for i, p := range providers {
		providerIDs[i] = p.ID
	}

	methods, err := s.repo.ListMethodsByProviderIDs(ctx, providerIDs)
	if err != nil {
		return nil, fmt.Errorf("shipping_service.ListCouriers: %w", err)
	}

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
		logo := p.LogoURL
		if logo == "" {
			logo = "https://placehold.co/100x100?text=" + p.Code
		}
		couriers = append(couriers, domain.CourierWithServices{
			Code:     p.Code,
			Name:     p.Name,
			Logo:     logo,
			Coverage: "nationwide",
			IsActive: p.IsActive,
			Services: services,
		})
	}

	return &dto.CourierListResponse{Couriers: couriers}, nil
}

// --------------------------------------------------------------------------
// ValidateAddress — real city/province lookup from local DB
// --------------------------------------------------------------------------

func (s *shippingService) ValidateAddress(ctx context.Context, req dto.ValidateAddressRequest) (*dto.ValidateAddressResponse, error) {
	resp := &dto.ValidateAddressResponse{
		Address:    req.Address,
		City:       req.City,
		Province:   req.Province,
		PostalCode: req.PostalCode,
	}

	if req.City == "" {
		resp.Valid = false
		resp.Message = "City is required for address validation"
		return resp, nil
	}

	city, err := s.repo.FindCityByName(ctx, req.City)
	if err != nil {
		resp.Valid = false
		resp.Message = fmt.Sprintf("City %q not found in database", req.City)
		return resp, nil
	}

	resp.Valid = true
	resp.City = fmt.Sprintf("%s %s", city.Type, city.Name)
	resp.Province = city.Province
	resp.PostalCode = city.PostalCode
	resp.Message = fmt.Sprintf("Address validated — city_id=%d", city.ID)

	return resp, nil
}

// --------------------------------------------------------------------------
// GetZones — returns predefined shipping zones based on province groupings
// --------------------------------------------------------------------------

func (s *shippingService) GetZones(_ context.Context) (*dto.ShippingZonesResponse, error) {
	zones := []dto.ShippingZone{
		{ID: "zone-1", Name: "Jabodetabek", Description: "Jakarta, Bogor, Depok, Tangerang, Bekasi",
			Provinces: []string{"DKI Jakarta", "Jawa Barat", "Banten"}, Couriers: []string{"jne", "pos", "tiki"}, IsActive: true,
			EstimatedDelivery: struct {
				Min  int    `json:"min"`
				Max  int    `json:"max"`
				Unit string `json:"unit"`
			}{Min: 1, Max: 2, Unit: "days"}},
		{ID: "zone-2", Name: "Jawa", Description: "Jawa Barat, Jawa Tengah, Jawa Timur, DIY",
			Provinces: []string{"Jawa Barat", "Jawa Tengah", "Jawa Timur", "DI Yogyakarta"}, Couriers: []string{"jne", "pos", "tiki"}, IsActive: true,
			EstimatedDelivery: struct {
				Min  int    `json:"min"`
				Max  int    `json:"max"`
				Unit string `json:"unit"`
			}{Min: 2, Max: 4, Unit: "days"}},
		{ID: "zone-3", Name: "Sumatera", Description: "Seluruh provinsi Sumatera",
			Provinces: []string{"Sumatera Utara", "Sumatera Barat", "Sumatera Selatan", "Riau", "Lampung"}, Couriers: []string{"jne", "pos"}, IsActive: true,
			EstimatedDelivery: struct {
				Min  int    `json:"min"`
				Max  int    `json:"max"`
				Unit string `json:"unit"`
			}{Min: 3, Max: 7, Unit: "days"}},
		{ID: "zone-4", Name: "Kalimantan", Description: "Seluruh provinsi Kalimantan",
			Provinces: []string{"Kalimantan Barat", "Kalimantan Timur", "Kalimantan Selatan"}, Couriers: []string{"jne", "pos"}, IsActive: true,
			EstimatedDelivery: struct {
				Min  int    `json:"min"`
				Max  int    `json:"max"`
				Unit string `json:"unit"`
			}{Min: 4, Max: 8, Unit: "days"}},
		{ID: "zone-5", Name: "Indonesia Timur", Description: "Sulawesi, Bali, NTT, NTB, Papua, Maluku",
			Provinces: []string{"Sulawesi Selatan", "Bali", "Nusa Tenggara Barat", "Papua"}, Couriers: []string{"jne", "pos"}, IsActive: true,
			EstimatedDelivery: struct {
				Min  int    `json:"min"`
				Max  int    `json:"max"`
				Unit string `json:"unit"`
			}{Min: 5, Max: 10, Unit: "days"}},
	}
	return &dto.ShippingZonesResponse{Zones: zones, TotalZones: len(zones)}, nil
}

// --------------------------------------------------------------------------
// GetStatistics — shipping statistics (placeholder until shipment lifecycle)
// --------------------------------------------------------------------------

func (s *shippingService) GetStatistics(_ context.Context, period string) (*dto.ShippingStatisticsResponse, error) {
	if period == "" {
		period = time.Now().UTC().Format("2006-01")
	}
	// No real shipment data yet — return zero/empty structure.
	// This will populate automatically once shipment CRUD is implemented.
	return &dto.ShippingStatisticsResponse{
		Period: period,
		Overview: struct {
			TotalShipments      int     `json:"totalShipments"`
			TotalCost           float64 `json:"totalCost"`
			AverageCost         float64 `json:"averageCost"`
			AverageDeliveryTime float64 `json:"averageDeliveryTime"`
		}{},
		ByStatus:  map[string]int{"pending": 0, "inTransit": 0, "delivered": 0, "returned": 0, "cancelled": 0},
		ByCourier: []dto.CourierStat{},
		DeliveryPerformance: struct {
			OnTime     int     `json:"onTime"`
			Late       int     `json:"late"`
			OnTimeRate float64 `json:"onTimeRate"`
		}{},
	}, nil
}

// --------------------------------------------------------------------------
// SyncLocations — fetch provinces and cities from RajaOngkir → store in DB
// --------------------------------------------------------------------------

func (s *shippingService) SyncLocations(ctx context.Context) error {
	count, err := s.repo.CountCities(ctx)
	if err != nil {
		return fmt.Errorf("check city count: %w", err)
	}
	if count > 0 {
		s.log.Info("location data already seeded, skipping sync", zap.Int64("cities", count))
		return nil
	}

	s.log.Info("syncing provinces from RajaOngkir")
	roProvinces, err := s.rajaOngkir.GetProvinces(ctx)
	if err != nil {
		return fmt.Errorf("fetch provinces: %w", err)
	}

	provinces := make([]domain.Province, 0, len(roProvinces))
	for _, p := range roProvinces {
		id, _ := strconv.Atoi(p.ProvinceID)
		provinces = append(provinces, domain.Province{
			ID:   id,
			Name: p.Province,
		})
	}

	if err := s.repo.UpsertProvinces(ctx, provinces); err != nil {
		return fmt.Errorf("upsert provinces: %w", err)
	}
	s.log.Info("provinces synced", zap.Int("count", len(provinces)))

	s.log.Info("syncing cities from RajaOngkir")
	roCities, err := s.rajaOngkir.GetAllCities(ctx)
	if err != nil {
		return fmt.Errorf("fetch cities: %w", err)
	}

	cities := make([]domain.City, 0, len(roCities))
	for _, c := range roCities {
		id, _ := strconv.Atoi(c.CityID)
		provID, _ := strconv.Atoi(c.ProvinceID)
		cities = append(cities, domain.City{
			ID:         id,
			ProvinceID: provID,
			Province:   c.Province,
			Type:       c.Type,
			Name:       c.CityName,
			PostalCode: c.PostalCode,
		})
	}

	if err := s.repo.UpsertCities(ctx, cities); err != nil {
		return fmt.Errorf("upsert cities: %w", err)
	}
	s.log.Info("cities synced", zap.Int("count", len(cities)))

	return nil
}

// --------------------------------------------------------------------------
// Internal helpers
// --------------------------------------------------------------------------

func billedKgFromGrams(grams float64) float64 {
	kg := grams / 1000.0
	billed := math.Ceil(kg)
	if billed < 1 {
		billed = 1
	}
	return billed
}

func totalWeightGrams(items []dto.PackageItem) float64 {
	var total float64
	for _, it := range items {
		total += float64(it.Weight)
	}
	return total
}

func effectiveWeightGrams(req *dto.CalculateShippingRequest) float64 {
	if len(req.Items) > 0 {
		w := totalWeightGrams(req.Items)
		if w > 0 {
			return w
		}
	}
	return req.WeightGrams
}

// mockFlatOptions provides hardcoded fallback when RajaOngkir is down.
func mockFlatOptions(weightGrams float64) []domain.ShippingOption {
	billed := billedKgFromGrams(weightGrams)
	return []domain.ShippingOption{
		{ID: "jne-reg", Name: "JNE Reguler", Carrier: "JNE", EstimatedDays: "3-5", Cost: 15000 + (billed-1)*5000},
		{ID: "jne-yes", Name: "JNE YES", Carrier: "JNE", EstimatedDays: "1-2", Cost: 35000 + (billed-1)*8000},
		{ID: "sicepat-best", Name: "SiCepat BEST", Carrier: "SiCepat", EstimatedDays: "2-4", Cost: 18000 + (billed-1)*5000},
	}
}

func mockCouriers(weightGrams float64) []domain.CourierWithServices {
	billed := billedKgFromGrams(weightGrams)
	const insurance = 7500.0
	return []domain.CourierWithServices{
		{
			Code: "jne", Name: "JNE", IsActive: true,
			Services: []domain.CourierService{
				{Code: "REG", Name: "JNE Regular", Description: "Pengiriman reguler 3-5 hari", Cost: 15000 + (billed-1)*5000, ETD: "3-5", ETDUnit: "days", Insurance: insurance, IsAvailable: true},
				{Code: "YES", Name: "JNE YES", Description: "Yakin Esok Sampai", Cost: 35000 + (billed-1)*8000, ETD: "1", ETDUnit: "days", Insurance: insurance, IsAvailable: true},
				{Code: "OKE", Name: "JNE OKE", Description: "Ekonomi 5-7 hari", Cost: 12000 + (billed-1)*4000, ETD: "5-7", ETDUnit: "days", Insurance: insurance, IsAvailable: true},
			},
		},
		{
			Code: "sicepat", Name: "SiCepat", IsActive: true,
			Services: []domain.CourierService{
				{Code: "REG", Name: "SiCepat Regular", Description: "Pengiriman reguler 2-3 hari", Cost: 18000 + (billed-1)*5000, ETD: "2-3", ETDUnit: "days", Insurance: insurance, IsAvailable: true},
				{Code: "BEST", Name: "SiCepat BEST", Description: "Besok Sampai", Cost: 30000 + (billed-1)*7000, ETD: "1", ETDUnit: "days", Insurance: insurance, IsAvailable: true},
			},
		},
	}
}

func inferFeatures(courierCode, serviceCode string) []string {
	features := []string{"tracking"}
	upper := strings.ToUpper(serviceCode)
	switch upper {
	case "OKE", "SIUNT":
	default:
		features = append(features, "insurance")
	}
	switch upper {
	case "YES", "BEST", "SDS":
		features = append(features, "guaranteed")
	}
	_ = courierCode
	return features
}
