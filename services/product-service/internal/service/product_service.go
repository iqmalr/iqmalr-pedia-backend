package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/product-service/pkg/slug"
	"gorm.io/gorm"
)

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrProductSlugExists = errors.New("product slug already exists for this vendor")
)

type ProductService struct {
	repo         *repository.ProductRepository
	categoryRepo *repository.CategoryRepository
}

func NewProductService(repo *repository.ProductRepository, categoryRepo *repository.CategoryRepository) *ProductService {
	return &ProductService{repo: repo, categoryRepo: categoryRepo}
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

	slugStr := slug.From(req.Name)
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
		Name:              req.Name,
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
	if len(req.Attributes) > 0 {
		attrRows := attributeInputsToRows(p.ID, req.Attributes)
		_ = s.repo.ReplaceAttributesByProductID(ctx, p.ID, attrRows)
	}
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
		p.Name = *req.Name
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
		p.Description = req.Description
	}
	if req.ShortDescription != nil {
		p.ShortDesc = req.ShortDescription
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
	// Reload from DB for correct updated_at and any trigger values
	return s.GetByID(ctx, id)
}

func (s *ProductService) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		return err
	}
	return s.repo.SoftDelete(ctx, id)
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
	return p, nil
}

func (s *ProductService) Unpublish(ctx context.Context, id uuid.UUID) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		return err
	}
	return s.repo.SetPublishedAt(ctx, id, nil)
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
