package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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

var vvTypeToDBMap = map[string]string{
	"percentage":    "percentage",
	"fixed_amount":  "fixed_amount",
	"free_shipping": "free_shipping",
}

var vvTypeFromDBMap = map[string]string{
	"percentage":    "percentage",
	"fixed_amount":  "fixed_amount",
	"free_shipping": "free_shipping",
}

var vvApplicableToDBMap = map[string]string{
	"all_products":      "all_products",
	"specific_products": "specific_products",
}

var vvApplicableFromDBMap = map[string]string{
	"all_products":      "all_products",
	"specific_products": "specific_products",
}

var vvStatusFromDBMap = map[string]string{
	"active":   "active",
	"disabled": "disabled",
	"expired":  "expired",
}

type vendorVoucherService struct {
	repo       repository.VendorVoucherRepository
	usageRepo  repository.VendorVoucherUsageRepository
	couponRepo repository.CouponRepository
	publisher  event.Publisher
	logger     *zap.Logger
}

func NewVendorVoucherService(
	repo repository.VendorVoucherRepository,
	usageRepo repository.VendorVoucherUsageRepository,
	couponRepo repository.CouponRepository,
	publisher event.Publisher,
	logger *zap.Logger,
) VendorVoucherService {
	return &vendorVoucherService{
		repo:       repo,
		usageRepo:  usageRepo,
		couponRepo: couponRepo,
		publisher:  publisher,
		logger:     logger,
	}
}

// --- Create ---

func (s *vendorVoucherService) Create(ctx context.Context, vendorID uuid.UUID, req *dto.CreateVendorVoucherRequest) (*dto.VendorVoucherResponse, error) {
	dbType, ok := vvTypeToDBMap[req.Type]
	if !ok {
		return nil, newPromoError(ErrCodeVVInvalidRequest, "invalid voucher type")
	}

	// Validate percentage range
	if req.Type == "percentage" {
		if req.Value < 1 || req.Value > 99 {
			return nil, newPromoError(ErrCodeVVPercentageRange, "percentage must be between 1 and 99")
		}
		if req.MaxDiscount == nil {
			return nil, newPromoError(ErrCodeVVMaxDiscountRequired, "max_discount is required for percentage type")
		}
	}

	// Validate dates
	if !req.EndDate.After(req.StartDate) {
		return nil, newPromoError(ErrCodeVVInvalidDates, "endDate must be after startDate")
	}

	// Validate specific products
	dbApplicable, ok := vvApplicableToDBMap[req.ApplicableTo]
	if !ok {
		return nil, newPromoError(ErrCodeVVInvalidRequest, "invalid applicable_to value")
	}
	if req.ApplicableTo == "specific_products" && len(req.ProductIDs) == 0 {
		return nil, newPromoError(ErrCodeVVProductsRequired, "product_ids required for specific_products")
	}

	// Generate code if empty
	code := strings.TrimSpace(strings.ToUpper(req.Code))
	if code == "" {
		var err error
		code, err = generateVoucherCode("VCH")
		if err != nil {
			return nil, err
		}
	}

	// Check code uniqueness across vendor_vouchers table
	existing, err := s.repo.FindByCode(ctx, code)
	if err != nil {
		s.logger.Error("find by code in vendor_vouchers", zap.Error(err))
		return nil, err
	}
	if existing != nil {
		return nil, newPromoError(ErrCodeVVCodeExists, "voucher code already exists")
	}

	// Check code uniqueness across coupons table (globally unique)
	existingCoupon, err := s.couponRepo.FindByCode(ctx, code)
	if err != nil {
		s.logger.Error("find by code in coupons", zap.Error(err))
		return nil, err
	}
	if existingCoupon != nil {
		return nil, newPromoError(ErrCodeVVCodeExists, "voucher code already exists")
	}

	now := time.Now().UTC()
	usagePerUser := 1
	if req.UsagePerUser != nil {
		usagePerUser = *req.UsagePerUser
	}
	minOrderValue := 0.0
	if req.MinOrderValue != nil {
		minOrderValue = *req.MinOrderValue
	}
	isPublic := true
	if req.IsPublic != nil {
		isPublic = *req.IsPublic
	}

	v := &domain.VendorVoucher{
		ID:            uuid.New(),
		VendorID:      vendorID,
		Code:          code,
		Name:          req.Name,
		Description:   req.Description,
		Type:          dbType,
		Value:         req.Value,
		MaxDiscount:   req.MaxDiscount,
		MinOrderValue: minOrderValue,
		ApplicableTo:  dbApplicable,
		UsageLimit:    req.UsageLimit,
		UsageCount:    0,
		UsagePerUser:  usagePerUser,
		StartDate:     req.StartDate,
		EndDate:       req.EndDate,
		Status:        "active",
		IsPublic:      isPublic,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.Create(ctx, v); err != nil {
		s.logger.Error("create vendor voucher", zap.Error(err))
		return nil, err
	}

	// Save product associations
	if req.ApplicableTo == "specific_products" && len(req.ProductIDs) > 0 {
		if err := s.repo.ReplaceProducts(ctx, v.ID, req.ProductIDs); err != nil {
			s.logger.Error("save voucher products", zap.Error(err))
			return nil, err
		}
	}

	_ = s.publisher.Publish(ctx, event.PromotionCreated, map[string]any{
		"type":      "vendor_voucher",
		"voucherId": v.ID.String(),
		"vendorId":  vendorID.String(),
		"code":      code,
	})

	return s.mapToResponse(ctx, v), nil
}

// --- List ---

func (s *vendorVoucherService) List(ctx context.Context, vendorID uuid.UUID, q *dto.ListVendorVouchersQuery) (*dto.VendorVoucherListResponse, error) {
	statusDB := ""
	if q.Status != "" {
		statusDB = strings.ToLower(q.Status)
	}

	filter := repository.VendorVoucherFilter{
		VendorID:  vendorID,
		Page:      q.Page,
		Limit:     q.Limit,
		Status:    statusDB,
		Search:    q.Search,
		SortBy:    q.SortBy,
		SortOrder: q.SortOrder,
	}

	vouchers, total, err := s.repo.List(ctx, filter)
	if err != nil {
		s.logger.Error("list vendor vouchers", zap.Error(err))
		return nil, err
	}

	items := make([]dto.VendorVoucherResponse, 0, len(vouchers))
	for i := range vouchers {
		items = append(items, *s.mapToResponse(ctx, &vouchers[i]))
	}

	page := q.Page
	if page < 1 {
		page = 1
	}
	limit := q.Limit
	if limit < 1 {
		limit = 20
	}

	return &dto.VendorVoucherListResponse{
		Vouchers: items,
		Pagination: dto.Pagination{
			Page:       page,
			Limit:      limit,
			TotalItems: int(total),
			TotalPages: int(math.Ceil(float64(total) / float64(limit))),
		},
	}, nil
}

// --- GetByID ---

func (s *vendorVoucherService) GetByID(ctx context.Context, vendorID, voucherID uuid.UUID) (*dto.VendorVoucherResponse, error) {
	v, err := s.repo.FindByID(ctx, voucherID)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, newPromoError(ErrCodeVVNotFound, "vendor voucher not found")
	}
	if v.VendorID != vendorID {
		return nil, newPromoError(ErrCodeVVNotOwner, "voucher does not belong to this vendor")
	}
	return s.mapToResponse(ctx, v), nil
}

// --- Update ---

func (s *vendorVoucherService) Update(ctx context.Context, vendorID, voucherID uuid.UUID, req *dto.UpdateVendorVoucherRequest) (*dto.VendorVoucherResponse, error) {
	v, err := s.repo.FindByID(ctx, voucherID)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, newPromoError(ErrCodeVVNotFound, "vendor voucher not found")
	}
	if v.VendorID != vendorID {
		return nil, newPromoError(ErrCodeVVNotOwner, "voucher does not belong to this vendor")
	}
	if v.Status != "active" {
		return nil, newPromoError(ErrCodeVVCannotUpdate, "cannot update expired or disabled voucher")
	}

	if req.Name != nil {
		v.Name = *req.Name
	}
	if req.Description != nil {
		v.Description = req.Description
	}
	if req.MaxDiscount != nil {
		v.MaxDiscount = req.MaxDiscount
	}
	if req.MinOrderValue != nil {
		v.MinOrderValue = *req.MinOrderValue
	}
	if req.UsageLimit != nil {
		v.UsageLimit = req.UsageLimit
	}
	if req.UsagePerUser != nil {
		v.UsagePerUser = *req.UsagePerUser
	}
	if req.EndDate != nil {
		if !req.EndDate.After(time.Now().UTC()) {
			return nil, newPromoError(ErrCodeVVEndDatePast, "new endDate must be in the future")
		}
		v.EndDate = *req.EndDate
	}
	if req.IsPublic != nil {
		v.IsPublic = *req.IsPublic
	}

	v.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, v); err != nil {
		s.logger.Error("update vendor voucher", zap.Error(err))
		return nil, err
	}

	if req.ProductIDs != nil {
		if err := s.repo.ReplaceProducts(ctx, v.ID, *req.ProductIDs); err != nil {
			s.logger.Error("update voucher products", zap.Error(err))
			return nil, err
		}
	}

	_ = s.publisher.Publish(ctx, event.PromotionUpdated, map[string]any{
		"type":      "vendor_voucher",
		"voucherId": v.ID.String(),
		"vendorId":  vendorID.String(),
	})

	return s.mapToResponse(ctx, v), nil
}

// --- Delete ---

func (s *vendorVoucherService) Delete(ctx context.Context, vendorID, voucherID uuid.UUID) error {
	v, err := s.repo.FindByID(ctx, voucherID)
	if err != nil {
		return err
	}
	if v == nil {
		return newPromoError(ErrCodeVVNotFound, "vendor voucher not found")
	}
	if v.VendorID != vendorID {
		return newPromoError(ErrCodeVVNotOwner, "voucher does not belong to this vendor")
	}

	if err := s.repo.Delete(ctx, voucherID); err != nil {
		s.logger.Error("delete vendor voucher", zap.Error(err))
		return err
	}

	_ = s.publisher.Publish(ctx, event.PromotionUpdated, map[string]any{
		"type":      "vendor_voucher",
		"voucherId": voucherID.String(),
		"vendorId":  vendorID.String(),
		"action":    "disabled",
	})

	return nil
}

// --- GetStatistics ---

func (s *vendorVoucherService) GetStatistics(ctx context.Context, vendorID, voucherID uuid.UUID) (*dto.VendorVoucherStatisticsResponse, error) {
	v, err := s.repo.FindByID(ctx, voucherID)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, newPromoError(ErrCodeVVNotFound, "vendor voucher not found")
	}
	if v.VendorID != vendorID {
		return nil, newPromoError(ErrCodeVVNotOwner, "voucher does not belong to this vendor")
	}

	totalUsage, totalDiscount, avgDiscount, totalOrderValue, avgOrderValue, uniqueUsers, err := s.usageRepo.GetStatsByVoucher(ctx, voucherID)
	if err != nil {
		return nil, err
	}

	dailyStats, err := s.usageRepo.GetDailyStats(ctx, voucherID, v.StartDate, v.EndDate)
	if err != nil {
		return nil, err
	}

	usageByDate := make([]dto.VendorVoucherDaily, 0, len(dailyStats))
	for _, d := range dailyStats {
		usageByDate = append(usageByDate, dto.VendorVoucherDaily{
			Date:     d.Date,
			Count:    d.Redemptions,
			Discount: d.Discount,
		})
	}

	var remaining *int
	if v.UsageLimit != nil {
		r := *v.UsageLimit - v.UsageCount
		remaining = &r
	}

	return &dto.VendorVoucherStatisticsResponse{
		VoucherID:          voucherID.String(),
		Code:               v.Code,
		TotalUsage:         totalUsage,
		UniqueUsers:        uniqueUsers,
		TotalDiscountGiven: totalDiscount,
		TotalOrderValue:    totalOrderValue,
		AverageDiscount:    avgDiscount,
		AverageOrderValue:  avgOrderValue,
		RemainingUsage:     remaining,
		UsageByDate:        usageByDate,
	}, nil
}

// --- ListPublic ---

func (s *vendorVoucherService) ListPublic(ctx context.Context, vendorID uuid.UUID, page, limit int) ([]dto.VendorVoucherPublicResponse, int64, error) {
	vouchers, total, err := s.repo.ListPublicByVendorSlug(ctx, vendorID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	items := make([]dto.VendorVoucherPublicResponse, 0, len(vouchers))
	for _, v := range vouchers {
		items = append(items, dto.VendorVoucherPublicResponse{
			ID:            v.ID.String(),
			Code:          v.Code,
			Name:          v.Name,
			Description:   v.Description,
			Type:          vvTypeFromDBMap[v.Type],
			Value:         v.Value,
			MaxDiscount:   v.MaxDiscount,
			MinOrderValue: v.MinOrderValue,
			ApplicableTo:  vvApplicableFromDBMap[v.ApplicableTo],
			StartDate:     v.StartDate,
			EndDate:       v.EndDate,
		})
	}
	return items, total, nil
}

// --- Validate ---

func (s *vendorVoucherService) Validate(ctx context.Context, userID uuid.UUID, req *dto.ValidateVendorVoucherRequest) (*dto.ValidateVendorVoucherResponse, error) {
	v, err := s.repo.FindByCode(ctx, strings.ToUpper(strings.TrimSpace(req.Code)))
	if err != nil {
		return nil, err
	}
	if v == nil {
		return &dto.ValidateVendorVoucherResponse{Valid: false, Reason: "VOUCHER_NOT_FOUND", Message: "Kode voucher tidak ditemukan"}, nil
	}

	vendorID, err := uuid.Parse(req.VendorID)
	if err != nil {
		return &dto.ValidateVendorVoucherResponse{Valid: false, Reason: "WRONG_VENDOR", Message: "Invalid vendor ID"}, nil
	}
	if v.VendorID != vendorID {
		return &dto.ValidateVendorVoucherResponse{Valid: false, Reason: "WRONG_VENDOR", Message: "Voucher bukan milik vendor ini"}, nil
	}

	now := time.Now().UTC()
	if v.Status == "disabled" {
		return &dto.ValidateVendorVoucherResponse{Valid: false, Reason: "VOUCHER_DISABLED", Message: "Voucher sudah dinonaktifkan"}, nil
	}
	if v.Status == "expired" || now.After(v.EndDate) {
		return &dto.ValidateVendorVoucherResponse{Valid: false, Reason: "VOUCHER_EXPIRED", Message: "Voucher sudah expired"}, nil
	}
	if now.Before(v.StartDate) {
		return &dto.ValidateVendorVoucherResponse{Valid: false, Reason: "VOUCHER_NOT_STARTED", Message: "Voucher belum berlaku"}, nil
	}
	if v.UsageLimit != nil && v.UsageCount >= *v.UsageLimit {
		return &dto.ValidateVendorVoucherResponse{Valid: false, Reason: "VOUCHER_LIMIT_REACHED", Message: "Kuota voucher sudah habis"}, nil
	}

	// Check per-user usage limit
	userCount, err := s.usageRepo.CountByUserAndVoucher(ctx, userID, v.ID)
	if err != nil {
		return nil, err
	}
	if int(userCount) >= v.UsagePerUser {
		return &dto.ValidateVendorVoucherResponse{Valid: false, Reason: "VOUCHER_USER_LIMIT", Message: "User sudah pakai voucher ini sebanyak batas"}, nil
	}

	// Calculate applicable subtotal
	applicableSubtotal := 0.0
	var applicableProductIDs map[uuid.UUID]bool

	if v.ApplicableTo == "specific_products" {
		productIDs, err := s.repo.GetProductIDs(ctx, v.ID)
		if err != nil {
			return nil, err
		}
		applicableProductIDs = make(map[uuid.UUID]bool, len(productIDs))
		for _, pid := range productIDs {
			applicableProductIDs[pid] = true
		}
	}

	for _, item := range req.CartItems {
		if applicableProductIDs != nil {
			if !applicableProductIDs[item.ProductID] {
				continue
			}
		}
		applicableSubtotal += item.Price * float64(item.Quantity)
	}

	if applicableSubtotal == 0 {
		return &dto.ValidateVendorVoucherResponse{Valid: false, Reason: "NO_APPLICABLE_PRODUCTS", Message: "Tidak ada produk yang berlaku untuk voucher ini"}, nil
	}
	if applicableSubtotal < v.MinOrderValue {
		return &dto.ValidateVendorVoucherResponse{
			Valid:   false,
			Reason:  "MIN_ORDER_NOT_MET",
			Message: "Minimum pembelian belum terpenuhi",
		}, nil
	}

	// Calculate discount
	discount := s.calculateDiscount(v, applicableSubtotal)

	pubResp := &dto.VendorVoucherPublicResponse{
		ID:            v.ID.String(),
		Code:          v.Code,
		Name:          v.Name,
		Description:   v.Description,
		Type:          vvTypeFromDBMap[v.Type],
		Value:         v.Value,
		MaxDiscount:   v.MaxDiscount,
		MinOrderValue: v.MinOrderValue,
		ApplicableTo:  vvApplicableFromDBMap[v.ApplicableTo],
		StartDate:     v.StartDate,
		EndDate:       v.EndDate,
	}

	return &dto.ValidateVendorVoucherResponse{
		Valid:              true,
		Voucher:            pubResp,
		ApplicableSubtotal: applicableSubtotal,
		DiscountAmount:     discount,
	}, nil
}

// --- Apply ---

func (s *vendorVoucherService) Apply(ctx context.Context, req *dto.ApplyVendorVoucherRequest) (*dto.ApplyVendorVoucherResponse, error) {
	voucherID, err := uuid.Parse(req.VoucherID)
	if err != nil {
		return nil, newPromoError(ErrCodeVVInvalidRequest, "invalid voucher ID")
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, newPromoError(ErrCodeVVInvalidRequest, "invalid user ID")
	}
	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, newPromoError(ErrCodeVVInvalidRequest, "invalid order ID")
	}
	vendorID, err := uuid.Parse(req.VendorID)
	if err != nil {
		return nil, newPromoError(ErrCodeVVInvalidRequest, "invalid vendor ID")
	}

	v, err := s.repo.FindByID(ctx, voucherID)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, newPromoError(ErrCodeVVNotFound, "vendor voucher not found")
	}
	if v.VendorID != vendorID {
		return nil, newPromoError(ErrCodeVVNotOwner, "voucher does not belong to this vendor")
	}
	if v.Status != "active" {
		return nil, newPromoError(ErrCodeVVDisabled, "voucher is not active")
	}

	now := time.Now().UTC()
	if now.After(v.EndDate) {
		return nil, newPromoError(ErrCodeVVExpired, "voucher has expired")
	}
	if now.Before(v.StartDate) {
		return nil, newPromoError(ErrCodeVVNotStarted, "voucher has not started yet")
	}
	if v.UsageLimit != nil && v.UsageCount >= *v.UsageLimit {
		return nil, newPromoError(ErrCodeVVUsageLimit, "voucher usage limit reached")
	}

	userCount, err := s.usageRepo.CountByUserAndVoucher(ctx, userID, voucherID)
	if err != nil {
		return nil, err
	}
	if int(userCount) >= v.UsagePerUser {
		return nil, newPromoError(ErrCodeVVUserLimit, "user has reached voucher usage limit")
	}

	// Marshal applied products
	appliedJSON := domain.JSON("[]")
	if len(req.AppliedProducts) > 0 {
		if b, err := json.Marshal(req.AppliedProducts); err == nil {
			appliedJSON = domain.JSON(b)
		}
	}

	usage := &domain.VendorVoucherUsage{
		ID:              uuid.New(),
		VoucherID:       voucherID,
		UserID:          userID,
		OrderID:         orderID,
		VendorID:        vendorID,
		DiscountAmount:  req.DiscountAmount,
		OrderValue:      req.OrderValue,
		AppliedProducts: appliedJSON,
		UsedAt:          now,
		CreatedAt:       now,
	}

	if err := s.usageRepo.Create(ctx, usage); err != nil {
		s.logger.Error("create vendor voucher usage", zap.Error(err))
		return nil, err
	}

	_ = s.publisher.Publish(ctx, event.PromotionRedeemed, map[string]any{
		"type":           "vendor_voucher",
		"voucherId":      voucherID.String(),
		"vendorId":       vendorID.String(),
		"userId":         userID.String(),
		"orderId":        orderID.String(),
		"discountAmount": req.DiscountAmount,
	})

	var remaining *int
	if v.UsageLimit != nil {
		r := *v.UsageLimit - v.UsageCount - 1
		remaining = &r
	}

	return &dto.ApplyVendorVoucherResponse{
		Applied:        true,
		UsageID:        usage.ID.String(),
		VoucherID:      voucherID.String(),
		OrderID:        orderID.String(),
		DiscountAmount: req.DiscountAmount,
		RemainingUsage: remaining,
		AppliedAt:      now,
	}, nil
}

// --- Revert ---

func (s *vendorVoucherService) Revert(ctx context.Context, req *dto.RevertVendorVoucherRequest) (*dto.RevertVendorVoucherResponse, error) {
	voucherID, err := uuid.Parse(req.VoucherID)
	if err != nil {
		return nil, newPromoError(ErrCodeVVInvalidRequest, "invalid voucher ID")
	}
	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, newPromoError(ErrCodeVVInvalidRequest, "invalid order ID")
	}

	if err := s.usageRepo.DeleteByOrderAndVoucher(ctx, orderID, voucherID); err != nil {
		s.logger.Error("revert vendor voucher usage", zap.Error(err))
		return nil, err
	}

	_ = s.publisher.Publish(ctx, event.PromotionReverted, map[string]any{
		"type":      "vendor_voucher",
		"voucherId": voucherID.String(),
		"orderId":   orderID.String(),
	})

	return &dto.RevertVendorVoucherResponse{
		Reverted:   true,
		VoucherID:  voucherID.String(),
		OrderID:    orderID.String(),
		RevertedAt: time.Now().UTC(),
	}, nil
}

// --- Helpers ---

func (s *vendorVoucherService) calculateDiscount(v *domain.VendorVoucher, subtotal float64) float64 {
	switch v.Type {
	case "percentage":
		discount := subtotal * v.Value / 100
		if v.MaxDiscount != nil && discount > *v.MaxDiscount {
			discount = *v.MaxDiscount
		}
		return math.Round(discount*100) / 100
	case "fixed_amount":
		if v.Value > subtotal {
			return subtotal
		}
		return v.Value
	case "free_shipping":
		// Free shipping value is handled at checkout level
		return 0
	default:
		return 0
	}
}

func (s *vendorVoucherService) mapToResponse(ctx context.Context, v *domain.VendorVoucher) *dto.VendorVoucherResponse {
	var productIDs []string
	if v.ApplicableTo == "specific_products" {
		if len(v.Products) > 0 {
			for _, p := range v.Products {
				productIDs = append(productIDs, p.ProductID.String())
			}
		} else {
			ids, _ := s.repo.GetProductIDs(ctx, v.ID)
			for _, id := range ids {
				productIDs = append(productIDs, id.String())
			}
		}
	}

	apiType := vvTypeFromDBMap[v.Type]
	if apiType == "" {
		apiType = v.Type
	}
	apiApplicable := vvApplicableFromDBMap[v.ApplicableTo]
	if apiApplicable == "" {
		apiApplicable = v.ApplicableTo
	}
	apiStatus := vvStatusFromDBMap[v.Status]
	if apiStatus == "" {
		apiStatus = v.Status
	}

	return &dto.VendorVoucherResponse{
		ID:            v.ID.String(),
		VendorID:      v.VendorID.String(),
		Code:          v.Code,
		Name:          v.Name,
		Description:   v.Description,
		Type:          apiType,
		Value:         v.Value,
		MaxDiscount:   v.MaxDiscount,
		MinOrderValue: v.MinOrderValue,
		ApplicableTo:  apiApplicable,
		ProductIDs:    productIDs,
		UsageLimit:    v.UsageLimit,
		UsageCount:    v.UsageCount,
		UsagePerUser:  v.UsagePerUser,
		StartDate:     v.StartDate,
		EndDate:       v.EndDate,
		Status:        apiStatus,
		IsPublic:      v.IsPublic,
		CreatedAt:     v.CreatedAt,
		UpdatedAt:     v.UpdatedAt,
	}
}

func generateVoucherCode(prefix string) (string, error) {
	bytes := make([]byte, 4)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return prefix + "-" + strings.ToUpper(hex.EncodeToString(bytes)), nil
}
