package repository

import (
	"context"
	"time"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"gorm.io/gorm"
)

// StockReservationRepository persists stock_reservations rows.
type StockReservationRepository interface {
	CreateBatch(ctx context.Context, reservations []domain.StockReservation) error
	ReleaseBySessionID(ctx context.Context, sessionID string) error
	FindExpiredReservations(ctx context.Context) ([]domain.StockReservation, error)
}

type stockReservationGormRepo struct {
	db *gorm.DB
}

// NewStockReservationRepository constructs a StockReservationRepository.
func NewStockReservationRepository(db *gorm.DB) StockReservationRepository {
	return &stockReservationGormRepo{db: db}
}

func (r *stockReservationGormRepo) CreateBatch(ctx context.Context, reservations []domain.StockReservation) error {
	if len(reservations) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&reservations).Error
}

func (r *stockReservationGormRepo) ReleaseBySessionID(ctx context.Context, sessionID string) error {
	sid, err := parseUUID(sessionID)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&domain.StockReservation{}).
		Where("checkout_session_id = ? AND released = ?", sid, false).
		Updates(map[string]interface{}{
			"released": true,
		}).Error
}

func (r *stockReservationGormRepo) FindExpiredReservations(ctx context.Context) ([]domain.StockReservation, error) {
	var rows []domain.StockReservation
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).
		Where("released = ? AND expires_at < ?", false, now).
		Find(&rows).Error
	return rows, err
}
