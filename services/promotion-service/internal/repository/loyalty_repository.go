package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// LoyaltyRepository defines persistence operations for loyalty accounts and transactions.
type LoyaltyRepository interface {
	FindOrCreateAccount(ctx context.Context, userID uuid.UUID) (*domain.LoyaltyAccount, error)
	UpdateAccount(ctx context.Context, acc *domain.LoyaltyAccount) error
	CreateTransaction(ctx context.Context, tx *domain.LoyaltyTransaction) error
	GetRecentTransactions(ctx context.Context, userID uuid.UUID, limit int) ([]domain.LoyaltyTransaction, error)
}

type loyaltyRepository struct {
	db *gorm.DB
}

// NewLoyaltyRepository returns a LoyaltyRepository backed by the given *gorm.DB.
func NewLoyaltyRepository(db *gorm.DB) LoyaltyRepository {
	return &loyaltyRepository{db: db}
}

// FindOrCreateAccount upserts a LoyaltyAccount for the given user.
// If the account already exists it is returned unchanged; otherwise a new one is
// created with BRONZE tier and zero balances.
func (r *loyaltyRepository) FindOrCreateAccount(ctx context.Context, userID uuid.UUID) (*domain.LoyaltyAccount, error) {
	now := time.Now().UTC()
	acc := domain.LoyaltyAccount{
		ID:              uuid.New(),
		UserID:          userID,
		TotalPoints:     0,
		AvailablePoints: 0,
		LifetimePoints:  0,
		Tier:            domain.TierBronze,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	// ON CONFLICT (user_id) DO NOTHING — return the existing row either way.
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoNothing: true,
		}).
		Create(&acc).Error
	if err != nil {
		return nil, err
	}

	// After the upsert, read back the authoritative row (may be the pre-existing one).
	var existing domain.LoyaltyAccount
	err = r.db.WithContext(ctx).Where("user_id = ?", userID).First(&existing).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Extremely unlikely after the create above, but handle defensively.
			return nil, errors.New("loyalty account not found after upsert")
		}
		return nil, err
	}
	return &existing, nil
}

func (r *loyaltyRepository) UpdateAccount(ctx context.Context, acc *domain.LoyaltyAccount) error {
	return r.db.WithContext(ctx).Save(acc).Error
}

func (r *loyaltyRepository) CreateTransaction(ctx context.Context, tx *domain.LoyaltyTransaction) error {
	return r.db.WithContext(ctx).Create(tx).Error
}

// GetRecentTransactions returns the most recent loyalty transactions for a user,
// ordered newest-first, capped at the given limit.
func (r *loyaltyRepository) GetRecentTransactions(ctx context.Context, userID uuid.UUID, limit int) ([]domain.LoyaltyTransaction, error) {
	if limit <= 0 {
		limit = 10
	}
	var txs []domain.LoyaltyTransaction
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&txs).Error
	if err != nil {
		return nil, err
	}
	return txs, nil
}
