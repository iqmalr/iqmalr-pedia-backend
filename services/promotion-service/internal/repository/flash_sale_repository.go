package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"gorm.io/gorm"
)

// ErrInsufficientStock is returned when a stock reservation cannot be fulfilled.
var ErrInsufficientStock = errors.New("insufficient flash sale stock")

// FlashSaleRepository defines persistence operations for flash sales and their products.
type FlashSaleRepository interface {
	Create(ctx context.Context, fs *domain.FlashSale) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.FlashSale, error)
	FindActive(ctx context.Context) ([]domain.FlashSale, error)
	CreateProduct(ctx context.Context, p *domain.FlashSaleProduct) error
	FindProductByFlashSaleAndProduct(ctx context.Context, flashSaleID, productID uuid.UUID, variantID *uuid.UUID) (*domain.FlashSaleProduct, error)
	ReserveStock(ctx context.Context, productID uuid.UUID, quantity int) error
	ConfirmSale(ctx context.Context, productID uuid.UUID, quantity int) error
	ReleaseReservation(ctx context.Context, productID uuid.UUID, quantity int) error
}

type flashSaleRepository struct {
	db *gorm.DB
}

// NewFlashSaleRepository returns a FlashSaleRepository backed by the given *gorm.DB.
func NewFlashSaleRepository(db *gorm.DB) FlashSaleRepository {
	return &flashSaleRepository{db: db}
}

func (r *flashSaleRepository) Create(ctx context.Context, fs *domain.FlashSale) error {
	return r.db.WithContext(ctx).Create(fs).Error
}

// FindByID loads a flash sale by primary key and preloads its Products slice.
func (r *flashSaleRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.FlashSale, error) {
	var fs domain.FlashSale
	err := r.db.WithContext(ctx).
		Preload("Products").
		Where("id = ?", id).
		First(&fs).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &fs, nil
}

// FindActive returns all flash sales whose status is 'active' and whose window
// contains the current moment, with Products preloaded.
func (r *flashSaleRepository) FindActive(ctx context.Context) ([]domain.FlashSale, error) {
	now := time.Now().UTC()
	var sales []domain.FlashSale
	err := r.db.WithContext(ctx).
		Preload("Products").
		Where("status = ? AND start_time <= ? AND end_time >= ?", "active", now, now).
		Find(&sales).Error
	if err != nil {
		return nil, err
	}
	return sales, nil
}

func (r *flashSaleRepository) CreateProduct(ctx context.Context, p *domain.FlashSaleProduct) error {
	return r.db.WithContext(ctx).Create(p).Error
}

// FindProductByFlashSaleAndProduct finds a FlashSaleProduct matching the given flash sale,
// product, and optional variant. When variantID is nil the query matches rows where
// variant_id IS NULL.
func (r *flashSaleRepository) FindProductByFlashSaleAndProduct(ctx context.Context, flashSaleID, productID uuid.UUID, variantID *uuid.UUID) (*domain.FlashSaleProduct, error) {
	q := r.db.WithContext(ctx).
		Where("flash_sale_id = ? AND product_id = ?", flashSaleID, productID)

	if variantID != nil {
		q = q.Where("variant_id = ?", *variantID)
	} else {
		q = q.Where("variant_id IS NULL")
	}

	var p domain.FlashSaleProduct
	err := q.First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

// ReserveStock atomically increments stock_reserved by quantity only when
// enough uncommitted stock remains (stock_limit - stock_sold - stock_reserved >= quantity).
// Returns ErrInsufficientStock when the guard fails.
func (r *flashSaleRepository) ReserveStock(ctx context.Context, productID uuid.UUID, quantity int) error {
	res := r.db.WithContext(ctx).Exec(`
		UPDATE flash_sale_products
		SET stock_reserved = stock_reserved + ?,
		    updated_at     = NOW()
		WHERE id = ?
		  AND (stock_limit - stock_sold - stock_reserved) >= ?
	`, quantity, productID, quantity)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrInsufficientStock
	}
	return nil
}

// ConfirmSale moves quantity units from stock_reserved to stock_sold atomically.
// The guard ensures stock_reserved does not drop below zero.
func (r *flashSaleRepository) ConfirmSale(ctx context.Context, productID uuid.UUID, quantity int) error {
	res := r.db.WithContext(ctx).Exec(`
		UPDATE flash_sale_products
		SET stock_sold     = stock_sold + ?,
		    stock_reserved = stock_reserved - ?,
		    updated_at     = NOW()
		WHERE id = ?
		  AND stock_reserved >= ?
	`, quantity, quantity, productID, quantity)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrInsufficientStock
	}
	return nil
}

// ReleaseReservation decrements stock_reserved by quantity atomically.
// The guard ensures stock_reserved does not go negative.
func (r *flashSaleRepository) ReleaseReservation(ctx context.Context, productID uuid.UUID, quantity int) error {
	res := r.db.WithContext(ctx).Exec(`
		UPDATE flash_sale_products
		SET stock_reserved = stock_reserved - ?,
		    updated_at     = NOW()
		WHERE id = ?
		  AND stock_reserved >= ?
	`, quantity, productID, quantity)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrInsufficientStock
	}
	return nil
}
