package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/dto"
	"go.uber.org/zap"
)

// ---------------------------------------------------------------------------
// Mock: RajaOngkirClient
// ---------------------------------------------------------------------------

type mockRajaOngkir struct {
	getCostFn       func(ctx context.Context, origin, dest string, weight int, courier string) ([]client.ROCostResult, error)
	getProvincesFn  func(ctx context.Context) ([]client.ROProvince, error)
	getAllCitiesFn  func(ctx context.Context) ([]client.ROCity, error)
}

func (m *mockRajaOngkir) GetProvinces(ctx context.Context) ([]client.ROProvince, error) {
	if m.getProvincesFn != nil {
		return m.getProvincesFn(ctx)
	}
	return nil, nil
}
func (m *mockRajaOngkir) GetCities(ctx context.Context, _ string) ([]client.ROCity, error) {
	return m.GetAllCities(ctx)
}
func (m *mockRajaOngkir) GetAllCities(ctx context.Context) ([]client.ROCity, error) {
	if m.getAllCitiesFn != nil {
		return m.getAllCitiesFn(ctx)
	}
	return nil, nil
}
func (m *mockRajaOngkir) GetCost(ctx context.Context, origin, dest string, weight int, courier string) ([]client.ROCostResult, error) {
	if m.getCostFn != nil {
		return m.getCostFn(ctx, origin, dest, weight, courier)
	}
	return nil, nil
}

// ---------------------------------------------------------------------------
// Mock: Cache
// ---------------------------------------------------------------------------

type mockCache struct {
	store map[string]any
}

func newMockCache() *mockCache                                               { return &mockCache{store: map[string]any{}} }
func (m *mockCache) Get(_ context.Context, key string, dest any) (bool, error) {
	v, ok := m.store[key]
	if !ok {
		return false, nil
	}
	// The service caches *dto.CalculateShippingResponse (pointer).
	switch d := dest.(type) {
	case *dto.CalculateShippingResponse:
		src := v.(*dto.CalculateShippingResponse)
		*d = *src
	}
	return true, nil
}
func (m *mockCache) Set(_ context.Context, key string, val any, _ time.Duration) error {
	m.store[key] = val
	return nil
}
func (m *mockCache) Delete(_ context.Context, key string) error {
	delete(m.store, key)
	return nil
}

// ---------------------------------------------------------------------------
// Mock: ShippingRepository
// ---------------------------------------------------------------------------

type mockRepo struct {
	cities     map[int]*domain.City
	cityByName map[string]*domain.City
	cityCount  int64
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		cities:     map[int]*domain.City{},
		cityByName: map[string]*domain.City{},
	}
}

func (m *mockRepo) ListActiveProviders(_ context.Context) ([]*domain.ShippingProvider, error) {
	return nil, nil
}
func (m *mockRepo) ListMethodsByProviderIDs(_ context.Context, _ []uuid.UUID) ([]*domain.ShippingMethod, error) {
	return nil, nil
}
func (m *mockRepo) GetProviderByCode(_ context.Context, _ string) (*domain.ShippingProvider, error) {
	return nil, nil
}
func (m *mockRepo) UpsertProvinces(_ context.Context, _ []domain.Province) error { return nil }
func (m *mockRepo) UpsertCities(_ context.Context, cities []domain.City) error {
	for i := range cities {
		m.cities[cities[i].ID] = &cities[i]
		m.cityByName[cities[i].Name] = &cities[i]
	}
	m.cityCount = int64(len(m.cities))
	return nil
}
func (m *mockRepo) GetCityByID(_ context.Context, id int) (*domain.City, error) {
	c, ok := m.cities[id]
	if !ok {
		return nil, fmt.Errorf("city %d not found", id)
	}
	return c, nil
}
func (m *mockRepo) FindCityByName(_ context.Context, name string) (*domain.City, error) {
	c, ok := m.cityByName[name]
	if !ok {
		return nil, fmt.Errorf("city %q not found", name)
	}
	return c, nil
}
func (m *mockRepo) CountCities(_ context.Context) (int64, error) {
	return m.cityCount, nil
}

// ---------------------------------------------------------------------------
// Helper
// ---------------------------------------------------------------------------

func newTestService(ro *mockRajaOngkir, repo *mockRepo, c *mockCache) ShippingService {
	return NewShippingService(repo, ro, c, zap.NewNop())
}

func jneCostResult() []client.ROCostResult {
	return []client.ROCostResult{
		{
			Code: "jne",
			Name: "Jalur Nugraha Ekakurir (JNE)",
			Costs: []struct {
				Service     string `json:"service"`
				Description string `json:"description"`
				Cost        []struct {
					Value int    `json:"value"`
					ETD   string `json:"etd"`
					Note  string `json:"note"`
				} `json:"cost"`
			}{
				{
					Service:     "REG",
					Description: "Layanan Reguler",
					Cost: []struct {
						Value int    `json:"value"`
						ETD   string `json:"etd"`
						Note  string `json:"note"`
					}{
						{Value: 18000, ETD: "2-3", Note: ""},
					},
				},
			},
		},
	}
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestCalculateShipping_NestedFormat_CallsRajaOngkir(t *testing.T) {
	ro := &mockRajaOngkir{
		getCostFn: func(_ context.Context, origin, dest string, weight int, courier string) ([]client.ROCostResult, error) {
			if origin != "152" || dest != "444" {
				t.Errorf("unexpected origin=%s dest=%s", origin, dest)
			}
			return jneCostResult(), nil
		},
	}
	repo := newMockRepo()
	repo.cities[152] = &domain.City{ID: 152, Name: "Jakarta Pusat", Province: "DKI Jakarta", Type: "Kota"}
	repo.cities[444] = &domain.City{ID: 444, Name: "Bandung", Province: "Jawa Barat", Type: "Kota"}

	svc := newTestService(ro, repo, newMockCache())

	resp, err := svc.CalculateShipping(context.Background(), dto.CalculateShippingRequest{
		Origin:      &dto.AddressDetail{CityID: "152"},
		Destination: &dto.AddressDetail{CityID: "444"},
		Items:       []dto.PackageItem{{Weight: 1000}},
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Options) == 0 {
		t.Fatal("expected at least one shipping option")
	}
	if resp.Options[0].Cost != 18000 {
		t.Errorf("expected cost 18000, got %v", resp.Options[0].Cost)
	}
	if resp.Origin == nil || resp.Origin.CityName != "Kota Jakarta Pusat" {
		t.Errorf("expected origin city name 'Kota Jakarta Pusat', got %v", resp.Origin)
	}
}

func TestCalculateShipping_FlatFormat_FallbackCityLookup(t *testing.T) {
	ro := &mockRajaOngkir{
		getCostFn: func(_ context.Context, _, _ string, _ int, _ string) ([]client.ROCostResult, error) {
			return jneCostResult(), nil
		},
	}
	repo := newMockRepo()
	repo.cityByName["Bandung"] = &domain.City{ID: 444, Name: "Bandung", Province: "Jawa Barat", Type: "Kota"}

	svc := newTestService(ro, repo, newMockCache())

	resp, err := svc.CalculateShipping(context.Background(), dto.CalculateShippingRequest{
		Address:     "Jl. Merdeka 1, Bandung, Jawa Barat 40111",
		WeightGrams: 1500,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Options) == 0 {
		t.Fatal("expected shipping options from RajaOngkir via city name lookup")
	}
}

func TestCalculateShipping_RajaOngkirDown_FallbackToMock(t *testing.T) {
	ro := &mockRajaOngkir{
		getCostFn: func(_ context.Context, _, _ string, _ int, _ string) ([]client.ROCostResult, error) {
			return nil, fmt.Errorf("connection refused")
		},
	}
	svc := newTestService(ro, newMockRepo(), newMockCache())

	resp, err := svc.CalculateShipping(context.Background(), dto.CalculateShippingRequest{
		Origin:      &dto.AddressDetail{CityID: "152"},
		Destination: &dto.AddressDetail{CityID: "444"},
		Items:       []dto.PackageItem{{Weight: 1000}},
	})

	if err != nil {
		t.Fatalf("expected fallback, got error: %v", err)
	}
	if len(resp.Options) == 0 {
		t.Fatal("expected mock fallback options")
	}
	// Fallback should return hardcoded JNE/SiCepat options.
	if resp.Options[0].Carrier != "JNE" {
		t.Errorf("expected fallback carrier JNE, got %s", resp.Options[0].Carrier)
	}
}

func TestCalculateShipping_CacheHit_SkipsAPI(t *testing.T) {
	apiCalled := false
	ro := &mockRajaOngkir{
		getCostFn: func(_ context.Context, _, _ string, _ int, _ string) ([]client.ROCostResult, error) {
			apiCalled = true
			return jneCostResult(), nil
		},
	}
	repo := newMockRepo()
	repo.cities[152] = &domain.City{ID: 152, Name: "Jakarta Pusat", Province: "DKI Jakarta", Type: "Kota"}
	repo.cities[444] = &domain.City{ID: 444, Name: "Bandung", Province: "Jawa Barat", Type: "Kota"}

	c := newMockCache()
	svc := newTestService(ro, repo, c)

	req := dto.CalculateShippingRequest{
		Origin:      &dto.AddressDetail{CityID: "152"},
		Destination: &dto.AddressDetail{CityID: "444"},
		Items:       []dto.PackageItem{{Weight: 1000}},
	}

	// First call — populates cache.
	_, _ = svc.CalculateShipping(context.Background(), req)
	if !apiCalled {
		t.Fatal("expected API call on first request")
	}

	// Second call — should hit cache.
	apiCalled = false
	resp, err := svc.CalculateShipping(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if apiCalled {
		t.Error("expected cache hit, but API was called")
	}
	if len(resp.Options) == 0 {
		t.Fatal("expected cached options")
	}
}

func TestValidateAddress_CityFound(t *testing.T) {
	repo := newMockRepo()
	repo.cityByName["Bandung"] = &domain.City{ID: 444, Name: "Bandung", Province: "Jawa Barat", Type: "Kota", PostalCode: "40111"}

	svc := newTestService(&mockRajaOngkir{}, repo, newMockCache())

	resp, err := svc.ValidateAddress(context.Background(), dto.ValidateAddressRequest{
		Address: "Jl. Merdeka 1",
		City:    "Bandung",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Valid {
		t.Error("expected valid=true")
	}
	if resp.Province != "Jawa Barat" {
		t.Errorf("expected province 'Jawa Barat', got %s", resp.Province)
	}
}

func TestValidateAddress_CityNotFound(t *testing.T) {
	svc := newTestService(&mockRajaOngkir{}, newMockRepo(), newMockCache())

	resp, err := svc.ValidateAddress(context.Background(), dto.ValidateAddressRequest{
		Address: "Jl. Test",
		City:    "NonExistentCity",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Valid {
		t.Error("expected valid=false for unknown city")
	}
}

func TestSyncLocations_SkipsIfAlreadySeeded(t *testing.T) {
	apiCalled := false
	ro := &mockRajaOngkir{
		getProvincesFn: func(_ context.Context) ([]client.ROProvince, error) {
			apiCalled = true
			return nil, nil
		},
	}
	repo := newMockRepo()
	repo.cityCount = 500 // Simulate already-seeded DB.

	svc := newTestService(ro, repo, newMockCache())

	if err := svc.SyncLocations(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if apiCalled {
		t.Error("expected sync to skip when cities already exist")
	}
}
