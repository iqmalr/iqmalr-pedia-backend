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
