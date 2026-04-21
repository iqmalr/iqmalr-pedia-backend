package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/repository"
)

const maxViewsPerUser = 30

var (
	ErrInvalidSection   = errors.New("invalid section name")
	ErrProductViewNotFound = errors.New("product not found")
)

// FeedRepository defines the data-access operations required by FeedService.
type FeedRepository interface {
	GetTrending(ctx context.Context, limit int) ([]domain.FeedProduct, error)
	GetBestSellers(ctx context.Context, limit int) ([]domain.FeedProduct, error)
	GetTopRated(ctx context.Context, limit int) ([]domain.FeedProduct, error)
	GetNewArrivals(ctx context.Context, limit int) ([]domain.FeedProduct, error)
	GetBiggestDiscount(ctx context.Context, limit int) ([]domain.FeedProduct, error)
	GetCategoryHighlights(ctx context.Context, productsPerCategory, maxCategories int) ([]repository.CategoryHighlightRow, error)
	GetRecentlyViewed(ctx context.Context, userID uuid.UUID, limit int) ([]domain.FeedProduct, error)
	TrackView(ctx context.Context, userID, productID uuid.UUID) error
	PruneOldViews(ctx context.Context, userID uuid.UUID, maxViews int) error
	GetSectionPaginated(ctx context.Context, section string, page, limit int, categoryID *uuid.UUID) ([]domain.FeedProduct, int64, error)
	GetRecentlyViewedPaginated(ctx context.Context, userID uuid.UUID, page, limit int) ([]domain.FeedProduct, int64, error)
	ProductExists(ctx context.Context, productID uuid.UUID) (bool, error)
}

type FeedService struct {
	repo FeedRepository
}

func NewFeedService(repo FeedRepository) *FeedService {
	return &FeedService{repo: repo}
}

// GetHomepageFeed orchestrates all section queries and returns the full homepage feed.
// sections is a comma-separated list of section names to include (empty = all).
// userID is optional (nil for unauthenticated users).
func (s *FeedService) GetHomepageFeed(ctx context.Context, userID *uuid.UUID, sections string, limit int) (*dto.HomepageFeedResponse, error) {
	if limit <= 0 || limit > 50 {
		limit = 12
	}

	// Parse requested sections
	include := parseRequestedSections(sections)

	resp := &dto.HomepageFeedResponse{
		// TODO: banners from promotion-service cross-service call
		Banners: []interface{}{},
		// TODO: flash_sale from promotion-service cross-service call
		FlashSale: nil,
	}

	// Trending
	if include["trending"] {
		products, err := s.repo.GetTrending(ctx, limit)
		if err != nil {
			return nil, err
		}
		resp.Trending = buildSection("trending", products)
	}

	// Best Sellers
	if include["best_sellers"] {
		products, err := s.repo.GetBestSellers(ctx, limit)
		if err != nil {
			return nil, err
		}
		resp.BestSellers = buildSection("best_sellers", products)
	}

	// Top Rated
	if include["top_rated"] {
		products, err := s.repo.GetTopRated(ctx, limit)
		if err != nil {
			return nil, err
		}
		resp.TopRated = buildSection("top_rated", products)
	}

	// New Arrivals
	if include["new_arrivals"] {
		products, err := s.repo.GetNewArrivals(ctx, limit)
		if err != nil {
			return nil, err
		}
		resp.NewArrivals = buildSection("new_arrivals", products)
	}

	// Biggest Discount
	if include["biggest_discount"] {
		products, err := s.repo.GetBiggestDiscount(ctx, limit)
		if err != nil {
			return nil, err
		}
		resp.BiggestDiscount = buildSection("biggest_discount", products)
	}

	// Category Highlights
	if include["category_highlights"] {
		rows, err := s.repo.GetCategoryHighlights(ctx, 2, 6)
		if err != nil {
			return nil, err
		}
		resp.CategoryHighlights = buildCategoryHighlights(rows)
	}

	// Recently Viewed (requires auth)
	if include["recently_viewed"] && userID != nil {
		products, err := s.repo.GetRecentlyViewed(ctx, *userID, 10)
		if err != nil {
			return nil, err
		}
		resp.RecentlyViewed = buildSection("recently_viewed", products)
	}

	// Recommended
	// TODO: implement recommendation logic based on user purchase history categories
	if include["recommended"] && userID != nil {
		resp.Recommended = &dto.FeedSection{
			Title:    dto.MapSectionTitle("recommended"),
			Section:  "recommended",
			Products: []dto.FeedProductResponse{},
		}
	}

	return resp, nil
}

// GetSectionDetail returns paginated products for a specific section.
func (s *FeedService) GetSectionDetail(ctx context.Context, section string, userID *uuid.UUID, page, limit int, categoryID *uuid.UUID) (*dto.SectionDetailResponse, error) {
	if !dto.ValidSections[section] {
		return nil, ErrInvalidSection
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	var products []domain.FeedProduct
	var total int64
	var err error

	if section == "recently_viewed" {
		if userID == nil {
			return &dto.SectionDetailResponse{
				Title:    dto.MapSectionTitle(section),
				Section:  section,
				Products: []dto.FeedProductResponse{},
				Pagination: &dto.Pagination{
					Total:      0,
					Page:       page,
					Limit:      limit,
					TotalPages: 0,
				},
			}, nil
		}
		products, total, err = s.repo.GetRecentlyViewedPaginated(ctx, *userID, page, limit)
	} else {
		products, total, err = s.repo.GetSectionPaginated(ctx, section, page, limit, categoryID)
	}
	if err != nil {
		return nil, err
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &dto.SectionDetailResponse{
		Title:    dto.MapSectionTitle(section),
		Section:  section,
		Products: mapFeedProducts(products),
		Pagination: &dto.Pagination{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: totalPages,
		},
	}, nil
}

// TrackView records a product view for a user.
func (s *FeedService) TrackView(ctx context.Context, userID, productID uuid.UUID) error {
	exists, err := s.repo.ProductExists(ctx, productID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrProductViewNotFound
	}

	if err := s.repo.TrackView(ctx, userID, productID); err != nil {
		return err
	}

	// Prune old views beyond the max limit
	return s.repo.PruneOldViews(ctx, userID, maxViewsPerUser)
}

// --- helpers ---

func parseRequestedSections(sections string) map[string]bool {
	if sections == "" || sections == "all" {
		return map[string]bool{
			"banners":             true,
			"flash_sale":          true,
			"trending":            true,
			"best_sellers":        true,
			"top_rated":           true,
			"new_arrivals":        true,
			"biggest_discount":    true,
			"category_highlights": true,
			"recently_viewed":     true,
			"recommended":         true,
		}
	}
	result := make(map[string]bool)
	for _, s := range strings.Split(sections, ",") {
		result[strings.TrimSpace(s)] = true
	}
	return result
}

func buildSection(section string, products []domain.FeedProduct) *dto.FeedSection {
	return &dto.FeedSection{
		Title:    dto.MapSectionTitle(section),
		Section:  section,
		Products: mapFeedProducts(products),
	}
}

func mapFeedProducts(products []domain.FeedProduct) []dto.FeedProductResponse {
	result := make([]dto.FeedProductResponse, 0, len(products))
	for _, p := range products {
		resp := dto.FeedProductResponse{
			ID:           p.ID.String(),
			Name:         p.Name,
			Slug:         p.Slug,
			Price:        p.Price,
			ComparePrice: p.ComparePrice,
			RatingAvg:    p.RatingAvg,
			ReviewCount:  p.ReviewCount,
			SoldCount:    p.SoldCount,
			PrimaryImage: p.PrimaryImage,
			StockStatus:  p.StockStatus,
			Badge:        dto.DetermineBadge(p.SoldCount, p.RatingAvg, p.ComparePrice, p.Price),
		}
		if p.VendorName != "" {
			resp.Vendor = &dto.FeedVendorResponse{
				Name: p.VendorName,
				Slug: p.VendorSlug,
			}
		}
		result = append(result, resp)
	}
	return result
}

func buildCategoryHighlights(rows []repository.CategoryHighlightRow) []dto.FeedCategoryHighlight {
	if len(rows) == 0 {
		return []dto.FeedCategoryHighlight{}
	}

	// Group by category
	categoryMap := make(map[string]*dto.FeedCategoryHighlight)
	categoryOrder := make([]string, 0)

	for _, row := range rows {
		catID := ""
		if row.CategoryID != nil {
			catID = row.CategoryID.String()
		}
		if catID == "" {
			continue
		}

		highlight, exists := categoryMap[catID]
		if !exists {
			highlight = &dto.FeedCategoryHighlight{
				Category: dto.FeedCategoryResponse{
					ID:      catID,
					Name:    row.CategoryName,
					Slug:    row.CategorySlug,
					IconURL: row.CategoryIcon,
				},
				Products: []dto.FeedProductResponse{},
			}
			categoryMap[catID] = highlight
			categoryOrder = append(categoryOrder, catID)
		}

		highlight.Products = append(highlight.Products, dto.FeedProductResponse{
			ID:           row.ID.String(),
			Name:         row.Name,
			Slug:         row.Slug,
			Price:        row.Price,
			ComparePrice: row.ComparePrice,
			RatingAvg:    row.RatingAvg,
			ReviewCount:  row.ReviewCount,
			SoldCount:    row.SoldCount,
			PrimaryImage: row.PrimaryImage,
			StockStatus:  row.StockStatus,
			Badge:        dto.DetermineBadge(row.SoldCount, row.RatingAvg, row.ComparePrice, row.Price),
		})
	}

	result := make([]dto.FeedCategoryHighlight, 0, len(categoryOrder))
	for _, catID := range categoryOrder {
		result = append(result, *categoryMap[catID])
	}
	return result
}
