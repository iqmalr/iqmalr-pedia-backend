package service

import (
	"context"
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
	ErrCategoryNotFound     = errors.New("category not found")
	ErrCategorySlugExists   = errors.New("category slug already exists")
	ErrCategoryHasProducts  = errors.New("cannot delete category that has products")
)

type CategoryService struct {
	repo        *repository.CategoryRepository
	productRepo *repository.ProductRepository
}

func NewCategoryService(repo *repository.CategoryRepository, productRepo *repository.ProductRepository) *CategoryService {
	return &CategoryService{repo: repo, productRepo: productRepo}
}

func (s *CategoryService) List(ctx context.Context, parentID *uuid.UUID, level *int, isActive *bool, sort, order string) ([]*dto.CategoryResponse, error) {
	f := repository.ListCategoriesFilter{Sort: sort, Order: order}
	f.ParentID = parentID
	f.Level = level
	f.IsActive = isActive
	list, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, err
	}
	out := make([]*dto.CategoryResponse, len(list))
	for i, c := range list {
		out[i] = categoryToResponse(c)
	}
	return out, nil
}

func (s *CategoryService) GetTree(ctx context.Context, activeOnly bool) ([]*dto.CategoryTreeNode, error) {
	roots, err := s.repo.ListRoots(ctx, activeOnly)
	if err != nil {
		return nil, err
	}
	out := make([]*dto.CategoryTreeNode, 0, len(roots))
	for _, r := range roots {
		node, err := s.buildTree(ctx, r, activeOnly)
		if err != nil {
			return nil, err
		}
		out = append(out, node)
	}
	return out, nil
}

func (s *CategoryService) buildTree(ctx context.Context, c *domain.Category, activeOnly bool) (*dto.CategoryTreeNode, error) {
	children, err := s.repo.ListChildren(ctx, c.ID, activeOnly)
	if err != nil {
		return nil, err
	}
	node := &dto.CategoryTreeNode{
		ID:    c.ID,
		Name:  c.Name,
		Slug:  c.Slug,
		Level: c.Level,
	}
	for _, ch := range children {
		childNode, err := s.buildTree(ctx, ch, activeOnly)
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, childNode)
	}
	return node, nil
}

func (s *CategoryService) GetByID(ctx context.Context, id uuid.UUID) (*dto.CategoryDetailResponse, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	resp := categoryToDetailResponse(c)
	if c.ParentID != nil {
		parent, _ := s.repo.GetByID(ctx, *c.ParentID)
		if parent != nil {
			resp.Parent = categoryToResponse(parent)
		}
	}
	children, _ := s.repo.ListChildren(ctx, c.ID, false)
	for _, ch := range children {
		resp.Children = append(resp.Children, categoryToResponse(ch))
	}
	return resp, nil
}

func (s *CategoryService) GetBySlug(ctx context.Context, slugStr string) (*dto.CategoryDetailResponse, error) {
	c, err := s.repo.GetBySlug(ctx, slugStr)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	resp := categoryToDetailResponse(c)
	if c.ParentID != nil {
		parent, _ := s.repo.GetByID(ctx, *c.ParentID)
		if parent != nil {
			resp.Parent = categoryToResponse(parent)
		}
	}
	children, _ := s.repo.ListChildren(ctx, c.ID, false)
	for _, ch := range children {
		resp.Children = append(resp.Children, categoryToResponse(ch))
	}
	return resp, nil
}

func (s *CategoryService) Create(ctx context.Context, req dto.CreateCategoryRequest) (*domain.Category, error) {
	slugStr := slug.From(req.Name)
	if slugStr == "" {
		return nil, fmt.Errorf("invalid name for slug")
	}
	exists, err := s.repo.ExistsSlug(ctx, slugStr, nil)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrCategorySlugExists
	}
	level := 0
	var path string
	var parentID *uuid.UUID
	if req.ParentID != nil {
		parent, err := s.repo.GetByID(ctx, *req.ParentID)
		if err != nil || parent == nil {
			return nil, ErrCategoryNotFound
		}
		parentID = req.ParentID
		level = parent.Level + 1
		if level > 4 {
			return nil, fmt.Errorf("max category level exceeded")
		}
		if parent.Path != nil && *parent.Path != "" {
			path = *parent.Path + "/" + slugStr
		} else {
			path = "/" + slugStr
		}
	} else {
		path = "/" + slugStr
	}
	pos := req.Position
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	isFeatured := false
	if req.IsFeatured != nil {
		isFeatured = *req.IsFeatured
	}
	c := &domain.Category{
		ID:             uuid.Must(uuid.NewV7()),
		ParentID:       parentID,
		Name:           req.Name,
		Slug:           slugStr,
		Description:    req.Description,
		IconURL:        req.IconURL,
		ImageURL:       req.ImageURL,
		Level:          level,
		Path:           &path,
		Position:       pos,
		IsActive:       isActive,
		IsFeatured:     isFeatured,
		MetaTitle:      nil,
		MetaDescription: nil,
		TotalProducts:  0,
		TotalChildren:  0,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *CategoryService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateCategoryRequest) (*domain.Category, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	if req.Name != nil {
		c.Name = *req.Name
	}
	if req.Description != nil {
		c.Description = req.Description
	}
	if req.IconURL != nil {
		c.IconURL = req.IconURL
	}
	if req.ImageURL != nil {
		c.ImageURL = req.ImageURL
	}
	if req.Position != nil {
		c.Position = *req.Position
	}
	if req.IsActive != nil {
		c.IsActive = *req.IsActive
	}
	if req.IsFeatured != nil {
		c.IsFeatured = *req.IsFeatured
	}
	if err := s.repo.Update(ctx, c); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *CategoryService) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCategoryNotFound
		}
		return err
	}
	count, err := s.productRepo.CountByCategoryID(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrCategoryHasProducts
	}
	return s.repo.SoftDelete(ctx, id)
}

func categoryToResponse(c *domain.Category) *dto.CategoryResponse {
	r := &dto.CategoryResponse{
		ID:             c.ID,
		ParentID:       c.ParentID,
		Name:           c.Name,
		Slug:           c.Slug,
		Description:    c.Description,
		IconURL:        c.IconURL,
		ImageURL:       c.ImageURL,
		Level:          c.Level,
		Path:           c.Path,
		SortOrder:      c.Position,
		IsActive:       c.IsActive,
		IsFeatured:     c.IsFeatured,
		ProductCount:   c.TotalProducts,
		ChildrenCount:  c.TotalChildren,
		CreatedAt:      c.CreatedAt,
	}
	return r
}

func categoryToDetailResponse(c *domain.Category) *dto.CategoryDetailResponse {
	return &dto.CategoryDetailResponse{
		CategoryResponse: *categoryToResponse(c),
	}
}
