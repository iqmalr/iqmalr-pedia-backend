package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/domain"
	"gorm.io/gorm"
)

// ShippingRepository defines the persistence contract for shipping data.
type ShippingRepository interface {
	// ListActiveProviders returns all providers where is_active = true, ordered by name.
	ListActiveProviders(ctx context.Context) ([]*domain.ShippingProvider, error)

	// ListMethodsByProviderIDs returns all active methods belonging to the given
	// provider IDs, ordered by provider_id, sort_order, name.
	ListMethodsByProviderIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.ShippingMethod, error)

	// GetProviderByCode returns a single active provider by its short code (e.g. "jne").
	GetProviderByCode(ctx context.Context, code string) (*domain.ShippingProvider, error)

	// UpsertProvinces bulk-inserts or updates provinces.
	UpsertProvinces(ctx context.Context, provinces []domain.Province) error

	// UpsertCities bulk-inserts or updates cities.
	UpsertCities(ctx context.Context, cities []domain.City) error

	// GetCityByID returns a city by its RajaOngkir ID.
	GetCityByID(ctx context.Context, id int) (*domain.City, error)

	// FindCityByName searches for a city by name (case-insensitive).
	FindCityByName(ctx context.Context, name string) (*domain.City, error)

	// CountCities returns the number of cities stored.
	CountCities(ctx context.Context) (int64, error)
}

type shippingRepository struct {
	db *gorm.DB
}

// NewShippingRepository constructs a GORM-backed ShippingRepository.
func NewShippingRepository(db *gorm.DB) ShippingRepository {
	return &shippingRepository{db: db}
}

func (r *shippingRepository) ListActiveProviders(ctx context.Context) ([]*domain.ShippingProvider, error) {
	var providers []*domain.ShippingProvider
	if err := r.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("name ASC").
		Find(&providers).Error; err != nil {
		return nil, fmt.Errorf("shipping_repository.ListActiveProviders: %w", err)
	}
	return providers, nil
}

func (r *shippingRepository) ListMethodsByProviderIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.ShippingMethod, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var methods []*domain.ShippingMethod
	if err := r.db.WithContext(ctx).
		Where("provider_id IN ? AND is_active = ?", ids, true).
		Order("provider_id ASC, sort_order ASC, name ASC").
		Find(&methods).Error; err != nil {
		return nil, fmt.Errorf("shipping_repository.ListMethodsByProviderIDs: %w", err)
	}
	return methods, nil
}

func (r *shippingRepository) GetProviderByCode(ctx context.Context, code string) (*domain.ShippingProvider, error) {
	var provider domain.ShippingProvider
	if err := r.db.WithContext(ctx).
		Where("code = ? AND is_active = ?", code, true).
		First(&provider).Error; err != nil {
		return nil, fmt.Errorf("shipping_repository.GetProviderByCode: %w", err)
	}
	return &provider, nil
}

func (r *shippingRepository) UpsertProvinces(ctx context.Context, provinces []domain.Province) error {
	if len(provinces) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Save(&provinces).Error
}

func (r *shippingRepository) UpsertCities(ctx context.Context, cities []domain.City) error {
	if len(cities) == 0 {
		return nil
	}
	// Batch in chunks of 100 to avoid overly large queries.
	const batchSize = 100
	for i := 0; i < len(cities); i += batchSize {
		end := i + batchSize
		if end > len(cities) {
			end = len(cities)
		}
		if err := r.db.WithContext(ctx).Save(cities[i:end]).Error; err != nil {
			return fmt.Errorf("shipping_repository.UpsertCities batch %d: %w", i/batchSize, err)
		}
	}
	return nil
}

func (r *shippingRepository) GetCityByID(ctx context.Context, id int) (*domain.City, error) {
	var city domain.City
	if err := r.db.WithContext(ctx).First(&city, id).Error; err != nil {
		return nil, fmt.Errorf("shipping_repository.GetCityByID: %w", err)
	}
	return &city, nil
}

func (r *shippingRepository) FindCityByName(ctx context.Context, name string) (*domain.City, error) {
	var city domain.City
	if err := r.db.WithContext(ctx).
		Where("LOWER(name) = LOWER(?)", name).
		First(&city).Error; err != nil {
		return nil, fmt.Errorf("shipping_repository.FindCityByName: %w", err)
	}
	return &city, nil
}

func (r *shippingRepository) CountCities(ctx context.Context) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&domain.City{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("shipping_repository.CountCities: %w", err)
	}
	return count, nil
}
