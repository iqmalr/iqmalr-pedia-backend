package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"gorm.io/gorm"
)

// CartRepository persists carts and cart line items.
type CartRepository struct {
	db *gorm.DB
}

// NewCartRepository constructs a CartRepository backed by GORM.
func NewCartRepository(db *gorm.DB) *CartRepository {
	return &CartRepository{db: db}
}

// FindActiveByUserID returns the active cart for a user, if any.
func (r *CartRepository) FindActiveByUserID(ctx context.Context, userID uuid.UUID) (*domain.Cart, error) {
	var c domain.Cart
	err := r.db.WithContext(ctx).
		Preload("Items").
		Preload("Coupon").
		Where("user_id = ? AND status = ?", userID, "active").
		First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// FindActiveBySessionID returns the active guest cart for a session, if any.
func (r *CartRepository) FindActiveBySessionID(ctx context.Context, sessionID string) (*domain.Cart, error) {
	var c domain.Cart
	err := r.db.WithContext(ctx).
		Preload("Items").
		Preload("Coupon").
		Where("session_id = ? AND status = ?", sessionID, "active").
		First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// FindByID loads a cart with relations by primary key.
func (r *CartRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Cart, error) {
	var c domain.Cart
	err := r.db.WithContext(ctx).
		Preload("Items").
		Preload("Coupon").
		Where("id = ?", id).
		First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// Create persists a new cart.
func (r *CartRepository) Create(ctx context.Context, cart *domain.Cart) error {
	return r.db.WithContext(ctx).Create(cart).Error
}

// Save updates cart scalar fields (not replacing items).
func (r *CartRepository) Save(ctx context.Context, cart *domain.Cart) error {
	return r.db.WithContext(ctx).Save(cart).Error
}

// FindItemByID returns a line item belonging to the given cart.
func (r *CartRepository) FindItemByID(ctx context.Context, cartID, itemID uuid.UUID) (*domain.CartItem, error) {
	var it domain.CartItem
	err := r.db.WithContext(ctx).
		Where("id = ? AND cart_id = ?", itemID, cartID).
		First(&it).Error
	if err != nil {
		return nil, err
	}
	return &it, nil
}

// FindLineByProductVariant finds an existing line for product/variant in a cart.
func (r *CartRepository) FindLineByProductVariant(ctx context.Context, cartID, productID uuid.UUID, variantID *uuid.UUID) (*domain.CartItem, error) {
	q := r.db.WithContext(ctx).Where("cart_id = ? AND product_id = ?", cartID, productID)
	if variantID != nil {
		q = q.Where("variant_id = ?", *variantID)
	} else {
		q = q.Where("variant_id IS NULL")
	}
	var it domain.CartItem
	if err := q.First(&it).Error; err != nil {
		return nil, err
	}
	return &it, nil
}

// CreateItem inserts a cart line.
func (r *CartRepository) CreateItem(ctx context.Context, item *domain.CartItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

// SaveItem updates a cart line.
func (r *CartRepository) SaveItem(ctx context.Context, item *domain.CartItem) error {
	return r.db.WithContext(ctx).Save(item).Error
}

// DeleteItem removes a cart line.
func (r *CartRepository) DeleteItem(ctx context.Context, itemID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", itemID).Delete(&domain.CartItem{}).Error
}

// DeleteAllItems removes every line for a cart.
func (r *CartRepository) DeleteAllItems(ctx context.Context, cartID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("cart_id = ?", cartID).Delete(&domain.CartItem{}).Error
}

// ReloadItems loads fresh line items for a cart into the slice.
func (r *CartRepository) ReloadItems(ctx context.Context, cart *domain.Cart) error {
	return r.db.WithContext(ctx).Where("cart_id = ?", cart.ID).Find(&cart.Items).Error
}

// UpdateCartIDForItems moves lines from one cart to another.
func (r *CartRepository) UpdateCartIDForItems(ctx context.Context, fromCartID, toCartID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&domain.CartItem{}).
		Where("cart_id = ?", fromCartID).
		Update("cart_id", toCartID).Error
}

// UpdateItemCartID sets cart_id for a single line (used for merge when moving one row).
func (r *CartRepository) UpdateItemCartID(ctx context.Context, itemID, newCartID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&domain.CartItem{}).
		Where("id = ?", itemID).
		Update("cart_id", newCartID).Error
}

// MarkCartStatus updates cart status (e.g. converted for merged guest carts).
func (r *CartRepository) MarkCartStatus(ctx context.Context, cartID uuid.UUID, status string) error {
	return r.db.WithContext(ctx).Model(&domain.Cart{}).
		Where("id = ?", cartID).
		Update("status", status).Error
}

// MarkAbandonedBefore bulk-updates carts whose status is 'active' and updated_at is before the
// given cutoff timestamp, setting their status to 'abandoned'. Returns the number of rows updated.
func (r *CartRepository) MarkAbandonedBefore(ctx context.Context, before time.Time) (int64, error) {
	result := r.db.WithContext(ctx).Model(&domain.Cart{}).
		Where("status = ? AND updated_at < ?", string(domain.CartStatusActive), before).
		Update("status", string(domain.CartStatusAbandoned))
	return result.RowsAffected, result.Error
}

// WithTx returns a repository that runs on the given transaction.
func (r *CartRepository) WithTx(tx *gorm.DB) *CartRepository {
	return &CartRepository{db: tx}
}

// DB exposes the underlying *gorm.DB for transactions.
func (r *CartRepository) DB() *gorm.DB {
	return r.db
}

// Transaction runs fn inside a DB transaction.
func (r *CartRepository) Transaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(fn)
}
