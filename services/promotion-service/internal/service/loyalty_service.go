package service

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/repository"
	"go.uber.org/zap"
)

type loyaltyService struct {
	repo      repository.LoyaltyRepository
	publisher event.Publisher
	logger    *zap.Logger
}

// NewLoyaltyService constructs a LoyaltyService with the provided dependencies.
func NewLoyaltyService(
	repo repository.LoyaltyRepository,
	publisher event.Publisher,
	logger *zap.Logger,
) LoyaltyService {
	return &loyaltyService{
		repo:      repo,
		publisher: publisher,
		logger:    logger,
	}
}

// --- Earn ---

// Earn calculates points from the purchase amount, applies tier multiplier and any
// additional multiplier from the request, updates the loyalty account, creates a
// transaction record, and publishes relevant events.
func (s *loyaltyService) Earn(ctx context.Context, req *dto.EarnPointsRequest) (*dto.EarnPointsResponse, error) {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, err
	}
	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, err
	}

	acc, err := s.repo.FindOrCreateAccount(ctx, userID)
	if err != nil {
		s.logger.Error("loyalty find or create account failed", zap.String("userId", req.UserID), zap.Error(err))
		return nil, err
	}

	multiplier := req.Multiplier
	if multiplier <= 0 {
		multiplier = 1.0
	}
	tierMult := domain.TierMultiplier(acc.Tier)

	// points = floor(amount / PointsPerUnit * tierMultiplier * multiplier)
	rawPoints := (req.Amount / float64(domain.PointsPerUnit)) * tierMult * multiplier
	pointsEarned := int(math.Floor(rawPoints))
	if pointsEarned < 0 {
		pointsEarned = 0
	}

	previousTier := acc.Tier
	now := time.Now().UTC()

	acc.TotalPoints += pointsEarned
	acc.AvailablePoints += pointsEarned
	acc.LifetimePoints += pointsEarned

	newTier := domain.TierForPoints(acc.LifetimePoints)
	if newTier != previousTier {
		acc.Tier = newTier
		acc.TierUpdatedAt = &now
	}
	acc.UpdatedAt = now

	if err := s.repo.UpdateAccount(ctx, acc); err != nil {
		s.logger.Error("loyalty account update failed", zap.String("userId", req.UserID), zap.Error(err))
		return nil, err
	}

	description := "Points earned from order"
	expiresAt := now.AddDate(0, domain.PointsExpiryMonths, 0)
	tx := &domain.LoyaltyTransaction{
		ID:           uuid.New(),
		UserID:       userID,
		Type:         "earn",
		Points:       pointsEarned,
		BalanceAfter: acc.AvailablePoints,
		OrderID:      &orderID,
		Description:  &description,
		ExpiresAt:    &expiresAt,
		CreatedAt:    now,
	}
	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		s.logger.Warn("loyalty transaction record failed", zap.Error(err))
	}

	_ = s.publisher.Publish(ctx, event.LoyaltyPointsEarned, map[string]any{
		"userId":       req.UserID,
		"orderId":      req.OrderID,
		"pointsEarned": pointsEarned,
		"totalPoints":  acc.TotalPoints,
		"tier":         acc.Tier,
	})

	if newTier != previousTier {
		_ = s.publisher.Publish(ctx, event.LoyaltyTierUpgraded, map[string]any{
			"userId":       req.UserID,
			"previousTier": previousTier,
			"newTier":      newTier,
		})
	}

	resp := &dto.EarnPointsResponse{
		UserID:       req.UserID,
		OrderID:      req.OrderID,
		PointsEarned: pointsEarned,
		TotalPoints:  acc.AvailablePoints,
		Tier:         acc.Tier,
		EarnedAt:     now,
	}

	// Compute next tier info
	nextTier, requiredPoints := nextTierInfo(acc.LifetimePoints)
	if nextTier != "" {
		pointsNeeded := requiredPoints - acc.LifetimePoints
		resp.NextTier = &nextTier
		resp.PointsToNextTier = &pointsNeeded
	}

	return resp, nil
}

// --- Redeem ---

// Redeem deducts points from a user's available balance, creates a transaction record,
// and publishes the LoyaltyPointsRedeemed event.
func (s *loyaltyService) Redeem(ctx context.Context, userID uuid.UUID, req *dto.RedeemPointsRequest) (*dto.RedeemPointsResponse, error) {
	if req.Points < domain.MinRedeemPoints {
		return nil, newPromoError(ErrCodeInsufficientPoints,
			"minimum redemption is 100 points",
			map[string]any{"minPoints": domain.MinRedeemPoints, "requested": req.Points})
	}

	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, err
	}

	acc, err := s.repo.FindOrCreateAccount(ctx, userID)
	if err != nil {
		s.logger.Error("loyalty account fetch failed", zap.String("userId", userID.String()), zap.Error(err))
		return nil, err
	}

	if acc.AvailablePoints < req.Points {
		return nil, newPromoError(ErrCodeInsufficientPoints, "insufficient loyalty points",
			map[string]any{"available": acc.AvailablePoints, "requested": req.Points})
	}

	discountValue := float64(req.Points) * float64(domain.PointsToIDR)

	now := time.Now().UTC()
	acc.AvailablePoints -= req.Points
	acc.TotalPoints -= req.Points
	acc.UpdatedAt = now

	if err := s.repo.UpdateAccount(ctx, acc); err != nil {
		s.logger.Error("loyalty account update failed after redeem", zap.Error(err))
		return nil, err
	}

	description := "Points redeemed for discount"
	tx := &domain.LoyaltyTransaction{
		ID:           uuid.New(),
		UserID:       userID,
		Type:         "redeem",
		Points:       -req.Points,
		BalanceAfter: acc.AvailablePoints,
		OrderID:      &orderID,
		Description:  &description,
		CreatedAt:    now,
	}
	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		s.logger.Warn("loyalty redeem transaction record failed", zap.Error(err))
	}

	_ = s.publisher.Publish(ctx, event.LoyaltyPointsRedeemed, map[string]any{
		"userId":          userID.String(),
		"orderId":         req.OrderID,
		"pointsRedeemed":  req.Points,
		"discountValue":   discountValue,
		"remainingPoints": acc.AvailablePoints,
	})

	return &dto.RedeemPointsResponse{
		UserID:          userID.String(),
		OrderID:         req.OrderID,
		PointsRedeemed:  req.Points,
		DiscountValue:   discountValue,
		RemainingPoints: acc.AvailablePoints,
		RedeemedAt:      now,
	}, nil
}

// --- GetBalance ---

func (s *loyaltyService) GetBalance(ctx context.Context, userID uuid.UUID) (*dto.LoyaltyBalanceResponse, error) {
	acc, err := s.repo.FindOrCreateAccount(ctx, userID)
	if err != nil {
		s.logger.Error("loyalty balance fetch failed", zap.String("userId", userID.String()), zap.Error(err))
		return nil, err
	}

	recentTxs, err := s.repo.GetRecentTransactions(ctx, userID, 10)
	if err != nil {
		s.logger.Warn("loyalty recent transactions fetch failed", zap.Error(err))
	}

	history := make([]dto.HistoryItem, 0, len(recentTxs))
	for _, tx := range recentTxs {
		desc := ""
		if tx.Description != nil {
			desc = *tx.Description
		}
		history = append(history, dto.HistoryItem{
			Type:        tx.Type,
			Points:      tx.Points,
			Description: desc,
			Date:        tx.CreatedAt,
		})
	}

	tierBenefits := buildTierBenefits(acc.Tier)

	resp := &dto.LoyaltyBalanceResponse{
		UserID: userID.String(),
		Points: dto.PointsInfo{
			Available: acc.AvailablePoints,
			Pending:   0, // no pending concept in current domain
			Total:     acc.TotalPoints,
		},
		Tier: dto.TierInfo{
			Current:  acc.Tier,
			Benefits: tierBenefits,
		},
		History: history,
	}

	// Next tier info
	nextTierName, requiredPoints := nextTierInfo(acc.LifetimePoints)
	if nextTierName != "" {
		pointsNeeded := requiredPoints - acc.LifetimePoints
		progress := 0.0
		prevThreshold := prevTierThreshold(acc.Tier)
		span := requiredPoints - prevThreshold
		if span > 0 {
			earned := acc.LifetimePoints - prevThreshold
			progress = math.Min(100, math.Round((float64(earned)/float64(span))*100*100)/100)
		}
		resp.NextTier = &dto.NextTierInfo{
			Name:           nextTierName,
			RequiredPoints: requiredPoints,
			PointsNeeded:   pointsNeeded,
			Progress:       progress,
		}
	}

	return resp, nil
}

// --- Helpers ---

// nextTierInfo returns the name and required lifetime points for the next tier above the
// current lifetime point total. Returns empty string when already at PLATINUM.
func nextTierInfo(lifetimePoints int) (tierName string, requiredPoints int) {
	switch {
	case lifetimePoints < domain.TierSilverThreshold:
		return domain.TierSilver, domain.TierSilverThreshold
	case lifetimePoints < domain.TierGoldThreshold:
		return domain.TierGold, domain.TierGoldThreshold
	case lifetimePoints < domain.TierPlatinumThreshold:
		return domain.TierPlatinum, domain.TierPlatinumThreshold
	default:
		return "", 0
	}
}

// prevTierThreshold returns the lifetime-point threshold at which the current tier
// began, for progress percentage calculation.
func prevTierThreshold(tier string) int {
	switch tier {
	case domain.TierSilver:
		return domain.TierSilverThreshold
	case domain.TierGold:
		return domain.TierGoldThreshold
	case domain.TierPlatinum:
		return domain.TierPlatinumThreshold
	default:
		return 0
	}
}

// buildTierBenefits returns the static benefits description for a given tier.
func buildTierBenefits(tier string) dto.TierBenefits {
	switch tier {
	case domain.TierPlatinum:
		return dto.TierBenefits{
			PointsMultiplier:      2.0,
			FreeShippingThreshold: 0,
			ExclusivePromos:       true,
			BirthdayBonus:         500,
		}
	case domain.TierGold:
		return dto.TierBenefits{
			PointsMultiplier:      1.5,
			FreeShippingThreshold: 100000,
			ExclusivePromos:       true,
			BirthdayBonus:         250,
		}
	case domain.TierSilver:
		return dto.TierBenefits{
			PointsMultiplier:      1.25,
			FreeShippingThreshold: 200000,
			ExclusivePromos:       false,
			BirthdayBonus:         100,
		}
	default: // BRONZE
		return dto.TierBenefits{
			PointsMultiplier:      1.0,
			FreeShippingThreshold: 300000,
			ExclusivePromos:       false,
			BirthdayBonus:         50,
		}
	}
}
