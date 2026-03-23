package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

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
		ID:           p.ID.String(),
		VendorID:     p.VendorID.String(),
		Name:         p.Name,
		Slug:         p.Slug,
		SKU:          p.SKU,
		ShortDescription: p.ShortDesc,
		Price:        p.Price,
		ComparePrice: p.ComparePrice,
		Stock:        p.StockQuantity,
		StockStatus:  p.StockStatus,
		Status:       p.Status,
		IsPublished:  p.PublishedAt != nil,
		IsFeatured:  p.IsFeatured,
		RatingAvg:    p.RatingAvg,
		ReviewCount:  p.TotalReviews,
		SoldCount:    p.TotalSold,
		CreatedAt:    p.CreatedAt,
	}
	resp.Vendor = &dto.VendorSummary{ID: p.VendorID.String()}
	if p.ComparePrice != nil && *p.ComparePrice > p.Price && *p.ComparePrice > 0 {
		resp.DiscountPercentage = int((1 - p.Price/(*p.ComparePrice)) * 100)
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

func (s *ProductService) productToDetailResponse(ctx context.Context, p *domain.Product) (*dto.ProductDetailResponse, error) {
	resp := &dto.ProductDetailResponse{
		ID:                p.ID.String(),
		VendorID:          p.VendorID.String(),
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
	return resp, nil
}
