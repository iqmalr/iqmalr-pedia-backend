package dto

import "time"

// --- Requests ---

type EarnPointsRequest struct {
	UserID     string  `json:"userId" binding:"required"`
	OrderID    string  `json:"orderId" binding:"required"`
	Amount     float64 `json:"amount" binding:"required,gt=0"`
	Multiplier float64 `json:"multiplier"`
}

type RedeemPointsRequest struct {
	Points  int    `json:"points" binding:"required,gt=0"`
	OrderID string `json:"orderId" binding:"required"`
}

// --- Responses ---

type EarnPointsResponse struct {
	UserID          string    `json:"userId"`
	OrderID         string    `json:"orderId"`
	PointsEarned    int       `json:"pointsEarned"`
	TotalPoints     int       `json:"totalPoints"`
	Tier            string    `json:"tier"`
	NextTier        *string   `json:"nextTier,omitempty"`
	PointsToNextTier *int     `json:"pointsToNextTier,omitempty"`
	EarnedAt        time.Time `json:"earnedAt"`
}

type RedeemPointsResponse struct {
	UserID          string    `json:"userId"`
	OrderID         string    `json:"orderId"`
	PointsRedeemed  int       `json:"pointsRedeemed"`
	DiscountValue   float64   `json:"discountValue"`
	RemainingPoints int       `json:"remainingPoints"`
	RedeemedAt      time.Time `json:"redeemedAt"`
}

type LoyaltyBalanceResponse struct {
	UserID   string       `json:"userId"`
	Points   PointsInfo   `json:"points"`
	Tier     TierInfo     `json:"tier"`
	NextTier *NextTierInfo `json:"nextTier,omitempty"`
	History  []HistoryItem `json:"history"`
}

type PointsInfo struct {
	Available int `json:"available"`
	Pending   int `json:"pending"`
	Total     int `json:"total"`
}

type TierInfo struct {
	Current  string      `json:"current"`
	Benefits TierBenefits `json:"benefits"`
}

type TierBenefits struct {
	PointsMultiplier        float64 `json:"pointsMultiplier"`
	FreeShippingThreshold   float64 `json:"freeShippingThreshold"`
	ExclusivePromos         bool    `json:"exclusivePromos"`
	BirthdayBonus           int     `json:"birthdayBonus"`
}

type NextTierInfo struct {
	Name           string  `json:"name"`
	RequiredPoints int     `json:"requiredPoints"`
	PointsNeeded   int     `json:"pointsNeeded"`
	Progress       float64 `json:"progress"`
}

type HistoryItem struct {
	Type        string    `json:"type"`
	Points      int       `json:"points"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
}
