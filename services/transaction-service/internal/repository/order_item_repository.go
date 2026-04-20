package repository

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"gorm.io/gorm"
)

// OrderItemRepository persists order line items.
type OrderItemRepository interface {
	WithTx(tx *gorm.DB) OrderItemRepository
	CreateBatch(ctx context.Context, items []domain.OrderItem) error
	FindByOrderID(ctx context.Context, orderID string) ([]domain.OrderItem, error)
	FindByVendorID(ctx context.Context, vendorID string, query dto.ListVendorOrderItemsQuery) ([]domain.OrderItem, int64, error)
	UpdateFulfillment(ctx context.Context, id string, status domain.OrderItemStatus, trackingNumber *string, shippedAt *time.Time) error
	UpdateDelivered(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*domain.OrderItem, error)
}

type orderItemGormRepo struct {
	db *gorm.DB
}

// NewOrderItemRepository constructs an OrderItemRepository backed by GORM.
func NewOrderItemRepository(db *gorm.DB) OrderItemRepository {
	return &orderItemGormRepo{db: db}
}

// WithTx returns a repository using the given transaction.
func (r *orderItemGormRepo) WithTx(tx *gorm.DB) OrderItemRepository {
	if tx == nil {
		return r
	}
	return &orderItemGormRepo{db: tx}
}

// CreateBatch inserts multiple order items in one round trip.
func (r *orderItemGormRepo) CreateBatch(ctx context.Context, items []domain.OrderItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(&items, 50).Error
}

// FindByOrderID returns all items for an order.
func (r *orderItemGormRepo) FindByOrderID(ctx context.Context, orderID string) ([]domain.OrderItem, error) {
	oid, err := parseUUID(orderID)
	if err != nil {
		return nil, err
	}
	var rows []domain.OrderItem
	err = r.db.WithContext(ctx).Where("order_id = ?", oid).Order("created_at ASC").Find(&rows).Error
	return rows, err
}

func scopeVendor(vendorID uuid.UUID) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("order_items.vendor_id = ?", vendorID)
	}
}

func scopeItemFulfillmentStatus(st string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if strings.TrimSpace(st) == "" {
			return db
		}
		return db.Where("order_items.status = ?", strings.TrimSpace(st))
	}
}

func scopeItemDateRange(start, end string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if start != "" {
			if t, err := time.Parse("2006-01-02", start); err == nil {
				db = db.Where("order_items.created_at >= ?", t.UTC())
			}
		}
		if end != "" {
			if t, err := time.Parse("2006-01-02", end); err == nil {
				db = db.Where("order_items.created_at < ?", t.UTC().Add(24*time.Hour))
			}
		}
		return db
	}
}

// FindByVendorID lists items for a vendor with pagination (preloads Order for list DTO).
func (r *orderItemGormRepo) FindByVendorID(ctx context.Context, vendorID string, q dto.ListVendorOrderItemsQuery) ([]domain.OrderItem, int64, error) {
	vid, err := parseUUID(vendorID)
	if err != nil {
		return nil, 0, err
	}
	page := q.Page
	if page < 1 {
		page = 1
	}
	limit := q.Limit
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	scopes := []func(*gorm.DB) *gorm.DB{
		scopeVendor(vid),
		scopeItemFulfillmentStatus(q.FulfillmentStatus),
		scopeItemDateRange(q.StartDate, q.EndDate),
	}

	var total int64
	if err := r.db.WithContext(ctx).Model(&domain.OrderItem{}).Scopes(scopes...).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.OrderItem
	err = r.db.WithContext(ctx).Model(&domain.OrderItem{}).
		Scopes(scopes...).
		Preload("Order").
		Order("order_items.created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// UpdateFulfillment updates item-level fulfillment fields.
func (r *orderItemGormRepo) UpdateFulfillment(ctx context.Context, id string, status domain.OrderItemStatus, trackingNumber *string, shippedAt *time.Time) error {
	iid, err := parseUUID(id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	updates := map[string]interface{}{
		"status":     string(status),
		"updated_at": now,
	}
	if trackingNumber != nil {
		updates["tracking_number"] = *trackingNumber
	}
	if shippedAt != nil {
		updates["shipped_at"] = *shippedAt
	} else if status == domain.OrderItemStatusShipped {
		updates["shipped_at"] = now
	}
	return r.db.WithContext(ctx).Model(&domain.OrderItem{}).
		Where("id = ?", iid).
		Updates(updates).Error
}

// UpdateDelivered sets item delivered state.
func (r *orderItemGormRepo) UpdateDelivered(ctx context.Context, id string) error {
	iid, err := parseUUID(id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&domain.OrderItem{}).
		Where("id = ?", iid).
		Updates(map[string]interface{}{
			"status":       string(domain.OrderItemStatusDelivered),
			"delivered_at": now,
			"updated_at":   now,
		}).Error
}

// FindByID returns a single order item (optionally preload Order in service if needed).
func (r *orderItemGormRepo) FindByID(ctx context.Context, id string) (*domain.OrderItem, error) {
	iid, err := parseUUID(id)
	if err != nil {
		return nil, err
	}
	var it domain.OrderItem
	err = r.db.WithContext(ctx).Preload("Order").Where("id = ?", iid).First(&it).Error
	if err != nil {
		return nil, err
	}
	return &it, nil
}
