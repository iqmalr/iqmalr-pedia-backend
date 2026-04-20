package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/media"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/product-service/pkg/sanitizer"
	"github.com/iqmalr/iqmalr-pedia/product-service/pkg/slug"
	"gorm.io/gorm"
)

var (
	ErrProductNotFound    = errors.New("product not found")
	ErrProductSlugExists  = errors.New("product slug already exists for this vendor")
	ErrVariantNotFound    = errors.New("variant not found")
	ErrImageNotFound      = errors.New("image not found")
	ErrVariantSKUExists   = errors.New("variant sku already exists for this vendor")
	ErrMediaNotConfigured = errors.New("media upload is not configured")
	ErrVendorNotActive    = errors.New("vendor is not approved or has been suspended")
	ErrVendorCheckFailed  = errors.New("vendor status check unavailable")
)

// VendorChecker is the interface product-service uses to verify vendor status.
// Implemented by client.VendorServiceClient.
type VendorChecker interface {
	CheckActive(ctx context.Context, vendorID string) (isActive bool, status string, err error)
}

type ProductService struct {
	repo          ProductRepository
	categoryRepo  CategoryRepository
	mediaClient   *client.MediaClient
	storageRoot   string
	mediaBaseURL  string
	vendorChecker VendorChecker
	eventPub      event.Publisher
}

func NewProductService(repo ProductRepository, categoryRepo CategoryRepository, mediaClient *client.MediaClient, storageRoot, mediaBaseURL string, vendorChecker VendorChecker, eventPub event.Publisher) *ProductService {
	return &ProductService{
		repo:          repo,
		categoryRepo:  categoryRepo,
		mediaClient:   mediaClient,
		storageRoot:   storageRoot,
		mediaBaseURL:  mediaBaseURL,
		vendorChecker: vendorChecker,
		eventPub:      eventPub,
	}
}

// ListProductsParams for GET /products query
type ListProductsParams struct {
	Page        int
	Limit       int
	Search      string
	VendorID    *uuid.UUID
	CategoryID  *uuid.UUID
	MinPrice    *float64
	MaxPrice    *float64
	Status      *string
	IsFeatured  *bool
	IsPublished *bool
	Sort        string
	Order       string
}

func (s *ProductService) List(ctx context.Context, params ListProductsParams) ([]*dto.ProductListResponse, *dto.Pagination, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	page := params.Page
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	f := repository.ListProductsFilter{
		Search:      params.Search,
		VendorID:    params.VendorID,
		CategoryID:  params.CategoryID,
		MinPrice:    params.MinPrice,
		MaxPrice:    params.MaxPrice,
		Status:      params.Status,
		IsFeatured:  params.IsFeatured,
		IsPublished: params.IsPublished,
		Sort:        params.Sort,
		Order:       params.Order,
		Limit:       limit,
		Offset:      offset,
	}

	products, total, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, nil, err
	}

	out := make([]*dto.ProductListResponse, 0, len(products))
	for _, p := range products {
		item := s.productToListResponse(ctx, p)
		out = append(out, item)
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}
	pagination := &dto.Pagination{
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}

	return out, pagination, nil
}

func (s *ProductService) productToListResponse(ctx context.Context, p *domain.Product) *dto.ProductListResponse {
	resp := &dto.ProductListResponse{
		ID:              p.ID.String(),
		VendorID:        p.VendorID.String(),
		Name:            p.Name,
		Slug:            p.Slug,
		SKU:             p.SKU,
		ShortDescription: p.ShortDesc,
		Price:           p.Price,
		ComparePrice:    p.ComparePrice,
		Stock:           p.StockQuantity,
		StockStatus:     p.StockStatus,
		Status:          p.Status,
		IsPublished:    p.PublishedAt != nil,
		IsFeatured:     p.IsFeatured,
		RatingAvg:       p.RatingAvg,
		ReviewCount:     p.TotalReviews,
		SoldCount:       p.TotalSold,
		CreatedAt:       p.CreatedAt,
	}
	resp.Vendor = &dto.VendorSummary{ID: p.VendorID.String()}
	if p.ComparePrice != nil && *p.ComparePrice > p.Price && *p.ComparePrice > 0 {
		resp.DiscountPercentage = int((1 - p.Price/(*p.ComparePrice)) * 100)
	}
	if img, err := s.repo.GetPrimaryImageByProductID(ctx, p.ID); err == nil && img != nil {
		thumb := ""
		if img.ThumbnailURL != nil {
			thumb = *img.ThumbnailURL
		}
		resp.PrimaryImage = &dto.PrimaryImageSummary{
			ID:        img.ID.String(),
			URL:       img.ImageURL,
			Thumbnail: thumb,
			AltText:   ptrToString(img.AltText),
		}
	}
	if p.CategoryID != nil {
		cat, err := s.categoryRepo.GetByID(ctx, *p.CategoryID)
		if err == nil && cat != nil {
			resp.Categories = []dto.CategorySummary{{
				ID:   cat.ID.String(),
				Name: cat.Name,
				Slug: cat.Slug,
				Path: cat.Path,
			}}
		}
	}
	return resp
}

func (s *ProductService) Create(ctx context.Context, req dto.CreateProductRequest) (*domain.Product, error) {
	vendorID, err := uuid.Parse(req.VendorID)
	if err != nil {
		return nil, fmt.Errorf("invalid vendor_id: %w", err)
	}

	// Vendor active check: fail-closed — a suspended or unverified vendor must not create products.
	// TODO(M6 RabbitMQ): replace this hot-path call with locally cached vendor status synced via vendor.approved/suspended events
	if s.vendorChecker != nil {
		isActive, _, checkErr := s.vendorChecker.CheckActive(ctx, vendorID.String())
		if checkErr != nil {
			return nil, ErrVendorCheckFailed
		}
		if !isActive {
			return nil, ErrVendorNotActive
		}
	}

	var categoryID *uuid.UUID
	if req.CategoryID != nil && *req.CategoryID != "" {
		cid, err := uuid.Parse(*req.CategoryID)
		if err != nil {
			return nil, fmt.Errorf("invalid category_id: %w", err)
		}
		_, err = s.categoryRepo.GetByID(ctx, cid)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrCategoryNotFound
			}
			return nil, err
		}
		categoryID = &cid
	}

	// Sanitize free-text fields before persisting (ADR-006).
	cleanName := sanitizer.SanitizeStrict(req.Name)
	if req.Description != nil {
		clean := sanitizer.SanitizeStrict(*req.Description)
		req.Description = &clean
	}
	if req.ShortDescription != nil {
		clean := sanitizer.SanitizeStrict(*req.ShortDescription)
		req.ShortDescription = &clean
	}

	slugStr := slug.From(cleanName)
	if slugStr == "" {
		return nil, fmt.Errorf("invalid name for slug")
	}
	exists, err := s.repo.ExistsSlugForVendor(ctx, slugStr, vendorID, nil)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrProductSlugExists
	}

	status := "draft"
	if req.Status != nil && *req.Status != "" {
		status = *req.Status
	}
	stockStatus := "in_stock"
	if req.Stock == 0 {
		stockStatus = "out_of_stock"
	}

	lowStock := 5
	if req.LowStockThreshold != nil {
		lowStock = *req.LowStockThreshold
	}
	weightUnit := "kg"
	if req.WeightUnit != nil {
		weightUnit = *req.WeightUnit
	}

	tagsJSON := []byte("[]")
	if len(req.Tags) > 0 {
		tagsJSON, _ = json.Marshal(req.Tags)
	}

	dimensionsJSON := buildDimensionsJSON(req.Length, req.Width, req.Height, req.DimensionUnit)

	p := &domain.Product{
		ID:                uuid.Must(uuid.NewV7()),
		CategoryID:        categoryID,
		VendorID:          vendorID,
		Name:              cleanName,
		Slug:              slugStr,
		SKU:               req.SKU,
		Description:       req.Description,
		ShortDesc:         req.ShortDescription,
		Price:             req.Price,
		ComparePrice:      req.ComparePrice,
		CostPrice:         req.CostPrice,
		Currency:          "IDR",
		StockQuantity:     req.Stock,
		StockStatus:       stockStatus,
		LowStockThreshold: lowStock,
		TrackInventory:    true,
		AllowBackorder:    false,
		Weight:            req.Weight,
		WeightUnit:        weightUnit,
		Dimensions:        dimensionsJSON,
		Status:            status,
		IsFeatured:        req.IsFeatured != nil && *req.IsFeatured,
		IsDigital:         false,
		RequiresShipping:  true,
		Brand:             req.Brand,
		Tags:              tagsJSON,
		MetaTitle:         req.MetaTitle,
		MetaDescription:   req.MetaDescription,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	// Auto-create default placeholder image for the product
	placeholderURL := "https://placehold.co/800x800?text=" + slugStr
	thumbURL := "https://placehold.co/300x300?text=" + slugStr
	defaultImg := &domain.ProductImage{
		ID:           uuid.Must(uuid.NewV7()),
		ProductID:    p.ID,
		ImageURL:     placeholderURL,
		ThumbnailURL: &thumbURL,
		IsPrimary:    true,
		Position:     0,
	}
	_ = s.repo.CreateProductImage(ctx, defaultImg)

	if len(req.Attributes) > 0 {
		attrRows := attributeInputsToRows(p.ID, req.Attributes)
		_ = s.repo.ReplaceAttributesByProductID(ctx, p.ID, attrRows)
	}
	s.publishProductEvent(ctx, event.ProductCreated, p)
	return p, nil
}

func (s *ProductService) GetByID(ctx context.Context, id uuid.UUID) (*dto.ProductDetailResponse, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return s.productToDetailResponse(ctx, p)
}

func (s *ProductService) GetBySlug(ctx context.Context, slugStr string) (*dto.ProductDetailResponse, error) {
	p, err := s.repo.GetBySlug(ctx, slugStr, nil)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return s.productToDetailResponse(ctx, p)
}

func (s *ProductService) GetByVendorAndSlug(ctx context.Context, vendorID uuid.UUID, slugStr string) (*dto.ProductDetailResponse, error) {
	p, err := s.repo.GetBySlug(ctx, slugStr, &vendorID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return s.productToDetailResponse(ctx, p)
}

func (s *ProductService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateProductRequest) (*dto.ProductDetailResponse, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	// Apply partial update
	if req.Name != nil && *req.Name != "" {
		// Sanitize name before persisting (ADR-006).
		cleanName := sanitizer.SanitizeStrict(*req.Name)
		p.Name = cleanName
		slugStr := slug.From(p.Name)
		if slugStr != "" {
			exists, err := s.repo.ExistsSlugForVendor(ctx, slugStr, p.VendorID, &p.ID)
			if err != nil {
				return nil, err
			}
			if exists {
				return nil, ErrProductSlugExists
			}
			p.Slug = slugStr
		}
	}
	if req.Description != nil {
		clean := sanitizer.SanitizeStrict(*req.Description)
		p.Description = &clean
	}
	if req.ShortDescription != nil {
		clean := sanitizer.SanitizeStrict(*req.ShortDescription)
		p.ShortDesc = &clean
	}
	if req.CategoryID != nil {
		if *req.CategoryID == "" {
			p.CategoryID = nil
		} else {
			cid, err := uuid.Parse(*req.CategoryID)
			if err != nil {
				return nil, fmt.Errorf("invalid category_id: %w", err)
			}
			_, err = s.categoryRepo.GetByID(ctx, cid)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, ErrCategoryNotFound
				}
				return nil, err
			}
			p.CategoryID = &cid
		}
	}
	if req.Price != nil && *req.Price >= 0 {
		p.Price = *req.Price
	}
	if req.ComparePrice != nil {
		p.ComparePrice = req.ComparePrice
	}
	if req.CostPrice != nil {
		p.CostPrice = req.CostPrice
	}
	if req.Stock != nil && *req.Stock >= 0 {
		p.StockQuantity = *req.Stock
		if p.StockQuantity == 0 {
			p.StockStatus = "out_of_stock"
		} else {
			p.StockStatus = "in_stock"
		}
	}
	if req.LowStockThreshold != nil {
		p.LowStockThreshold = *req.LowStockThreshold
	}
	if req.SKU != nil {
		p.SKU = req.SKU
	}
	if req.Weight != nil {
		p.Weight = req.Weight
	}
	if req.WeightUnit != nil {
		p.WeightUnit = *req.WeightUnit
	}
	if req.Status != nil && *req.Status != "" {
		p.Status = *req.Status
	}
	if req.IsFeatured != nil {
		p.IsFeatured = *req.IsFeatured
	}
	if req.Brand != nil {
		p.Brand = req.Brand
	}
	if req.MetaTitle != nil {
		p.MetaTitle = req.MetaTitle
	}
	if req.MetaDescription != nil {
		p.MetaDescription = req.MetaDescription
	}
	if req.Tags != nil {
		tagsJSON, _ := json.Marshal(req.Tags)
		p.Tags = tagsJSON
	}
	if req.Length != nil || req.Width != nil || req.Height != nil {
		p.Dimensions = buildDimensionsJSON(req.Length, req.Width, req.Height, req.DimensionUnit)
	}
	if req.Attributes != nil {
		attrRows := attributeInputsToRows(p.ID, req.Attributes)
		_ = s.repo.ReplaceAttributesByProductID(ctx, p.ID, attrRows)
	}
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	s.publishProductEvent(ctx, event.ProductUpdated, p)
	// Reload from DB for correct updated_at and any trigger values
	return s.GetByID(ctx, id)
}

func (s *ProductService) Delete(ctx context.Context, id uuid.UUID) error {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		return err
	}
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return err
	}
	s.publishProductEvent(ctx, event.ProductDeleted, p)
	return nil
}

var validProductStatuses = map[string]bool{
	"draft": true, "pending_review": true, "active": true,
	"inactive": true, "archived": true, "discontinued": true,
}

func (s *ProductService) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	if !validProductStatuses[status] {
		return fmt.Errorf("invalid status: %s", status)
	}
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		return err
	}
	return s.repo.UpdateStatus(ctx, id, status)
}

func (s *ProductService) Publish(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	now := time.Now().UTC()
	if err := s.repo.SetPublishedAt(ctx, id, &now); err != nil {
		return nil, err
	}
	p.PublishedAt = &now
	s.publishProductEvent(ctx, event.ProductUpdated, p)
	return p, nil
}

func (s *ProductService) Unpublish(ctx context.Context, id uuid.UUID) error {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		return err
	}
	if err := s.repo.SetPublishedAt(ctx, id, nil); err != nil {
		return err
	}
	s.publishProductEvent(ctx, event.ProductUpdated, p)
	return nil
}

func (s *ProductService) productToDetailResponse(ctx context.Context, p *domain.Product) (*dto.ProductDetailResponse, error) {
	resp := &dto.ProductDetailResponse{
		ID:                p.ID.String(),
		VendorID:          p.VendorID.String(),
		Vendor:            &dto.VendorSummary{ID: p.VendorID.String()},
		Name:              p.Name,
		Slug:              p.Slug,
		SKU:               p.SKU,
		Description:       p.Description,
		ShortDescription:  p.ShortDesc,
		Price:             p.Price,
		ComparePrice:      p.ComparePrice,
		CostPrice:         p.CostPrice,
		Stock:             p.StockQuantity,
		StockStatus:       p.StockStatus,
		LowStockThreshold: p.LowStockThreshold,
		TrackInventory:    p.TrackInventory,
		AllowBackorder:    p.AllowBackorder,
		Weight:            p.Weight,
		WeightUnit:        p.WeightUnit,
		Status:            p.Status,
		IsFeatured:        p.IsFeatured,
		PublishedAt:       p.PublishedAt,
		MetaTitle:         p.MetaTitle,
		MetaDescription:   p.MetaDescription,
		RatingAvg:         p.RatingAvg,
		ReviewCount:       p.TotalReviews,
		ViewCount:         p.ViewCount,
		SoldCount:         p.TotalSold,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	}
	if p.ComparePrice != nil && *p.ComparePrice > p.Price && *p.ComparePrice > 0 {
		resp.DiscountPercentage = int((1 - p.Price/(*p.ComparePrice)) * 100)
	}
	if len(p.Tags) > 0 {
		_ = json.Unmarshal(p.Tags, &resp.Tags)
	}
	if len(p.Dimensions) > 0 {
		var dim struct {
			Length float64 `json:"length"`
			Width  float64 `json:"width"`
			Height float64 `json:"height"`
			Unit   string  `json:"unit"`
		}
		if _ = json.Unmarshal(p.Dimensions, &dim); dim.Length > 0 || dim.Width > 0 || dim.Height > 0 {
			resp.Length = &dim.Length
			resp.Width = &dim.Width
			resp.Height = &dim.Height
			if dim.Unit != "" {
				resp.DimensionUnit = dim.Unit
			} else {
				resp.DimensionUnit = "cm"
			}
		}
	}
	if p.CategoryID != nil {
		cat, err := s.categoryRepo.GetByID(ctx, *p.CategoryID)
		if err == nil && cat != nil {
			resp.Categories = []dto.CategorySummary{{
				ID:   cat.ID.String(),
				Name: cat.Name,
				Slug: cat.Slug,
				Path: cat.Path,
			}}
		}
	}
	// Optional: images, variants, attributes (require migrations 000004-000006)
	if imgs, err := s.repo.ListImagesByProductID(ctx, p.ID); err == nil && len(imgs) > 0 {
		resp.Images = make([]dto.ProductImageDetail, 0, len(imgs))
		for _, img := range imgs {
			thumb, medium := "", ""
			if img.ThumbnailURL != nil {
				thumb = *img.ThumbnailURL
			}
			resp.Images = append(resp.Images, dto.ProductImageDetail{
				ID:        img.ID.String(),
				URL:       img.ImageURL,
				Thumbnail: thumb,
				Medium:    medium,
				AltText:   ptrToString(img.AltText),
				SortOrder: img.Position,
				IsPrimary: img.IsPrimary,
			})
		}
	}
	if variants, err := s.repo.ListVariantsByProductID(ctx, p.ID); err == nil && len(variants) > 0 {
		resp.Variants = make([]dto.ProductVariantDetail, 0, len(variants))
		for _, v := range variants {
			price := p.Price
			if v.Price != nil {
				price = *v.Price
			} else {
				price += v.PriceAdjustment
			}
			opts := make(map[string]string)
			if len(v.Options) > 0 {
				_ = json.Unmarshal(v.Options, &opts)
			}
			imgURL := ""
			if v.ImageURL != nil {
				imgURL = *v.ImageURL
			}
			resp.Variants = append(resp.Variants, dto.ProductVariantDetail{
				ID:          v.ID.String(),
				Name:        v.Name,
				SKU:         v.SKU,
				Price:       price,
				Stock:       v.StockQuantity,
				IsAvailable: v.StockStatus == "in_stock" || v.StockQuantity > 0,
				Options:     opts,
				ImageURL:    imgURL,
			})
		}
	}
	if attrs, err := s.repo.ListAttributesByProductID(ctx, p.ID); err == nil && len(attrs) > 0 {
		resp.Attributes = make([]dto.AttributeItem, 0, len(attrs))
		for _, a := range attrs {
			key := a.AttributeKey
			if a.DisplayName != nil && *a.DisplayName != "" {
				key = *a.DisplayName
			}
			resp.Attributes = append(resp.Attributes, dto.AttributeItem{Key: key, Value: a.AttributeValue})
		}
	}
	return resp, nil
}

func ptrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func buildDimensionsJSON(length, width, height *float64, unit *string) []byte {
	if length == nil && width == nil && height == nil {
		return nil
	}
	l, w, h := 0.0, 0.0, 0.0
	if length != nil {
		l = *length
	}
	if width != nil {
		w = *width
	}
	if height != nil {
		h = *height
	}
	u := "cm"
	if unit != nil && *unit != "" {
		u = *unit
	}
	b, _ := json.Marshal(map[string]interface{}{"length": l, "width": w, "height": h, "unit": u})
	return b
}

func attributeInputsToRows(productID uuid.UUID, attrs []dto.AttributeInput) []repository.AttributeRow {
	rows := make([]repository.AttributeRow, 0, len(attrs))
	for _, a := range attrs {
		if strings.TrimSpace(a.Key) == "" {
			continue
		}
		keySlug := strings.ReplaceAll(slug.From(a.Key), "-", "_")
		if keySlug == "" {
			keySlug = "attr"
		}
		rows = append(rows, repository.AttributeRow{
			ProductID:      productID,
			AttributeKey:   keySlug,
			AttributeValue: a.Value,
			DisplayName:    strings.TrimSpace(a.Key),
		})
	}
	return rows
}

func (s *ProductService) requireProduct(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return p, nil
}

// publishProductEvent fires a best-effort event to RabbitMQ.
// Failures are logged but never block the caller.
func (s *ProductService) publishProductEvent(ctx context.Context, routingKey string, p *domain.Product) {
	if s.eventPub == nil {
		return
	}
	payload := map[string]any{
		"product_id":     p.ID.String(),
		"vendor_id":      p.VendorID.String(),
		"name":           p.Name,
		"slug":           p.Slug,
		"status":         p.Status,
		"price":          p.Price,
		"stock_quantity":  p.StockQuantity,
		"stock_status":   p.StockStatus,
		"is_featured":    p.IsFeatured,
		"rating_avg":     p.RatingAvg,
		"currency":       p.Currency,
	}
	if p.CategoryID != nil {
		payload["category_id"] = p.CategoryID.String()
	}
	if p.Description != nil {
		payload["description"] = *p.Description
	}
	if p.ShortDesc != nil {
		payload["short_description"] = *p.ShortDesc
	}
	if p.Brand != nil {
		payload["brand"] = *p.Brand
	}
	if p.SKU != nil {
		payload["sku"] = *p.SKU
	}
	if len(p.Tags) > 0 {
		payload["tags"] = json.RawMessage(p.Tags)
	}
	_ = s.eventPub.Publish(ctx, routingKey, payload)
}

func variantStockStatus(qty int) string {
	if qty <= 0 {
		return "out_of_stock"
	}
	return "in_stock"
}

func normalizeSKU(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func (s *ProductService) variantToItem(v *domain.ProductVariant, basePrice float64) dto.ProductVariantItem {
	opts := map[string]string{}
	if len(v.Options) > 0 {
		_ = json.Unmarshal(v.Options, &opts)
	}
	effective := basePrice
	if v.Price != nil {
		effective = *v.Price
	} else {
		effective = basePrice + v.PriceAdjustment
	}
	img := ""
	if v.ImageURL != nil {
		img = *v.ImageURL
	}
	avail := v.IsActive && (v.StockStatus == "in_stock" || v.StockQuantity > 0)
	return dto.ProductVariantItem{
		ID:              v.ID.String(),
		ProductID:       v.ProductID.String(),
		Name:            v.Name,
		SKU:             v.SKU,
		Price:           effective,
		PriceAdjustment: v.PriceAdjustment,
		Stock:           v.StockQuantity,
		IsAvailable:     avail,
		Options:         opts,
		ImageURL:        img,
		CreatedAt:       v.CreatedAt,
	}
}

func (s *ProductService) imageToItem(img *domain.ProductImage) dto.ProductImageItem {
	thumb := ""
	if img.ThumbnailURL != nil {
		thumb = *img.ThumbnailURL
	}
	return dto.ProductImageItem{
		ID:        img.ID.String(),
		URL:       img.ImageURL,
		Thumbnail: thumb,
		Medium:    "",
		AltText:   ptrToString(img.AltText),
		SortOrder: img.Position,
		IsPrimary: img.IsPrimary,
	}
}

func (s *ProductService) imageToUploaded(img *domain.ProductImage) dto.ProductImageUploadedData {
	thumb := ""
	if img.ThumbnailURL != nil {
		thumb = *img.ThumbnailURL
	}
	return dto.ProductImageUploadedData{
		ID:        img.ID.String(),
		URL:       img.ImageURL,
		Thumbnail: thumb,
		Medium:    "",
		AltText:   ptrToString(img.AltText),
		IsPrimary: img.IsPrimary,
	}
}

// ListVariants GET /products/:id/variants
func (s *ProductService) ListVariants(ctx context.Context, productID uuid.UUID) ([]dto.ProductVariantItem, error) {
	p, err := s.requireProduct(ctx, productID)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.ListVariantsByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ProductVariantItem, 0, len(rows))
	for _, v := range rows {
		out = append(out, s.variantToItem(v, p.Price))
	}
	return out, nil
}

// CreateVariant POST /products/:id/variants
func (s *ProductService) CreateVariant(ctx context.Context, productID uuid.UUID, req dto.CreateVariantRequest) (*dto.ProductVariantItem, error) {
	p, err := s.requireProduct(ctx, productID)
	if err != nil {
		return nil, err
	}
	skuPtr := normalizeSKU(req.SKU)
	if skuPtr != nil {
		exists, err := s.repo.VariantSKUExists(ctx, p.VendorID, *skuPtr, nil)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrVariantSKUExists
		}
	}
	optsJSON := []byte("{}")
	if len(req.Options) > 0 {
		optsJSON, _ = json.Marshal(req.Options)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	v := &domain.ProductVariant{
		ID:              id,
		ProductID:       productID,
		VendorID:        p.VendorID,
		SKU:             skuPtr,
		Name:            req.Name,
		Options:         optsJSON,
		Price:           req.Price,
		PriceAdjustment: 0,
		StockQuantity:   req.Stock,
		StockStatus:     variantStockStatus(req.Stock),
		ImageURL:        req.ImageURL,
		IsActive:        true,
		IsDefault:       false,
	}
	if err := s.repo.CreateVariant(ctx, v); err != nil {
		return nil, err
	}
	item := s.variantToItem(v, p.Price)
	return &item, nil
}

// UpdateVariant PUT /products/:id/variants/:variantId
func (s *ProductService) UpdateVariant(ctx context.Context, productID, variantID uuid.UUID, req dto.UpdateVariantRequest) (*dto.ProductVariantItem, error) {
	p, err := s.requireProduct(ctx, productID)
	if err != nil {
		return nil, err
	}
	v, err := s.repo.GetVariantByIDForProduct(ctx, productID, variantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVariantNotFound
		}
		return nil, err
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		v.Name = strings.TrimSpace(*req.Name)
	}
	if req.SKU != nil {
		skuPtr := normalizeSKU(req.SKU)
		if skuPtr != nil {
			exists, err := s.repo.VariantSKUExists(ctx, p.VendorID, *skuPtr, &variantID)
			if err != nil {
				return nil, err
			}
			if exists {
				return nil, ErrVariantSKUExists
			}
		}
		v.SKU = skuPtr
	}
	if req.Price != nil {
		v.Price = req.Price
	}
	if req.PriceAdjustment != nil {
		v.PriceAdjustment = *req.PriceAdjustment
	}
	if req.Stock != nil && *req.Stock >= 0 {
		v.StockQuantity = *req.Stock
		v.StockStatus = variantStockStatus(*req.Stock)
	}
	if req.Options != nil {
		optsJSON, _ := json.Marshal(req.Options)
		v.Options = optsJSON
	}
	if req.ImageURL != nil {
		v.ImageURL = req.ImageURL
	}
	if req.IsActive != nil {
		v.IsActive = *req.IsActive
	}
	if err := s.repo.SaveVariant(ctx, v); err != nil {
		return nil, err
	}
	item := s.variantToItem(v, p.Price)
	return &item, nil
}

// DeleteVariant DELETE /products/:id/variants/:variantId
func (s *ProductService) DeleteVariant(ctx context.Context, productID, variantID uuid.UUID) error {
	if _, err := s.requireProduct(ctx, productID); err != nil {
		return err
	}
	if err := s.repo.SoftDeleteVariant(ctx, productID, variantID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrVariantNotFound
		}
		return err
	}
	return nil
}

// ListImages GET /products/:id/images
func (s *ProductService) ListImages(ctx context.Context, productID uuid.UUID) ([]dto.ProductImageItem, error) {
	if _, err := s.requireProduct(ctx, productID); err != nil {
		return nil, err
	}
	rows, err := s.repo.ListImagesByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ProductImageItem, 0, len(rows))
	for _, img := range rows {
		out = append(out, s.imageToItem(img))
	}
	return out, nil
}

func (s *ProductService) persistProductImage(ctx context.Context, productID, imageID uuid.UUID, data []byte, ext string) (url string, localFullPath string, err error) {
	_ = ctx // used by media client internally
	if s.mediaClient != nil {
		folder := fmt.Sprintf("products/%s", productID.String())
		publicID := fmt.Sprintf("iqmalrpedia/products/%s/%s", productID.String(), imageID.String())
		u, err := s.mediaClient.UploadImage(data, folder, publicID)
		return u, "", err
	}
	if s.storageRoot == "" {
		return "", "", ErrMediaNotConfigured
	}
	filename := imageID.String() + ext
	rel, fullPath, err := media.SaveProductFile(s.storageRoot, productID, filename, data)
	if err != nil {
		return "", "", err
	}
	return media.PublicURL(s.mediaBaseURL, rel), fullPath, nil
}

// UploadProductImage POST /products/:id/images (multipart body read by service)
func (s *ProductService) UploadProductImage(ctx context.Context, productID uuid.UUID, src io.Reader, altText *string, sortOrder *int, isPrimary bool) (*dto.ProductImageUploadedData, error) {
	if _, err := s.requireProduct(ctx, productID); err != nil {
		return nil, err
	}
	imgID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	data, ext, err := media.ReadLimitedImage(src, media.MaxProductImageBytes)
	if err != nil {
		return nil, err
	}
	publicURL, fullPath, err := s.persistProductImage(ctx, productID, imgID, data, ext)
	if err != nil {
		return nil, err
	}
	pos, err := s.repo.NextImagePosition(ctx, productID)
	if err != nil {
		if fullPath != "" {
			_ = os.Remove(fullPath)
		}
		return nil, err
	}
	if sortOrder != nil && *sortOrder >= 0 {
		pos = *sortOrder
	}
	var alt *string
	if altText != nil {
		t := strings.TrimSpace(*altText)
		if len(t) > 255 {
			t = t[:255]
		}
		alt = &t
	}
	thumb := publicURL
	img := &domain.ProductImage{
		ID:           imgID,
		ProductID:    productID,
		VariantID:    nil,
		ImageURL:     publicURL,
		ThumbnailURL: &thumb,
		AltText:      alt,
		Position:     pos,
		IsPrimary:    isPrimary,
	}
	if err := s.repo.CreateProductImage(ctx, img); err != nil {
		if fullPath != "" {
			_ = os.Remove(fullPath)
		}
		return nil, err
	}
	out := s.imageToUploaded(img)
	return &out, nil
}

// UpdateProductImage PUT /products/:id/images/:imageId
func (s *ProductService) UpdateProductImage(ctx context.Context, productID, imageID uuid.UUID, req dto.UpdateProductImageRequest) (*dto.ProductImageItem, error) {
	if _, err := s.requireProduct(ctx, productID); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetImageByIDForProduct(ctx, productID, imageID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrImageNotFound
		}
		return nil, err
	}
	if err := s.repo.PatchProductImage(ctx, productID, imageID, req.AltText, req.SortOrder, req.IsPrimary); err != nil {
		return nil, err
	}
	img, err := s.repo.GetImageByIDForProduct(ctx, productID, imageID)
	if err != nil {
		return nil, err
	}
	item := s.imageToItem(img)
	return &item, nil
}

// DeleteProductImage DELETE /products/:id/images/:imageId
func (s *ProductService) DeleteProductImage(ctx context.Context, productID, imageID uuid.UUID) error {
	if _, err := s.requireProduct(ctx, productID); err != nil {
		return err
	}
	if err := s.repo.SoftDeleteProductImage(ctx, productID, imageID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrImageNotFound
		}
		return err
	}
	return nil
}

// SetPrimaryProductImage PUT /products/:id/images/:imageId/primary
func (s *ProductService) SetPrimaryProductImage(ctx context.Context, productID, imageID uuid.UUID) (*dto.ProductImageItem, error) {
	if _, err := s.requireProduct(ctx, productID); err != nil {
		return nil, err
	}
	if err := s.repo.SetPrimaryProductImage(ctx, productID, imageID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrImageNotFound
		}
		return nil, err
	}
	img, err := s.repo.GetImageByIDForProduct(ctx, productID, imageID)
	if err != nil {
		return nil, err
	}
	item := s.imageToItem(img)
	return &item, nil
}
