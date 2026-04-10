package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/repository"
	"go.uber.org/zap"
)

type promotionService struct {
	repo   repository.PromotionRepository
	logger *zap.Logger
}

// NewPromotionService constructs a PromotionService with the provided dependencies.
func NewPromotionService(
	repo repository.PromotionRepository,
	logger *zap.Logger,
) PromotionService {
	return &promotionService{
		repo:   repo,
		logger: logger,
	}
}

// --- Create ---

// Create persists the promotion record and its associated products.
// The caller is responsible for populating all required Promotion fields
// (ID, Name, Slug, Type, Status, StartDate, EndDate, etc.) before calling this.
func (s *promotionService) Create(ctx context.Context, p *domain.Promotion, products []domain.PromotionProduct) (*domain.Promotion, error) {
	now := time.Now().UTC()
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	p.CreatedAt = now
	p.UpdatedAt = now

	if err := s.repo.Create(ctx, p); err != nil {
		s.logger.Error("promotion create failed", zap.Error(err))
		return nil, err
	}

	if len(products) > 0 {
		for i := range products {
			if products[i].ID == uuid.Nil {
				products[i].ID = uuid.New()
			}
			products[i].PromotionID = p.ID
			products[i].CreatedAt = now
			products[i].UpdatedAt = now
		}
		if err := s.repo.AddProducts(ctx, products); err != nil {
			s.logger.Error("promotion add products failed",
				zap.String("promotionId", p.ID.String()),
				zap.Error(err))
			return nil, err
		}
		p.Products = products
	}

	s.logger.Info("promotion created",
		zap.String("id", p.ID.String()),
		zap.String("slug", p.Slug),
		zap.String("type", p.Type))

	return p, nil
}

// --- GetByID ---

func (s *promotionService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Promotion, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("promotion find by id failed", zap.String("id", id.String()), zap.Error(err))
		return nil, err
	}
	if p == nil {
		return nil, newPromoError(ErrCodeCouponNotFound, "promotion not found")
	}
	return p, nil
}

// --- List ---

func (s *promotionService) List(ctx context.Context, filter ListPromotionsFilter) ([]domain.Promotion, int64, error) {
	repoFilter := repository.PromotionFilter{
		Page:     filter.Page,
		Limit:    filter.Limit,
		Status:   filter.Status,
		Type:     filter.Type,
		Search:   filter.Search,
		Featured: filter.Featured,
	}

	promotions, total, err := s.repo.List(ctx, repoFilter)
	if err != nil {
		s.logger.Error("promotion list failed", zap.Error(err))
		return nil, 0, err
	}
	return promotions, total, nil
}

// --- Update ---

func (s *promotionService) Update(ctx context.Context, p *domain.Promotion) (*domain.Promotion, error) {
	existing, err := s.repo.FindByID(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, newPromoError(ErrCodeCouponNotFound, "promotion not found")
	}

	p.UpdatedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, p); err != nil {
		s.logger.Error("promotion update failed", zap.String("id", p.ID.String()), zap.Error(err))
		return nil, err
	}

	s.logger.Info("promotion updated", zap.String("id", p.ID.String()))
	return p, nil
}

// --- Delete ---

func (s *promotionService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("promotion delete failed", zap.String("id", id.String()), zap.Error(err))
		return err
	}
	return nil
}
