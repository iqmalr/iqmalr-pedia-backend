package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/repository"
)

// ProductRepository defines all data-access operations required by ProductService.
// The concrete implementation is *repository.ProductRepository.
type ProductRepository interface {
	// Core product CRUD
	Create(ctx context.Context, p *domain.Product) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	GetBySlug(ctx context.Context, slug string, vendorID *uuid.UUID) (*domain.Product, error)
	Update(ctx context.Context, p *domain.Product) error
	SoftDelete(ctx context.Context, id uuid.UUID) error

	// Status / publishing
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	SetPublishedAt(ctx context.Context, id uuid.UUID, publishedAt *time.Time) error

	// Slug uniqueness guard
	ExistsSlugForVendor(ctx context.Context, slug string, vendorID uuid.UUID, excludeID *uuid.UUID) (bool, error)

	// Listing with filters
	List(ctx context.Context, f repository.ListProductsFilter) ([]*domain.Product, int64, error)

	// Images
	ListImagesByProductID(ctx context.Context, productID uuid.UUID) ([]*domain.ProductImage, error)
	GetPrimaryImageByProductID(ctx context.Context, productID uuid.UUID) (*domain.ProductImage, error)
	NextImagePosition(ctx context.Context, productID uuid.UUID) (int, error)
	CreateProductImage(ctx context.Context, img *domain.ProductImage) error
	GetImageByIDForProduct(ctx context.Context, productID, imageID uuid.UUID) (*domain.ProductImage, error)
	PatchProductImage(ctx context.Context, productID, imageID uuid.UUID, alt *string, pos *int, primary *bool) error
	SetPrimaryProductImage(ctx context.Context, productID, imageID uuid.UUID) error
	SoftDeleteProductImage(ctx context.Context, productID, imageID uuid.UUID) error

	// Variants
	ListVariantsByProductID(ctx context.Context, productID uuid.UUID) ([]*domain.ProductVariant, error)
	VariantSKUExists(ctx context.Context, vendorID uuid.UUID, sku string, excludeID *uuid.UUID) (bool, error)
	CreateVariant(ctx context.Context, v *domain.ProductVariant) error
	GetVariantByIDForProduct(ctx context.Context, productID, variantID uuid.UUID) (*domain.ProductVariant, error)
	SaveVariant(ctx context.Context, v *domain.ProductVariant) error
	SoftDeleteVariant(ctx context.Context, productID, variantID uuid.UUID) error

	// Attributes
	ListAttributesByProductID(ctx context.Context, productID uuid.UUID) ([]*domain.ProductAttribute, error)
	ReplaceAttributesByProductID(ctx context.Context, productID uuid.UUID, attrs []repository.AttributeRow) error

	// Aggregate / admin queries (also used by ProductInternalHandler)
	CountByCategoryID(ctx context.Context, categoryID uuid.UUID) (int, error)
	CountLowStock(ctx context.Context, threshold int) (int64, error)
	CountByVendorIDs(ctx context.Context, vendorIDs []uuid.UUID) (map[string]int64, error)
	ListForModeration(ctx context.Context, f repository.ModerationFilter) ([]*domain.Product, int64, error)
	GetForAdmin(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	Moderate(ctx context.Context, id uuid.UUID, action, notes string, adminID uuid.UUID) (*domain.Product, error)
	SetFeatured(ctx context.Context, id uuid.UUID, featured bool, adminID uuid.UUID) (*domain.Product, error)
}

// CategoryRepository defines all data-access operations required by CategoryService.
// The concrete implementation is *repository.CategoryRepository.
type CategoryRepository interface {
	Create(ctx context.Context, c *domain.Category) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Category, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Category, error)
	List(ctx context.Context, f repository.ListCategoriesFilter) ([]*domain.Category, error)
	ListRoots(ctx context.Context, activeOnly bool) ([]*domain.Category, error)
	ListChildren(ctx context.Context, parentID uuid.UUID, activeOnly bool) ([]*domain.Category, error)
	Update(ctx context.Context, c *domain.Category) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	ExistsSlug(ctx context.Context, slug string, excludeID *uuid.UUID) (bool, error)
}

// ReviewRepository defines all data-access operations required by ReviewService.
// The concrete implementation is *repository.ReviewRepository.
type ReviewRepository interface {
	Create(ctx context.Context, review *domain.ProductReview) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.ProductReview, error)
	FindByProductAndUser(ctx context.Context, productID, userID uuid.UUID) (*domain.ProductReview, error)
	ListByProductID(ctx context.Context, productID uuid.UUID, params repository.ReviewListParams) ([]*domain.ProductReview, int64, error)
	GetRatingSummary(ctx context.Context, productID uuid.UUID) (*dto.ReviewSummary, error)
	UpsertHelpful(ctx context.Context, reviewID, userID uuid.UUID, isHelpful bool) (int, int, error)
	ListImagesByReviewIDs(ctx context.Context, reviewIDs []uuid.UUID) (map[uuid.UUID][]*domain.ProductReviewImage, error)
}
