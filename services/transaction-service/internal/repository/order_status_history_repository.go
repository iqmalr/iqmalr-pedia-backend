package repository

import (
	"context"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"gorm.io/gorm"
)

// OrderStatusHistoryRepository persists order status audit rows.
type OrderStatusHistoryRepository interface {
	WithTx(tx *gorm.DB) OrderStatusHistoryRepository
	Create(ctx context.Context, history *domain.OrderStatusHistory) error
	FindByOrderID(ctx context.Context, orderID string) ([]domain.OrderStatusHistory, error)
}

type orderHistoryGormRepo struct {
	db *gorm.DB
}

// NewOrderStatusHistoryRepository constructs an OrderStatusHistoryRepository backed by GORM.
func NewOrderStatusHistoryRepository(db *gorm.DB) OrderStatusHistoryRepository {
	return &orderHistoryGormRepo{db: db}
}

// WithTx returns a repository using the given transaction.
func (r *orderHistoryGormRepo) WithTx(tx *gorm.DB) OrderStatusHistoryRepository {
	if tx == nil {
		return r
	}
	return &orderHistoryGormRepo{db: tx}
}

// Create inserts one history row.
func (r *orderHistoryGormRepo) Create(ctx context.Context, history *domain.OrderStatusHistory) error {
	return r.db.WithContext(ctx).Create(history).Error
}

// FindByOrderID returns history rows for an order ordered by time.
func (r *orderHistoryGormRepo) FindByOrderID(ctx context.Context, orderID string) ([]domain.OrderStatusHistory, error) {
	oid, err := parseUUID(orderID)
	if err != nil {
		return nil, err
	}
	var rows []domain.OrderStatusHistory
	err = r.db.WithContext(ctx).
		Where("order_id = ?", oid).
		Order("created_at ASC").
		Find(&rows).Error
	return rows, err
}
