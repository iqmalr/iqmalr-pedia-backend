package service

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/repository"
	"go.uber.org/zap"
)

const (
	voucherCodeSuffixLen  = 6
	voucherCodeCharset    = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

// voucherTypeToDBMap maps API enum values to DB enum values.
var voucherTypeToDBMap = map[string]string{
	"PERCENTAGE":    "percentage",
	"FIXED_AMOUNT":  "fixed",
	"FREE_SHIPPING": "shipping",
	"CASHBACK":      "cashback",
}

// voucherTypeFromDBMap maps DB enum values to API enum values.
var voucherTypeFromDBMap = map[string]string{
	"percentage": "PERCENTAGE",
	"fixed":      "FIXED_AMOUNT",
	"shipping":   "FREE_SHIPPING",
	"cashback":   "CASHBACK",
}

type voucherService struct {
	repo      repository.VoucherRepository
	publisher event.Publisher
	logger    *zap.Logger
}

// NewVoucherService constructs a VoucherService with the provided dependencies.
func NewVoucherService(
	repo repository.VoucherRepository,
	publisher event.Publisher,
	logger *zap.Logger,
) VoucherService {
	return &voucherService{
		repo:      repo,
		publisher: publisher,
		logger:    logger,
	}
}

// --- CreateBatch ---

func (s *voucherService) CreateBatch(ctx context.Context, req *dto.CreateVoucherBatchRequest, createdBy uuid.UUID) (*dto.VoucherBatchResponse, error) {
	dbType, ok := voucherTypeToDBMap[req.Type]
	if !ok {
		dbType = "percentage"
	}

	now := time.Now().UTC()
	expiresAt := now.AddDate(0, 0, req.ExpiryDays)

	// Generate unique codes: PREFIX-XXXXXX
	generated := make(map[string]struct{}, req.Quantity)
	codes := make([]string, 0, req.Quantity)
	for len(codes) < req.Quantity {
		suffix := randomAlphanumeric(voucherCodeSuffixLen)
		code := fmt.Sprintf("%s-%s", strings.ToUpper(req.Prefix), suffix)
		if _, exists := generated[code]; !exists {
			generated[code] = struct{}{}
			codes = append(codes, code)
		}
	}

	batchID := uuid.New()
	vouchers := make([]domain.Voucher, 0, req.Quantity)
	// System-level vouchers have no specific user until assigned — use a nil-equivalent
	// placeholder. The Voucher domain requires a non-null UserID, so we use a zero UUID
	// as a sentinel for "unassigned batch vouchers".
	systemUserID := uuid.Nil

	var notes *string
	if req.Notes != nil {
		notes = req.Notes
	}

	for _, code := range codes {
		vouchers = append(vouchers, domain.Voucher{
			ID:            uuid.New(),
			Code:          code,
			UserID:        systemUserID,
			Name:          fmt.Sprintf("%s voucher", req.Prefix),
			Description:   notes,
			Type:          dbType,
			Value:         req.Value,
			MinOrderValue: req.MinPurchase,
			Source:        "batch",
			SourceRefID:   &batchID,
			StartDate:     now,
			EndDate:       expiresAt,
			Status:        "active",
			CreatedBy:     &createdBy,
			CreatedAt:     now,
			UpdatedAt:     now,
		})
	}

	if err := s.repo.CreateBatch(ctx, vouchers); err != nil {
		s.logger.Error("voucher batch create failed", zap.Error(err))
		return nil, err
	}

	s.logger.Info("voucher batch created",
		zap.String("batchId", batchID.String()),
		zap.Int("quantity", req.Quantity),
		zap.String("prefix", req.Prefix))

	return &dto.VoucherBatchResponse{
		BatchID:     batchID.String(),
		Prefix:      req.Prefix,
		Quantity:    req.Quantity,
		Type:        req.Type,
		Value:       req.Value,
		MinPurchase: req.MinPurchase,
		ExpiresAt:   expiresAt,
		Codes:       codes,
		CreatedAt:   now,
	}, nil
}

// --- GetUserVouchers ---

func (s *voucherService) GetUserVouchers(ctx context.Context, userID uuid.UUID) (*dto.UserVouchersResponse, error) {
	available, used, expired, err := s.repo.FindByUser(ctx, userID)
	if err != nil {
		s.logger.Error("find user vouchers failed", zap.String("userId", userID.String()), zap.Error(err))
		return nil, err
	}

	availableResp := make([]dto.AvailableVoucher, 0, len(available))
	for _, v := range available {
		availableResp = append(availableResp, dto.AvailableVoucher{
			VoucherID:   v.ID.String(),
			Code:        v.Code,
			Name:        v.Name,
			Type:        voucherTypeFromDB(v.Type),
			Value:       v.Value,
			MinPurchase: v.MinOrderValue,
			MaxDiscount: v.MaxDiscount,
			ExpiresAt:   v.EndDate,
			Source:      v.Source,
		})
	}

	usedResp := make([]dto.UsedVoucher, 0, len(used))
	for _, v := range used {
		usedAt := time.Time{}
		if v.UsedAt != nil {
			usedAt = *v.UsedAt
		}
		orderID := ""
		if v.OrderID != nil {
			orderID = v.OrderID.String()
		}
		usedResp = append(usedResp, dto.UsedVoucher{
			VoucherID:      v.ID.String(),
			Code:           v.Code,
			UsedAt:         usedAt,
			OrderID:        orderID,
			DiscountAmount: v.Value, // best approximation — no usage record here
		})
	}

	expiredResp := make([]dto.ExpiredVoucher, 0, len(expired))
	for _, v := range expired {
		expiredResp = append(expiredResp, dto.ExpiredVoucher{
			VoucherID: v.ID.String(),
			Code:      v.Code,
			ExpiredAt: v.EndDate,
		})
	}

	return &dto.UserVouchersResponse{
		Available: availableResp,
		Used:      usedResp,
		Expired:   expiredResp,
	}, nil
}

// --- Assign ---

// Assign finds a source voucher by code and creates per-user copies for each userID
// in the request. Each copy gets a unique code derived from the source prefix.
func (s *voucherService) Assign(ctx context.Context, req *dto.AssignVoucherRequest, assignedBy uuid.UUID) (*dto.AssignVoucherResponse, error) {
	source, err := s.repo.FindByCode(ctx, strings.ToUpper(req.VoucherCode))
	if err != nil {
		s.logger.Error("find voucher by code failed", zap.String("code", req.VoucherCode), zap.Error(err))
		return nil, err
	}
	if source == nil {
		return nil, newPromoError(ErrCodeCouponNotFound, "voucher not found")
	}

	now := time.Now().UTC()
	endDate := source.EndDate
	if req.ExpiresAt != nil {
		endDate = *req.ExpiresAt
	}

	assignments := make([]dto.AssignmentResult, 0, len(req.UserIDs))
	assigned := 0
	failed := 0

	for _, userID := range req.UserIDs {
		newCode := fmt.Sprintf("%s-%s", strings.ToUpper(req.VoucherCode), randomAlphanumeric(4))
		v := domain.Voucher{
			ID:            uuid.New(),
			Code:          newCode,
			UserID:        userID,
			Name:          source.Name,
			Description:   source.Description,
			Type:          source.Type,
			Value:         source.Value,
			MaxDiscount:   source.MaxDiscount,
			MinOrderValue: source.MinOrderValue,
			Source:        "assigned",
			SourceRefID:   &source.ID,
			StartDate:     now,
			EndDate:       endDate,
			Status:        "active",
			CreatedBy:     &assignedBy,
			CreatedAt:     now,
			UpdatedAt:     now,
		}

		if err := s.repo.Create(ctx, &v); err != nil {
			s.logger.Warn("assign voucher failed",
				zap.String("userId", userID.String()),
				zap.Error(err))
			assignments = append(assignments, dto.AssignmentResult{
				UserID:      userID,
				VoucherCode: newCode,
				Status:      "failed",
			})
			failed++
			continue
		}

		assignments = append(assignments, dto.AssignmentResult{
			UserID:      userID,
			VoucherCode: newCode,
			Status:      "success",
		})
		assigned++
	}

	s.logger.Info("voucher assignment completed",
		zap.Int("assigned", assigned),
		zap.Int("failed", failed))

	return &dto.AssignVoucherResponse{
		Assigned:    assigned,
		Failed:      failed,
		Assignments: assignments,
	}, nil
}

// --- Helpers ---

func voucherTypeFromDB(dbType string) string {
	if v, ok := voucherTypeFromDBMap[dbType]; ok {
		return v
	}
	return strings.ToUpper(dbType)
}

// randomAlphanumeric generates an uppercase alphanumeric string of length n.
func randomAlphanumeric(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = voucherCodeCharset[rand.Intn(len(voucherCodeCharset))]
	}
	return string(b)
}
