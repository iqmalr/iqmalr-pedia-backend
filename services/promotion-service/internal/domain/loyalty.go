package domain

import (
	"time"

	"github.com/google/uuid"
)

type LoyaltyAccount struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex" json:"userId"`
	TotalPoints     int        `gorm:"type:integer;not null;default:0" json:"totalPoints"`
	AvailablePoints int        `gorm:"type:integer;not null;default:0" json:"availablePoints"`
	LifetimePoints  int        `gorm:"type:integer;not null;default:0" json:"lifetimePoints"`
	Tier            string     `gorm:"type:loyalty_tier;not null;default:'BRONZE'" json:"tier"`
	TierUpdatedAt   *time.Time `gorm:"type:timestamptz" json:"tierUpdatedAt,omitempty"`
	CreatedAt       time.Time  `gorm:"type:timestamptz;not null" json:"createdAt"`
	UpdatedAt       time.Time  `gorm:"type:timestamptz;not null" json:"updatedAt"`
}

func (LoyaltyAccount) TableName() string { return "loyalty_accounts" }

type LoyaltyTransaction struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID       uuid.UUID  `gorm:"type:uuid;not null" json:"userId"`
	Type         string     `gorm:"type:loyalty_transaction_type;not null" json:"type"`
	Points       int        `gorm:"type:integer;not null" json:"points"`
	BalanceAfter int        `gorm:"type:integer;not null" json:"balanceAfter"`
	OrderID      *uuid.UUID `gorm:"type:uuid" json:"orderId,omitempty"`
	Description  *string    `gorm:"type:text" json:"description,omitempty"`
	ExpiresAt    *time.Time `gorm:"type:timestamptz" json:"expiresAt,omitempty"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;not null" json:"createdAt"`
}

func (LoyaltyTransaction) TableName() string { return "loyalty_transactions" }

// Tier thresholds
const (
	TierBronze   = "BRONZE"
	TierSilver   = "SILVER"
	TierGold     = "GOLD"
	TierPlatinum = "PLATINUM"

	TierSilverThreshold   = 2500
	TierGoldThreshold     = 5000
	TierPlatinumThreshold = 10000

	PointsPerUnit        = 1000  // 1 point per Rp 1,000
	MinRedeemPoints      = 100
	PointsToIDR          = 10    // 1 point = Rp 10 (100 points = Rp 1,000)
	PointsExpiryMonths   = 12
)

func TierForPoints(lifetimePoints int) string {
	switch {
	case lifetimePoints >= TierPlatinumThreshold:
		return TierPlatinum
	case lifetimePoints >= TierGoldThreshold:
		return TierGold
	case lifetimePoints >= TierSilverThreshold:
		return TierSilver
	default:
		return TierBronze
	}
}

func TierMultiplier(tier string) float64 {
	switch tier {
	case TierPlatinum:
		return 2.0
	case TierGold:
		return 1.5
	case TierSilver:
		return 1.25
	default:
		return 1.0
	}
}
