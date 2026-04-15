package service

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/repository"
	"go.uber.org/zap"
)

// couponTypeToDB maps API enum values to DB enum values.
// DB uses lowercase; API contract uses SCREAMING_SNAKE_CASE.
var couponTypeToDBMap = map[string]string{
	"PERCENTAGE":    "percentage",
	"FIXED_AMOUNT":  "fixed",
	"FREE_SHIPPING": "shipping",
	"BUY_X_GET_Y":   "bogo",
}

// couponTypeFromDB maps DB enum values to API enum values.
var couponTypeFromDBMap = map[string]string{
	"percentage": "PERCENTAGE",
	"fixed":      "FIXED_AMOUNT",
	"shipping":   "FREE_SHIPPING",
	"bogo":       "BUY_X_GET_Y",
}

// applicableTypeToDBMap maps API applicable type to DB enum.
var applicableTypeToDBMap = map[string]string{
	"ALL":        "all",
	"PRODUCTS":   "products",
	"CATEGORIES": "categories",
	"VENDORS":    "vendors",
}

type couponService struct {
	couponRepo      repository.CouponRepository
	couponUsageRepo repository.CouponUsageRepository
	publisher       event.Publisher
	logger          *zap.Logger
}

// NewCouponService constructs a CouponService with the provided dependencies.
func NewCouponService(
	couponRepo repository.CouponRepository,
	couponUsageRepo repository.CouponUsageRepository,
	publisher event.Publisher,
	logger *zap.Logger,
) CouponService {
	return &couponService{
		couponRepo:      couponRepo,
		couponUsageRepo: couponUsageRepo,
		publisher:       publisher,
		logger:          logger,
	}
}

// --- Create ---

func (s *couponService) Create(ctx context.Context, req *dto.CreateCouponRequest, createdBy uuid.UUID) (*dto.CouponResponse, error) {
	dbType, ok := couponTypeToDBMap[req.Type]
	if !ok {
		dbType = "percentage"
	}

	dbApplicableType := "all"
	if req.ApplicableTo != nil {
		if mapped, ok := applicableTypeToDBMap[req.ApplicableTo.Type]; ok {
			dbApplicableType = mapped
		}
	}

	now := time.Now().UTC()
	status := "draft"
	if req.IsActive != nil && *req.IsActive {
		status = "active"
		if now.Before(req.StartDate) {
			status = "scheduled"
		}
	}

	isActive := false
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	usagePerUser := 1
	if req.UsagePerUser != nil {
		usagePerUser = *req.UsagePerUser
	}

	minOrderValue := 0.0
	if req.MinPurchase != nil {
		minOrderValue = *req.MinPurchase
	}

	applicableIDsJSON := domain.JSON("[]")
	if req.ApplicableTo != nil {
		ids := buildApplicableIDs(req.ApplicableTo)
		if b, err := json.Marshal(ids); err == nil {
			applicableIDsJSON = domain.JSON(b)
		}
	}

	paymentMethodsJSON := domain.JSON("[]")
	if len(req.PaymentMethods) > 0 {
		if b, err := json.Marshal(req.PaymentMethods); err == nil {
			paymentMethodsJSON = domain.JSON(b)
		}
	}

	c := &domain.Coupon{
		ID:                       uuid.New(),
		Code:                     strings.ToUpper(req.Code),
		Name:                     req.Name,
		Description:              req.Description,
		Type:                     dbType,
		Value:                    req.Value,
		MaxDiscount:              req.MaxDiscount,
		MinOrderValue:            minOrderValue,
		UsageLimit:               req.UsageLimit,
		UsageCount:               0,
		UsagePerUser:             usagePerUser,
		ApplicableType:           dbApplicableType,
		ApplicableIDs:            applicableIDsJSON,
		StartDate:                req.StartDate,
		EndDate:                  req.EndDate,
		Status:                   status,
		IsFirstPurchase:          req.FirstPurchaseOnly,
		IsStackable:              req.Stackable,
		ApplicablePaymentMethods: paymentMethodsJSON,
		CreatedBy:                &createdBy,
		CreatedAt:                now,
		UpdatedAt:                now,
	}

	if err := s.couponRepo.Create(ctx, c); err != nil {
		s.logger.Error("coupon create failed", zap.Error(err))
		return nil, err
	}

	_ = s.publisher.Publish(ctx, event.PromotionCreated, map[string]any{
		"promotionId": c.ID.String(),
		"type":        "coupon",
		"code":        c.Code,
	})

	return s.mapCouponToResponse(c, isActive), nil
}

// --- List ---

func (s *couponService) List(ctx context.Context, q *dto.ListCouponsQuery) (*dto.ListCouponsResponse, error) {
	filter := repository.CouponFilter{
		Page:   q.Page,
		Limit:  q.Limit,
		Status: q.Status,
		Search: q.Search,
		Sort:   mapSortParam(q.Sort),
	}
	if q.Type != "" {
		if mapped, ok := couponTypeToDBMap[q.Type]; ok {
			filter.Type = mapped
		} else {
			filter.Type = q.Type
		}
	}
	if q.StartDate != "" {
		if t, err := time.Parse("2006-01-02", q.StartDate); err == nil {
			filter.StartDate = &t
		}
	}
	if q.EndDate != "" {
		if t, err := time.Parse("2006-01-02", q.EndDate); err == nil {
			filter.EndDate = &t
		}
	}

	coupons, total, err := s.couponRepo.List(ctx, filter)
	if err != nil {
		s.logger.Error("coupon list failed", zap.Error(err))
		return nil, err
	}

	active, scheduled, expired, inactive, err := s.couponRepo.CountByStatus(ctx)
	if err != nil {
		s.logger.Warn("coupon count by status failed", zap.Error(err))
	}

	items := make([]dto.CouponListItem, 0, len(coupons))
	for _, c := range coupons {
		items = append(items, dto.CouponListItem{
			PromotionID: c.ID.String(),
			Name:        c.Name,
			Code:        c.Code,
			Type:        couponTypeFromDB(c.Type),
			Value:       c.Value,
			UsageLimit:  c.UsageLimit,
			UsedCount:   c.UsageCount,
			StartDate:   c.StartDate,
			EndDate:     c.EndDate,
			IsActive:    c.Status == "active",
			Status:      c.Status,
		})
	}

	limit := q.Limit
	if limit < 1 {
		limit = 20
	}
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.ListCouponsResponse{
		Promotions: items,
		Pagination: dto.Pagination{
			Page:       q.Page,
			Limit:      limit,
			TotalItems: int(total),
			TotalPages: totalPages,
		},
		Summary: dto.CouponStatusSummary{
			Active:    active,
			Scheduled: scheduled,
			Expired:   expired,
			Inactive:  inactive,
		},
	}, nil
}

// --- GetByID ---

func (s *couponService) GetByID(ctx context.Context, id uuid.UUID) (*dto.CouponResponse, error) {
	c, err := s.couponRepo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("coupon find by id failed", zap.String("id", id.String()), zap.Error(err))
		return nil, err
	}
	if c == nil {
		return nil, newPromoError(ErrCodeCouponNotFound, "coupon not found")
	}
	return s.mapCouponToResponse(c, c.Status == "active"), nil
}

// --- Update ---

func (s *couponService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateCouponRequest) (*dto.CouponResponse, error) {
	c, err := s.couponRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, newPromoError(ErrCodeCouponNotFound, "coupon not found")
	}

	if req.Name != nil {
		c.Name = *req.Name
	}
	if req.Description != nil {
		c.Description = req.Description
	}
	if req.EndDate != nil {
		c.EndDate = *req.EndDate
	}
	if req.UsageLimit != nil {
		c.UsageLimit = req.UsageLimit
	}
	if req.IsActive != nil {
		if *req.IsActive {
			c.Status = "active"
		} else {
			c.Status = "inactive"
		}
	}
	c.UpdatedAt = time.Now().UTC()

	if err := s.couponRepo.Update(ctx, c); err != nil {
		s.logger.Error("coupon update failed", zap.String("id", id.String()), zap.Error(err))
		return nil, err
	}

	_ = s.publisher.Publish(ctx, event.PromotionUpdated, map[string]any{
		"promotionId": c.ID.String(),
		"type":        "coupon",
		"code":        c.Code,
	})

	return s.mapCouponToResponse(c, c.Status == "active"), nil
}

// --- Delete ---

func (s *couponService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.couponRepo.Delete(ctx, id)
}

// --- Validate ---

// Validate applies all 10 validation rules from the API contract in order.
func (s *couponService) Validate(ctx context.Context, req *dto.ValidateCouponRequest) (*dto.ValidateCouponResponse, error) {
	// Rule 1: code existence and active status
	c, err := s.couponRepo.FindByCode(ctx, strings.ToUpper(req.Code))
	if err != nil {
		return nil, err
	}
	if c == nil {
		return &dto.ValidateCouponResponse{
			Valid:   false,
			Message: "coupon not found",
		}, newPromoError(ErrCodeCouponNotFound, "coupon not found")
	}
	if c.Status == "inactive" || c.Status == "draft" {
		return &dto.ValidateCouponResponse{Valid: false, Message: "coupon is not active"},
			newPromoError(ErrCodeCouponInactive, "coupon is not active")
	}

	now := time.Now().UTC()

	// Rule 2: date range
	if now.Before(c.StartDate) {
		return &dto.ValidateCouponResponse{Valid: false, Message: "coupon has not started yet"},
			newPromoError(ErrCodeCouponNotStarted, "coupon has not started yet")
	}
	if now.After(c.EndDate) {
		return &dto.ValidateCouponResponse{Valid: false, Message: "coupon has expired"},
			newPromoError(ErrCodeCouponExpired, "coupon has expired")
	}

	// Rule 3: total usage limit
	if c.UsageLimit != nil && c.UsageCount >= *c.UsageLimit {
		return &dto.ValidateCouponResponse{Valid: false, Message: "coupon usage limit reached"},
			newPromoError(ErrCodeUsageLimitReached, "coupon usage limit reached")
	}

	// Rule 4: per-user usage limit
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, err
	}
	userUsageCount, err := s.couponUsageRepo.CountByUserAndCoupon(ctx, userID, c.ID)
	if err != nil {
		return nil, err
	}
	if int(userUsageCount) >= c.UsagePerUser {
		return &dto.ValidateCouponResponse{Valid: false, Message: "you have reached the usage limit for this coupon"},
			newPromoError(ErrCodeUserLimitReached, "per-user usage limit reached")
	}

	// Rule 5: minimum purchase
	if req.Subtotal < c.MinOrderValue {
		return &dto.ValidateCouponResponse{
			Valid:   false,
			Message: "minimum purchase amount not met",
			Summary: &dto.OrderSummary{Subtotal: req.Subtotal, ShippingCost: req.ShippingCost},
		}, newPromoError(ErrCodeMinPurchaseNotMet, "minimum purchase amount not met",
			map[string]any{"minPurchase": c.MinOrderValue, "subtotal": req.Subtotal})
	}

	// Rule 6: applicable products / categories
	if c.ApplicableType != "all" {
		if !isCartApplicable(c, req.CartItems) {
			return &dto.ValidateCouponResponse{Valid: false, Message: "coupon is not applicable to the items in your cart"},
				newPromoError(ErrCodeProductNotApplicable, "coupon not applicable to cart items")
		}
	}

	// Rule 7: customer segment — stub (pass through)

	// Rule 8: first purchase requirement
	if c.IsFirstPurchase && !req.IsNewCustomer {
		return &dto.ValidateCouponResponse{Valid: false, Message: "coupon is valid for first purchase only"},
			newPromoError(ErrCodeFirstPurchaseRequired, "coupon is for first-time customers only")
	}

	// Rule 9: payment method
	if len(req.PaymentMethod) > 0 {
		allowed := extractStringSlice(c.ApplicablePaymentMethods)
		if len(allowed) > 0 && !containsString(allowed, req.PaymentMethod) {
			return &dto.ValidateCouponResponse{Valid: false, Message: "coupon is not valid for the selected payment method"},
				newPromoError(ErrCodePaymentMethodInvalid, "payment method not applicable")
		}
	}

	// Rule 10: stackability — stub (pass through)

	// Calculate discount
	discountAmount := calculateDiscount(c, req.Subtotal, req.ShippingCost)

	// Build applicable items for response
	applicableItems := buildApplicableItems(c, req.CartItems, discountAmount)

	apiType := couponTypeFromDB(c.Type)

	remainingUsage := 0
	if c.UsageLimit != nil {
		remainingUsage = *c.UsageLimit - c.UsageCount
	}

	return &dto.ValidateCouponResponse{
		Valid: true,
		Promotion: &dto.ValidatePromoInfo{
			PromotionID: c.ID.String(),
			Name:        c.Name,
			Code:        c.Code,
			Type:        apiType,
			Value:       c.Value,
		},
		Discount: &dto.DiscountInfo{
			Type:             apiType,
			Value:            c.Value,
			CalculatedAmount: discountAmount,
			MaxDiscount:      c.MaxDiscount,
			AppliedAmount:    discountAmount,
			AppliedTo:        mapApplicableType(c.ApplicableType),
		},
		ApplicableItems: applicableItems,
		Summary: &dto.OrderSummary{
			Subtotal:     req.Subtotal,
			Discount:     discountAmount,
			ShippingCost: req.ShippingCost,
			Total:        math.Max(0, req.Subtotal-discountAmount+req.ShippingCost),
		},
		RemainingUsage: remainingUsage,
		Message:        "coupon is valid",
	}, nil
}

// --- Apply ---

func (s *couponService) Apply(ctx context.Context, req *dto.ApplyCouponRequest) (*dto.ApplyCouponResponse, error) {
	couponID, err := uuid.Parse(req.PromotionID)
	if err != nil {
		return nil, err
	}
	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, err
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, err
	}

	c, err := s.couponRepo.FindByID(ctx, couponID)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, newPromoError(ErrCodeCouponNotFound, "coupon not found")
	}

	// Build applied products JSON
	appliedProductsJSON := domain.JSON("[]")
	if len(req.AppliedItems) > 0 {
		if b, err := json.Marshal(req.AppliedItems); err == nil {
			appliedProductsJSON = domain.JSON(b)
		}
	}

	now := time.Now().UTC()
	usage := &domain.CouponUsage{
		ID:             uuid.New(),
		CouponID:       couponID,
		UserID:         userID,
		OrderID:        orderID,
		DiscountAmount: req.DiscountAmount,
		OrderValue:     0, // caller may not provide; safe default
		AppliedProducts: appliedProductsJSON,
		UsedAt:         now,
		CreatedAt:      now,
	}

	if err := s.couponUsageRepo.Create(ctx, usage); err != nil {
		s.logger.Error("coupon usage create failed", zap.Error(err))
		return nil, err
	}

	// Increment usage count on the coupon
	c.UsageCount++
	c.UpdatedAt = now
	if err := s.couponRepo.Update(ctx, c); err != nil {
		s.logger.Warn("coupon usage_count increment failed", zap.String("couponId", couponID.String()), zap.Error(err))
	}

	remainingUsage := 0
	if c.UsageLimit != nil {
		remainingUsage = *c.UsageLimit - c.UsageCount
	}

	_ = s.publisher.Publish(ctx, event.PromotionRedeemed, map[string]any{
		"usageId":     usage.ID.String(),
		"couponId":    couponID.String(),
		"orderId":     orderID.String(),
		"userId":      userID.String(),
		"discount":    req.DiscountAmount,
	})

	// Publish depleted event if usage limit is now reached
	if c.UsageLimit != nil && c.UsageCount >= *c.UsageLimit {
		_ = s.publisher.Publish(ctx, event.PromotionDepleted, map[string]any{
			"couponId": couponID.String(),
			"code":     c.Code,
		})
	}

	return &dto.ApplyCouponResponse{
		Applied:        true,
		UsageID:        usage.ID.String(),
		PromotionID:    couponID.String(),
		OrderID:        orderID.String(),
		UserID:         userID.String(),
		DiscountAmount: req.DiscountAmount,
		RemainingUsage: remainingUsage,
		AppliedAt:      now,
	}, nil
}

// --- Revert ---

func (s *couponService) Revert(ctx context.Context, req *dto.RevertCouponRequest) (*dto.RevertCouponResponse, error) {
	usageID, err := uuid.Parse(req.UsageID)
	if err != nil {
		return nil, err
	}
	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, err
	}

	usage, err := s.couponUsageRepo.FindByID(ctx, usageID)
	if err != nil {
		return nil, err
	}
	if usage == nil {
		return nil, newPromoError(ErrCodeCouponNotFound, "coupon usage record not found")
	}

	if err := s.couponUsageRepo.DeleteByOrderAndCoupon(ctx, orderID, usage.CouponID); err != nil {
		s.logger.Error("coupon usage delete failed", zap.Error(err))
		return nil, err
	}

	c, err := s.couponRepo.FindByID(ctx, usage.CouponID)
	if err == nil && c != nil {
		if c.UsageCount > 0 {
			c.UsageCount--
		}
		c.UpdatedAt = time.Now().UTC()
		if updateErr := s.couponRepo.Update(ctx, c); updateErr != nil {
			s.logger.Warn("coupon usage_count decrement failed", zap.Error(updateErr))
		}
	}

	restoredUsage := 0
	if c != nil && c.UsageLimit != nil {
		restoredUsage = *c.UsageLimit - c.UsageCount
	}

	now := time.Now().UTC()
	_ = s.publisher.Publish(ctx, event.PromotionReverted, map[string]any{
		"usageId":  usageID.String(),
		"couponId": usage.CouponID.String(),
		"orderId":  orderID.String(),
		"reason":   req.Reason,
	})

	return &dto.RevertCouponResponse{
		Reverted:      true,
		UsageID:       usageID.String(),
		PromotionID:   usage.CouponID.String(),
		RestoredUsage: restoredUsage,
		RevertedAt:    now,
	}, nil
}

// --- GetStatistics ---

func (s *couponService) GetStatistics(ctx context.Context, id uuid.UUID, q *dto.PromotionStatisticsQuery) (*dto.PromotionStatisticsResponse, error) {
	c, err := s.couponRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, newPromoError(ErrCodeCouponNotFound, "coupon not found")
	}

	totalRedemptions, totalDiscount, avgDiscount, uniqueUsers, err := s.couponUsageRepo.GetStatsByCoupon(ctx, id)
	if err != nil {
		s.logger.Error("get stats by coupon failed", zap.Error(err))
		return nil, err
	}

	// Parse date range for daily stats
	startDate := c.StartDate
	endDate := c.EndDate
	if q.StartDate != "" {
		if t, err := time.Parse("2006-01-02", q.StartDate); err == nil {
			startDate = t
		}
	}
	if q.EndDate != "" {
		if t, err := time.Parse("2006-01-02", q.EndDate); err == nil {
			endDate = t
		}
	}

	dailyStats, err := s.couponUsageRepo.GetDailyStats(ctx, id, startDate, endDate)
	if err != nil {
		s.logger.Warn("get daily stats failed", zap.Error(err))
		dailyStats = nil
	}

	redemptionByDay := make([]dto.DayRedemption, 0, len(dailyStats))
	for _, d := range dailyStats {
		redemptionByDay = append(redemptionByDay, dto.DayRedemption{
			Date:        d.Date,
			Redemptions: d.Redemptions,
			Discount:    d.Discount,
		})
	}

	avgOrderValue := 0.0
	if totalRedemptions > 0 {
		avgOrderValue = totalDiscount / float64(totalRedemptions)
	}

	return &dto.PromotionStatisticsResponse{
		PromotionID: id.String(),
		Name:        c.Name,
		Period: dto.PeriodInfo{
			Start: startDate.Format("2006-01-02"),
			End:   endDate.Format("2006-01-02"),
		},
		Overview: dto.StatOverview{
			TotalRedemptions:  totalRedemptions,
			TotalDiscount:     totalDiscount,
			TotalOrders:       totalRedemptions,
			TotalOrderValue:   totalDiscount,
			AverageOrderValue: avgOrderValue,
			AverageDiscount:   avgDiscount,
		},
		RedemptionByDay: redemptionByDay,
		UserSegments: dto.UserSegmentStat{
			NewCustomers:      0,
			ExistingCustomers: uniqueUsers,
		},
		ConversionRate: 0,
	}, nil
}

func (s *couponService) GetUsageAggregate(ctx context.Context, q *dto.UsageAggregateQuery) (*dto.UsageAggregateResponse, error) {
	now := time.Now().UTC()
	start := now.AddDate(0, -1, 0) // default: last 30 days
	end := now

	if q.From != "" {
		if t, err := time.Parse("2006-01-02", q.From); err == nil {
			start = t
		}
	}
	if q.To != "" {
		if t, err := time.Parse("2006-01-02", q.To); err == nil {
			end = t.Add(24 * time.Hour) // inclusive end date
		}
	}

	aggs, err := s.couponUsageRepo.GetUsageAggregate(ctx, start, end)
	if err != nil {
		s.logger.Error("get usage aggregate failed", zap.Error(err))
		return nil, err
	}

	items := make([]dto.UsageAggregateItem, 0, len(aggs))
	for _, a := range aggs {
		items = append(items, dto.UsageAggregateItem{
			CouponID:      a.CouponID.String(),
			Code:          a.Code,
			Name:          a.Name,
			Redemptions:   a.Redemptions,
			UniqueUsers:   a.UniqueUsers,
			DiscountTotal: a.DiscountTotal,
			OrderRevenue:  a.OrderRevenue,
		})
	}

	return &dto.UsageAggregateResponse{
		Coupons: items,
		Period: dto.PeriodInfo{
			Start: start.Format("2006-01-02"),
			End:   end.Format("2006-01-02"),
		},
	}, nil
}

// --- Helpers ---

func (s *couponService) mapCouponToResponse(c *domain.Coupon, isActive bool) *dto.CouponResponse {
	return &dto.CouponResponse{
		PromotionID:       c.ID.String(),
		Name:              c.Name,
		Code:              c.Code,
		Description:       c.Description,
		Type:              couponTypeFromDB(c.Type),
		Value:             c.Value,
		MaxDiscount:       c.MaxDiscount,
		MinPurchase:       c.MinOrderValue,
		UsageLimit:        c.UsageLimit,
		UsedCount:         c.UsageCount,
		UsagePerUser:      c.UsagePerUser,
		StartDate:         c.StartDate,
		EndDate:           c.EndDate,
		FirstPurchaseOnly: c.IsFirstPurchase,
		Stackable:         c.IsStackable,
		IsActive:          isActive,
		Status:            c.Status,
		CreatedAt:         c.CreatedAt,
		UpdatedAt:         c.UpdatedAt,
	}
}

func couponTypeFromDB(dbType string) string {
	if v, ok := couponTypeFromDBMap[dbType]; ok {
		return v
	}
	return strings.ToUpper(dbType)
}

func mapSortParam(sort string) string {
	switch sort {
	case "-createdAt", "":
		return "created_at DESC"
	case "createdAt":
		return "created_at ASC"
	case "-endDate":
		return "end_date DESC"
	case "endDate":
		return "end_date ASC"
	default:
		return "created_at DESC"
	}
}

func mapApplicableType(dbType string) string {
	switch dbType {
	case "products":
		return "PRODUCTS"
	case "categories":
		return "CATEGORIES"
	case "vendors":
		return "VENDORS"
	default:
		return "ALL"
	}
}

// calculateDiscount computes the discount amount based on coupon type.
func calculateDiscount(c *domain.Coupon, subtotal, shippingCost float64) float64 {
	switch c.Type {
	case "percentage":
		discount := subtotal * c.Value / 100
		if c.MaxDiscount != nil && discount > *c.MaxDiscount {
			discount = *c.MaxDiscount
		}
		return discount
	case "fixed":
		if c.Value > subtotal {
			return subtotal
		}
		return c.Value
	case "shipping":
		return shippingCost
	case "bogo":
		// BUY_X_GET_Y: stub
		return 0
	default:
		return 0
	}
}

// isCartApplicable checks whether at least one cart item matches the coupon scope.
func isCartApplicable(c *domain.Coupon, items []dto.CartItem) bool {
	if len(items) == 0 {
		return false
	}
	applicableIDs := extractStringSlice(c.ApplicableIDs)
	if len(applicableIDs) == 0 {
		return true // no restriction configured
	}

	for _, item := range items {
		switch c.ApplicableType {
		case "products":
			if containsString(applicableIDs, item.ProductID.String()) {
				return true
			}
		case "categories":
			if containsString(applicableIDs, item.CategoryID) {
				return true
			}
		case "vendors":
			if containsString(applicableIDs, item.VendorID) {
				return true
			}
		}
	}
	return false
}

// buildApplicableItems returns per-item discount breakdown.
func buildApplicableItems(c *domain.Coupon, items []dto.CartItem, totalDiscount float64) []dto.ApplicableItemInfo {
	if len(items) == 0 || totalDiscount == 0 {
		return nil
	}
	// Distribute discount proportionally across items.
	var subtotal float64
	for _, item := range items {
		subtotal += item.Price * float64(item.Quantity)
	}
	if subtotal == 0 {
		return nil
	}

	result := make([]dto.ApplicableItemInfo, 0, len(items))
	for _, item := range items {
		lineTotal := item.Price * float64(item.Quantity)
		itemDiscount := totalDiscount * (lineTotal / subtotal)
		result = append(result, dto.ApplicableItemInfo{
			ProductID:      item.ProductID,
			OriginalPrice:  item.Price,
			DiscountAmount: itemDiscount,
			FinalPrice:     math.Max(0, item.Price-itemDiscount/float64(item.Quantity)),
		})
	}
	return result
}

// buildApplicableIDs collapses all ID slices from the ApplicableTo request into a
// single flat []string for storage in the JSONB column.
func buildApplicableIDs(a *dto.ApplicableToRequest) []string {
	var ids []string
	for _, id := range a.ProductIDs {
		ids = append(ids, id.String())
	}
	for _, id := range a.CategoryIDs {
		ids = append(ids, id.String())
	}
	for _, id := range a.VendorIDs {
		ids = append(ids, id.String())
	}
	for _, id := range a.BrandIDs {
		ids = append(ids, id.String())
	}
	return ids
}

// extractStringSlice deserializes a domain.JSON column into []string.
func extractStringSlice(j domain.JSON) []string {
	var result []string
	_ = json.Unmarshal([]byte(j), &result)
	return result
}

// containsString performs a case-insensitive membership check.
func containsString(slice []string, val string) bool {
	lower := strings.ToLower(val)
	for _, s := range slice {
		if strings.ToLower(s) == lower {
			return true
		}
	}
	return false
}
