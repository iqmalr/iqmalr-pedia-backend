package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/dto"
)

// CouponService defines all business operations for coupon management.
type CouponService interface {
	Create(ctx context.Context, req *dto.CreateCouponRequest, createdBy uuid.UUID) (*dto.CouponResponse, error)
	List(ctx context.Context, q *dto.ListCouponsQuery) (*dto.ListCouponsResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.CouponResponse, error)
	Update(ctx context.Context, id uuid.UUID, req *dto.UpdateCouponRequest) (*dto.CouponResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Validate(ctx context.Context, req *dto.ValidateCouponRequest) (*dto.ValidateCouponResponse, error)
	Apply(ctx context.Context, req *dto.ApplyCouponRequest) (*dto.ApplyCouponResponse, error)
	Revert(ctx context.Context, req *dto.RevertCouponRequest) (*dto.RevertCouponResponse, error)
	GetStatistics(ctx context.Context, id uuid.UUID, q *dto.PromotionStatisticsQuery) (*dto.PromotionStatisticsResponse, error)
	GetUsageAggregate(ctx context.Context, q *dto.UsageAggregateQuery) (*dto.UsageAggregateResponse, error)
}

// FlashSaleService defines all business operations for flash sale management.
type FlashSaleService interface {
	Create(ctx context.Context, req *dto.CreateFlashSaleRequest, createdBy uuid.UUID) (*dto.FlashSaleResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.FlashSaleResponse, error)
	GetActive(ctx context.Context) ([]dto.ActiveFlashSaleResponse, error)
	Reserve(ctx context.Context, flashSaleID uuid.UUID, userID uuid.UUID, req *dto.ReserveFlashSaleRequest) (*dto.ReservationResponse, error)
}

// VoucherService defines all business operations for voucher management.
type VoucherService interface {
	CreateBatch(ctx context.Context, req *dto.CreateVoucherBatchRequest, createdBy uuid.UUID) (*dto.VoucherBatchResponse, error)
	GetUserVouchers(ctx context.Context, userID uuid.UUID) (*dto.UserVouchersResponse, error)
	Assign(ctx context.Context, req *dto.AssignVoucherRequest, assignedBy uuid.UUID) (*dto.AssignVoucherResponse, error)
}

// LoyaltyService defines all business operations for loyalty points management.
type LoyaltyService interface {
	Earn(ctx context.Context, req *dto.EarnPointsRequest) (*dto.EarnPointsResponse, error)
	Redeem(ctx context.Context, userID uuid.UUID, req *dto.RedeemPointsRequest) (*dto.RedeemPointsResponse, error)
	GetBalance(ctx context.Context, userID uuid.UUID) (*dto.LoyaltyBalanceResponse, error)
}

// BannerService defines all business operations for banner management.
type BannerService interface {
	Create(ctx context.Context, req *dto.CreateBannerRequest, createdBy uuid.UUID) (*dto.BannerResponse, error)
	List(ctx context.Context, q *dto.ListBannersQuery) (*dto.ListBannersResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.BannerResponse, error)
	Update(ctx context.Context, id uuid.UUID, req *dto.UpdateBannerRequest) (*dto.BannerResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetActiveByPosition(ctx context.Context, position string) ([]dto.BannerResponse, error)
}

// PromotionService defines all business operations for promotion campaign management.
type PromotionService interface {
	Create(ctx context.Context, p *domain.Promotion, products []domain.PromotionProduct) (*domain.Promotion, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Promotion, error)
	List(ctx context.Context, filter ListPromotionsFilter) ([]domain.Promotion, int64, error)
	Update(ctx context.Context, p *domain.Promotion) (*domain.Promotion, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// VendorVoucherService defines all business operations for vendor voucher management.
type VendorVoucherService interface {
	Create(ctx context.Context, vendorID uuid.UUID, req *dto.CreateVendorVoucherRequest) (*dto.VendorVoucherResponse, error)
	List(ctx context.Context, vendorID uuid.UUID, q *dto.ListVendorVouchersQuery) (*dto.VendorVoucherListResponse, error)
	GetByID(ctx context.Context, vendorID, voucherID uuid.UUID) (*dto.VendorVoucherResponse, error)
	Update(ctx context.Context, vendorID, voucherID uuid.UUID, req *dto.UpdateVendorVoucherRequest) (*dto.VendorVoucherResponse, error)
	Delete(ctx context.Context, vendorID, voucherID uuid.UUID) error
	GetStatistics(ctx context.Context, vendorID, voucherID uuid.UUID) (*dto.VendorVoucherStatisticsResponse, error)
	ListPublic(ctx context.Context, vendorID uuid.UUID, page, limit int) ([]dto.VendorVoucherPublicResponse, int64, error)
	Validate(ctx context.Context, userID uuid.UUID, req *dto.ValidateVendorVoucherRequest) (*dto.ValidateVendorVoucherResponse, error)
	Apply(ctx context.Context, req *dto.ApplyVendorVoucherRequest) (*dto.ApplyVendorVoucherResponse, error)
	Revert(ctx context.Context, req *dto.RevertVendorVoucherRequest) (*dto.RevertVendorVoucherResponse, error)
}

// ListPromotionsFilter is the input filter for PromotionService.List.
type ListPromotionsFilter struct {
	Page     int
	Limit    int
	Status   string
	Type     string
	Search   string
	Featured *bool
}
