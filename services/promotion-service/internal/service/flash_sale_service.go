package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"

	"math/rand"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/repository"
	"go.uber.org/zap"
)

const (
	reservationTTLMinutes = 15
)

type flashSaleService struct {
	repo      repository.FlashSaleRepository
	publisher event.Publisher
	logger    *zap.Logger
}

// NewFlashSaleService constructs a FlashSaleService with the provided dependencies.
func NewFlashSaleService(
	repo repository.FlashSaleRepository,
	publisher event.Publisher,
	logger *zap.Logger,
) FlashSaleService {
	return &flashSaleService{
		repo:      repo,
		publisher: publisher,
		logger:    logger,
	}
}

// --- Create ---

func (s *flashSaleService) Create(ctx context.Context, req *dto.CreateFlashSaleRequest, createdBy uuid.UUID) (*dto.FlashSaleResponse, error) {
	now := time.Now().UTC()

	status := "draft"
	if req.IsActive != nil && *req.IsActive {
		if now.After(req.StartDate) && now.Before(req.EndDate) {
			status = "active"
		} else if now.Before(req.StartDate) {
			status = "scheduled"
		}
	}

	slug := generateSlug(req.Name)

	fs := &domain.FlashSale{
		ID:            uuid.New(),
		Name:          req.Name,
		Slug:          slug,
		Description:   req.Description,
		StartTime:     req.StartDate,
		EndTime:       req.EndDate,
		Status:        status,
		BannerURL:     req.BannerImage,
		TotalProducts: len(req.Products),
		CreatedBy:     &createdBy,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.Create(ctx, fs); err != nil {
		s.logger.Error("flash sale create failed", zap.Error(err))
		return nil, err
	}

	products := make([]domain.FlashSaleProduct, 0, len(req.Products))
	for _, p := range req.Products {
		discountPct := 0.0
		if p.OriginalPrice > 0 {
			discountPct = math.Round(((p.OriginalPrice - p.FlashSalePrice) / p.OriginalPrice) * 100 * 100) / 100
		}

		fsp := &domain.FlashSaleProduct{
			ID:                 uuid.New(),
			FlashSaleID:        fs.ID,
			ProductID:          p.ProductID,
			VariantID:          p.VariantID,
			OriginalPrice:      p.OriginalPrice,
			FlashPrice:         p.FlashSalePrice,
			DiscountPercentage: discountPct,
			StockLimit:         p.Stock,
			StockSold:          0,
			StockReserved:      0,
			MaxPerUser:         p.MaxPerUser,
			Status:             "active",
			CreatedAt:          now,
			UpdatedAt:          now,
		}
		if err := s.repo.CreateProduct(ctx, fsp); err != nil {
			s.logger.Error("flash sale product create failed",
				zap.String("flashSaleId", fs.ID.String()),
				zap.String("productId", p.ProductID.String()),
				zap.Error(err))
			return nil, err
		}
		products = append(products, *fsp)
	}

	if status == "active" {
		_ = s.publisher.Publish(ctx, event.FlashSaleStarted, map[string]any{
			"flashSaleId": fs.ID.String(),
			"name":        fs.Name,
			"startTime":   fs.StartTime,
			"endTime":     fs.EndTime,
		})
	}

	return mapFlashSaleToResponse(fs, products), nil
}

// --- GetByID ---

func (s *flashSaleService) GetByID(ctx context.Context, id uuid.UUID) (*dto.FlashSaleResponse, error) {
	fs, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("flash sale find by id failed", zap.String("id", id.String()), zap.Error(err))
		return nil, err
	}
	if fs == nil {
		return nil, newPromoError(ErrCodeCouponNotFound, "flash sale not found")
	}
	return mapFlashSaleToResponse(fs, fs.Products), nil
}

// --- GetActive ---

func (s *flashSaleService) GetActive(ctx context.Context) ([]dto.ActiveFlashSaleResponse, error) {
	sales, err := s.repo.FindActive(ctx)
	if err != nil {
		s.logger.Error("flash sale find active failed", zap.Error(err))
		return nil, err
	}

	now := time.Now().UTC()
	result := make([]dto.ActiveFlashSaleResponse, 0, len(sales))
	for _, fs := range sales {
		remainingTime := int64(fs.EndTime.Sub(now).Seconds())
		if remainingTime < 0 {
			remainingTime = 0
		}

		products := make([]dto.ActiveFlashSaleProductResp, 0, len(fs.Products))
		for _, p := range fs.Products {
			available := p.StockLimit - p.StockSold - p.StockReserved
			if available < 0 {
				available = 0
			}
			soldPct := 0.0
			if p.StockLimit > 0 {
				soldPct = math.Round((float64(p.StockSold)/float64(p.StockLimit))*100*100) / 100
			}
			products = append(products, dto.ActiveFlashSaleProductResp{
				ProductID:      p.ProductID,
				OriginalPrice:  p.OriginalPrice,
				FlashSalePrice: p.FlashPrice,
				Discount:       p.DiscountPercentage,
				AvailableStock: available,
				SoldPercentage: soldPct,
				MaxPerUser:     p.MaxPerUser,
			})
		}

		result = append(result, dto.ActiveFlashSaleResponse{
			FlashSaleID:   fs.ID.String(),
			Name:          fs.Name,
			Description:   fs.Description,
			EndDate:       fs.EndTime,
			RemainingTime: remainingTime,
			BannerImage:   fs.BannerURL,
			Products:      products,
		})
	}
	return result, nil
}

// --- Reserve ---

// Reserve atomically reserves stock for one flash-sale product for a user.
// It enforces the per-user limit and calls repo.ReserveStock under the hood.
func (s *flashSaleService) Reserve(ctx context.Context, flashSaleID uuid.UUID, userID uuid.UUID, req *dto.ReserveFlashSaleRequest) (*dto.ReservationResponse, error) {
	fsp, err := s.repo.FindProductByFlashSaleAndProduct(ctx, flashSaleID, req.ProductID, req.VariantID)
	if err != nil {
		s.logger.Error("flash sale product lookup failed", zap.Error(err))
		return nil, err
	}
	if fsp == nil {
		return nil, newPromoError(ErrCodeInsufficientStock, "flash sale product not found")
	}

	// Per-user limit check: compare against MaxPerUser on the product row.
	if req.Quantity > fsp.MaxPerUser {
		return nil, newPromoError(ErrCodeFlashSaleUserLimit, "quantity exceeds per-user limit",
			map[string]any{"maxPerUser": fsp.MaxPerUser, "requested": req.Quantity})
	}

	// Atomic stock reservation — returns ErrInsufficientStock if guard fails.
	if err := s.repo.ReserveStock(ctx, fsp.ID, req.Quantity); err != nil {
		if err == repository.ErrInsufficientStock {
			return nil, newPromoError(ErrCodeInsufficientStock, "insufficient flash sale stock")
		}
		s.logger.Error("reserve stock failed", zap.Error(err))
		return nil, err
	}

	now := time.Now().UTC()
	expiresAt := now.Add(reservationTTLMinutes * time.Minute)

	return &dto.ReservationResponse{
		ReservationID: uuid.New().String(),
		FlashSaleID:   flashSaleID.String(),
		ProductID:     req.ProductID,
		Quantity:      req.Quantity,
		Price:         fsp.FlashPrice,
		ExpiresAt:     expiresAt,
		ReservedAt:    now,
	}, nil
}

// --- Helpers ---

func mapFlashSaleToResponse(fs *domain.FlashSale, products []domain.FlashSaleProduct) *dto.FlashSaleResponse {
	productResponses := make([]dto.FlashSaleProductResponse, 0, len(products))
	for _, p := range products {
		available := p.StockLimit - p.StockSold - p.StockReserved
		if available < 0 {
			available = 0
		}
		productResponses = append(productResponses, dto.FlashSaleProductResponse{
			ProductID:      p.ProductID,
			VariantID:      p.VariantID,
			OriginalPrice:  p.OriginalPrice,
			FlashSalePrice: p.FlashPrice,
			Discount:       p.DiscountPercentage,
			Stock:          p.StockLimit,
			AvailableStock: available,
			SoldCount:      p.StockSold,
			MaxPerUser:     p.MaxPerUser,
		})
	}

	return &dto.FlashSaleResponse{
		FlashSaleID: fs.ID.String(),
		Name:        fs.Name,
		Description: fs.Description,
		StartDate:   fs.StartTime,
		EndDate:     fs.EndTime,
		Products:    productResponses,
		Status:      fs.Status,
		BannerImage: fs.BannerURL,
		CreatedAt:   fs.CreatedAt,
	}
}

// generateSlug creates a URL-safe slug from a name string.
func generateSlug(name string) string {
	lower := strings.ToLower(name)
	var b strings.Builder
	for _, r := range lower {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else if unicode.IsSpace(r) || r == '-' {
			b.WriteRune('-')
		}
	}
	base := strings.Trim(b.String(), "-")
	// Append a short random suffix to avoid unique constraint collisions.
	return fmt.Sprintf("%s-%s", base, randomHex(4))
}

func randomHex(n int) string {
	const chars = "abcdef0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return string(b)
}
