package service

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/repository"
	"go.uber.org/zap"
)

type bannerService struct {
	repo   repository.BannerRepository
	logger *zap.Logger
}

// NewBannerService constructs a BannerService with the provided dependencies.
func NewBannerService(
	repo repository.BannerRepository,
	logger *zap.Logger,
) BannerService {
	return &bannerService{
		repo:   repo,
		logger: logger,
	}
}

// --- Create ---

func (s *bannerService) Create(ctx context.Context, req *dto.CreateBannerRequest, createdBy uuid.UUID) (*dto.BannerResponse, error) {
	now := time.Now().UTC()

	status := "draft"
	if req.IsActive != nil && *req.IsActive {
		status = "active"
	}

	sortOrder := 0
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}

	targetType := "all"
	if req.TargetType != nil {
		targetType = *req.TargetType
	}

	b := &domain.Banner{
		ID:             uuid.New(),
		Title:          req.Title,
		Subtitle:       req.Subtitle,
		Description:    req.Description,
		ImageURL:       defaultIfEmpty(req.ImageURL, "https://placehold.co/1200x400?text=Banner"),
		ImageMobileURL: req.ImageMobileURL,
		LinkURL:        req.LinkURL,
		LinkType:       req.LinkType,
		Position:       req.Position,
		SortOrder:      sortOrder,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		Status:         status,
		TargetType:     targetType,
		CreatedBy:      &createdBy,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.Create(ctx, b); err != nil {
		s.logger.Error("banner create failed", zap.Error(err))
		return nil, err
	}

	return mapBannerToResponse(b), nil
}

// --- List ---

func (s *bannerService) List(ctx context.Context, q *dto.ListBannersQuery) (*dto.ListBannersResponse, error) {
	filter := repository.BannerFilter{
		Page:     q.Page,
		Limit:    q.Limit,
		Position: q.Position,
		Status:   q.Status,
	}

	banners, total, err := s.repo.List(ctx, filter)
	if err != nil {
		s.logger.Error("banner list failed", zap.Error(err))
		return nil, err
	}

	items := make([]dto.BannerResponse, 0, len(banners))
	for i := range banners {
		items = append(items, *mapBannerToResponse(&banners[i]))
	}

	limit := q.Limit
	if limit < 1 {
		limit = 20
	}
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.ListBannersResponse{
		Banners: items,
		Pagination: dto.Pagination{
			Page:       q.Page,
			Limit:      limit,
			TotalItems: int(total),
			TotalPages: totalPages,
		},
	}, nil
}

// --- GetByID ---

func (s *bannerService) GetByID(ctx context.Context, id uuid.UUID) (*dto.BannerResponse, error) {
	b, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("banner find by id failed", zap.String("id", id.String()), zap.Error(err))
		return nil, err
	}
	if b == nil {
		return nil, newPromoError(ErrCodeCouponNotFound, "banner not found")
	}
	return mapBannerToResponse(b), nil
}

// --- Update ---

func (s *bannerService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateBannerRequest) (*dto.BannerResponse, error) {
	b, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, newPromoError(ErrCodeCouponNotFound, "banner not found")
	}

	if req.Title != nil {
		b.Title = *req.Title
	}
	if req.Subtitle != nil {
		b.Subtitle = req.Subtitle
	}
	if req.ImageURL != nil {
		b.ImageURL = *req.ImageURL
	}
	if req.ImageMobileURL != nil {
		b.ImageMobileURL = req.ImageMobileURL
	}
	if req.LinkURL != nil {
		b.LinkURL = req.LinkURL
	}
	if req.Position != nil {
		b.Position = *req.Position
	}
	if req.SortOrder != nil {
		b.SortOrder = *req.SortOrder
	}
	if req.StartDate != nil {
		b.StartDate = req.StartDate
	}
	if req.EndDate != nil {
		b.EndDate = req.EndDate
	}
	if req.IsActive != nil {
		if *req.IsActive {
			b.Status = "active"
		} else {
			b.Status = "inactive"
		}
	}
	b.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, b); err != nil {
		s.logger.Error("banner update failed", zap.String("id", id.String()), zap.Error(err))
		return nil, err
	}

	return mapBannerToResponse(b), nil
}

// --- Delete ---

func (s *bannerService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

// --- GetActiveByPosition ---

func (s *bannerService) GetActiveByPosition(ctx context.Context, position string) ([]dto.BannerResponse, error) {
	banners, err := s.repo.FindActiveByPosition(ctx, position)
	if err != nil {
		s.logger.Error("banner find active by position failed",
			zap.String("position", position), zap.Error(err))
		return nil, err
	}

	result := make([]dto.BannerResponse, 0, len(banners))
	for i := range banners {
		result = append(result, *mapBannerToResponse(&banners[i]))
	}
	return result, nil
}

// --- Helper ---

func defaultIfEmpty(val, fallback string) string {
	if val == "" {
		return fallback
	}
	return val
}

func mapBannerToResponse(b *domain.Banner) *dto.BannerResponse {
	return &dto.BannerResponse{
		BannerID:        b.ID.String(),
		Title:           b.Title,
		Subtitle:        b.Subtitle,
		ImageURL:        b.ImageURL,
		ImageMobileURL:  b.ImageMobileURL,
		LinkURL:         b.LinkURL,
		LinkType:        b.LinkType,
		Position:        b.Position,
		SortOrder:       b.SortOrder,
		StartDate:       b.StartDate,
		EndDate:         b.EndDate,
		Status:          b.Status,
		ImpressionCount: b.ImpressionCount,
		ClickCount:      b.ClickCount,
		CreatedAt:       b.CreatedAt,
		UpdatedAt:       b.UpdatedAt,
	}
}
