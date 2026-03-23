package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/repository"
)

var (
	ErrNotFound      = errors.New("vendor not found")
	ErrAlreadyVendor = errors.New("user already has a store")
	ErrSlugTaken     = errors.New("store slug already taken")
)

type VendorService struct {
	repo *repository.VendorRepository
}

func NewVendorService(repo *repository.VendorRepository) *VendorService {
	return &VendorService{repo: repo}
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func slugifyName(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = nonSlugChars.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "toko"
	}
	return s
}

func (s *VendorService) allocateSlug(ctx context.Context, base string) (string, error) {
	slug := base
	for i := 0; i < 50; i++ {
		exists, err := s.repo.SlugExists(ctx, slug)
		if err != nil {
			return "", err
		}
		if !exists {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%s", base, strings.ReplaceAll(uuid.New().String(), "-", "")[:8])
	}
	return "", ErrSlugTaken
}

func (s *VendorService) Create(ctx context.Context, ownerID uuid.UUID, req *dto.CreateVendorRequest) (*dto.CreateVendorData, error) {
	ok, err := s.repo.ExistsByOwnerID(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	if ok {
		return nil, ErrAlreadyVendor
	}

	businessType := req.BusinessType
	if businessType == "" {
		businessType = "individual"
	}
	country := strings.TrimSpace(req.Country)
	if country == "" {
		country = "Indonesia"
	}

	baseSlug := slugifyName(req.Name)
	slug, err := s.allocateSlug(ctx, baseSlug)
	if err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	store := &domain.VendorStore{
		ID:            id,
		OwnerID:       ownerID,
		Name:          req.Name,
		Slug:          slug,
		Description:   req.Description,
		ContactEmail:  req.ContactEmail,
		ContactPhone:  req.ContactPhone,
		BusinessType:  businessType,
		TaxID:         req.TaxID,
		Status:        "pending",
		AddressLine1:  req.AddressLine1,
		AddressLine2:  req.AddressLine2,
		City:          req.City,
		State:         req.State,
		PostalCode:    req.PostalCode,
		Country:       country,
		Website:       req.Website,
		Instagram:     req.Instagram,
	}

	if err := s.repo.Create(ctx, store); err != nil {
		return nil, mapVendorCreateErr(err)
	}

	return &dto.CreateVendorData{
		ID:        store.ID,
		OwnerID:   store.OwnerID,
		Name:      store.Name,
		Slug:      store.Slug,
		Status:    store.Status,
		CreatedAt: store.CreatedAt,
	}, nil
}

func (s *VendorService) List(ctx context.Context, page, limit int, search, status, sort, order string) (*dto.ListVendorsData, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	st := status
	if st == "" {
		st = "active"
	}

	sortField := sort
	switch sortField {
	case "created_at", "name", "rating_avg":
	default:
		sortField = "created_at"
	}

	offset := (page - 1) * limit
	rows, total, err := s.repo.List(ctx, repository.ListFilters{
		Search: search,
		Status: st,
		Sort:   sortField,
		Order:  order,
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		return nil, err
	}

	items := make([]dto.VendorListItem, 0, len(rows))
	for _, v := range rows {
		items = append(items, dto.VendorListItem{
			ID:            v.ID,
			Name:          v.Name,
			Slug:          v.Slug,
			LogoURL:       v.LogoURL,
			Description:   v.Description,
			RatingAvg:     v.RatingAvg,
			TotalProducts: v.TotalProducts,
			TotalReviews:  v.TotalReviews,
			City:          v.City,
			IsVerified:    v.VerifiedAt != nil,
		})
	}

	totalPages := 0
	if limit > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	return &dto.ListVendorsData{
		Vendors: items,
		Pagination: dto.Pagination{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *VendorService) GetByID(ctx context.Context, id uuid.UUID, viewerUserID uuid.UUID) (*dto.VendorDetail, error) {
	v, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, ErrNotFound
	}
	if !s.canView(v, viewerUserID) {
		return nil, ErrNotFound
	}
	return mapVendorDetail(v), nil
}

func (s *VendorService) GetBySlug(ctx context.Context, slug string, viewerUserID uuid.UUID) (*dto.VendorDetail, error) {
	v, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, ErrNotFound
	}
	if !s.canView(v, viewerUserID) {
		return nil, ErrNotFound
	}
	return mapVendorDetail(v), nil
}

func (s *VendorService) canView(v *domain.VendorStore, viewer uuid.UUID) bool {
	if v.Status == "active" {
		return true
	}
	if viewer != uuid.Nil && v.OwnerID == viewer {
		return true
	}
	return false
}

func mapVendorCreateErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if strings.Contains(pgErr.ConstraintName, "owner_id") {
			return ErrAlreadyVendor
		}
		return ErrSlugTaken
	}
	msg := err.Error()
	if strings.Contains(msg, "23505") || strings.Contains(msg, "duplicate key") {
		if strings.Contains(msg, "owner_id") {
			return ErrAlreadyVendor
		}
		return ErrSlugTaken
	}
	return err
}

func mapVendorDetail(v *domain.VendorStore) *dto.VendorDetail {
	return &dto.VendorDetail{
		ID:            v.ID,
		OwnerID:       v.OwnerID,
		Name:          v.Name,
		Slug:          v.Slug,
		Description:   v.Description,
		LogoURL:       v.LogoURL,
		BannerURL:     v.BannerURL,
		ContactEmail:  v.ContactEmail,
		ContactPhone:  v.ContactPhone,
		BusinessType:  v.BusinessType,
		Status:        v.Status,
		Address: dto.VendorAddress{
			AddressLine1: v.AddressLine1,
			AddressLine2: v.AddressLine2,
			City:         v.City,
			State:        v.State,
			PostalCode:   v.PostalCode,
			Country:      v.Country,
		},
		TotalProducts: v.TotalProducts,
		TotalSales:    v.TotalSales,
		RatingAvg:     v.RatingAvg,
		TotalReviews:  v.TotalReviews,
		IsVerified:    v.VerifiedAt != nil,
		JoinedAt:      v.CreatedAt,
		SocialMedia: dto.VendorSocial{
			Website:   v.Website,
			Instagram: v.Instagram,
			Facebook:  v.Facebook,
			Twitter:   v.Twitter,
			TikTok:    v.TikTok,
		},
	}
}
