package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/media"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/pkg/sanitizer"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)


var (
	ErrNotFound           = errors.New("vendor not found")
	ErrAlreadyVendor      = errors.New("user already has a store")
	ErrSlugTaken          = errors.New("store slug already taken")
	ErrForbiddenUpload    = errors.New("not authorized to upload media for this vendor")
	ErrMediaNotConfigured = errors.New("media upload not configured (set MEDIA_SERVICE_URL or local STORAGE_ROOT)")
	ErrNoUpdateFields     = errors.New("no fields to update")
)

type VendorService struct {
	repo         VendorRepository
	mediaClient  *client.MediaClient
	storageRoot  string
	mediaBaseURL string
	eventPub     event.Publisher
}

func NewVendorService(repo VendorRepository, mediaClient *client.MediaClient, storageRoot, mediaBaseURL string, eventPub event.Publisher) *VendorService {
	return &VendorService{
		repo:         repo,
		mediaClient:  mediaClient,
		storageRoot:  storageRoot,
		mediaBaseURL: strings.TrimRight(mediaBaseURL, "/"),
		eventPub:     eventPub,
	}
}

// publishVendorEvent fires a best-effort event to RabbitMQ.
// Failures are logged but never block the caller.
func (s *VendorService) publishVendorEvent(ctx context.Context, routingKey string, v *domain.VendorStore) {
	if s.eventPub == nil {
		return
	}
	payload := map[string]any{
		"vendor_id": v.ID.String(),
		"name":      v.Name,
		"slug":      v.Slug,
		"status":    v.Status,
	}
	if v.OwnerID != uuid.Nil {
		payload["user_id"] = v.OwnerID.String()
	}
	_ = s.eventPub.Publish(ctx, routingKey, payload)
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

	// Sanitize free-text fields before persisting (ADR-006).
	name := sanitizer.SanitizeStrict(req.Name)
	description := sanitizer.SanitizeStrict(req.Description)
	addressLine1 := sanitizer.SanitizeStrict(req.AddressLine1)
	addressLine2 := sanitizer.SanitizeStrict(req.AddressLine2)
	city := sanitizer.SanitizeStrict(req.City)
	state := sanitizer.SanitizeStrict(req.State)

	baseSlug := slugifyName(name)
	slug, err := s.allocateSlug(ctx, baseSlug)
	if err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	store := &domain.VendorStore{
		ID:           id,
		OwnerID:      ownerID,
		Name:         name,
		Slug:         slug,
		Description:  description,
		ContactEmail: req.ContactEmail,
		ContactPhone: req.ContactPhone,
		BusinessType: businessType,
		TaxID:        req.TaxID,
		Status:       "pending",
		LogoURL:      "https://placehold.co/200x200?text=" + slug,
		BannerURL:    "https://placehold.co/1200x400?text=" + slug,
		AddressLine1: addressLine1,
		AddressLine2: addressLine2,
		City:         city,
		State:        state,
		PostalCode:   req.PostalCode,
		Country:      country,
		Website:      req.Website,
		Instagram:    req.Instagram,
	}

	if err := s.repo.Create(ctx, store); err != nil {
		return nil, mapVendorCreateErr(err)
	}
	s.publishVendorEvent(ctx, event.VendorCreated, store)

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

func profileUpdateMap(req *dto.UpdateVendorRequest) map[string]interface{} {
	m := make(map[string]interface{})
	if req.Name != nil {
		m["name"] = sanitizer.SanitizeStrict(*req.Name)
	}
	if req.Description != nil {
		m["description"] = sanitizer.SanitizeStrict(*req.Description)
	}
	if req.ContactEmail != nil {
		m["contact_email"] = *req.ContactEmail
	}
	if req.ContactPhone != nil {
		m["contact_phone"] = *req.ContactPhone
	}
	if req.BusinessType != nil {
		m["business_type"] = *req.BusinessType
	}
	if req.TaxID != nil {
		m["tax_id"] = *req.TaxID
	}
	if req.AddressLine1 != nil {
		m["address_line1"] = sanitizer.SanitizeStrict(*req.AddressLine1)
	}
	if req.AddressLine2 != nil {
		m["address_line2"] = sanitizer.SanitizeStrict(*req.AddressLine2)
	}
	if req.City != nil {
		m["city"] = sanitizer.SanitizeStrict(*req.City)
	}
	if req.State != nil {
		m["state"] = sanitizer.SanitizeStrict(*req.State)
	}
	if req.PostalCode != nil {
		m["postal_code"] = *req.PostalCode
	}
	if req.Country != nil {
		c := strings.TrimSpace(*req.Country)
		if c != "" {
			m["country"] = c
		}
	}
	if req.Website != nil {
		m["website"] = *req.Website
	}
	if req.Instagram != nil {
		m["instagram"] = *req.Instagram
	}
	if req.Facebook != nil {
		m["facebook"] = *req.Facebook
	}
	if req.Twitter != nil {
		m["twitter"] = *req.Twitter
	}
	if req.TikTok != nil {
		m["tiktok"] = *req.TikTok
	}
	return m
}

// Update memperbarui profil toko; pemilik atau admin tim (sama seperti upload media).
func (s *VendorService) Update(ctx context.Context, vendorID, actorID uuid.UUID, req *dto.UpdateVendorRequest) (*dto.UpdateVendorData, error) {
	if err := EnsureTeamAdmin(ctx, s.repo, vendorID, actorID); err != nil {
		return nil, err
	}
	fields := profileUpdateMap(req)
	if len(fields) == 0 {
		return nil, ErrNoUpdateFields
	}
	if err := s.repo.UpdateProfileFields(ctx, vendorID, fields); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	v, err := s.repo.GetByID(ctx, vendorID)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, ErrNotFound
	}
	s.publishVendorEvent(ctx, event.VendorUpdated, v)
	return &dto.UpdateVendorData{
		ID:        v.ID,
		Name:      v.Name,
		UpdatedAt: v.UpdatedAt,
	}, nil
}

// UpdateStatus mengubah status toko; hanya untuk admin platform (JWT role admin).
func (s *VendorService) UpdateStatus(ctx context.Context, vendorID, adminUserID uuid.UUID, req *dto.UpdateVendorStatusRequest) (*dto.UpdateVendorStatusData, error) {
	v, err := s.repo.GetByID(ctx, vendorID)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, ErrNotFound
	}

	v.Status = req.Status
	reason := strings.TrimSpace(req.Reason)

	switch req.Status {
	case "active":
		t := time.Now().UTC()
		v.ApprovedAt = &t
		v.ApprovedBy = &adminUserID
		v.RejectionReason = ""
	case "suspended", "rejected":
		v.ApprovedAt = nil
		v.ApprovedBy = nil
		v.RejectionReason = reason
	case "pending":
		v.ApprovedAt = nil
		v.ApprovedBy = nil
		v.RejectionReason = reason
	}

	if err := s.repo.Save(ctx, v); err != nil {
		return nil, err
	}

	// Publish status change event for notification-service.
	routingKey := "vendor." + v.Status // vendor.active, vendor.suspended, vendor.rejected, vendor.pending
	s.publishVendorEvent(ctx, routingKey, v)

	return &dto.UpdateVendorStatusData{
		ID:         v.ID,
		Status:     v.Status,
		ApprovedAt: v.ApprovedAt,
		ApprovedBy: v.ApprovedBy,
	}, nil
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

func (s *VendorService) authorizeMediaUpload(ctx context.Context, vendorID, userID uuid.UUID) error {
	store, err := s.repo.GetByID(ctx, vendorID)
	if err != nil {
		return err
	}
	if store == nil {
		return ErrNotFound
	}
	if store.OwnerID == userID {
		return nil
	}
	m, err := s.repo.FindActiveMembership(ctx, vendorID, userID)
	if err != nil {
		return err
	}
	if m == nil {
		return ErrForbiddenUpload
	}
	if m.Role == "owner" || m.Role == "admin" {
		return nil
	}
	return ErrForbiddenUpload
}

func (s *VendorService) UploadLogo(ctx context.Context, vendorID, userID uuid.UUID, r io.Reader) (string, error) {
	if err := s.authorizeMediaUpload(ctx, vendorID, userID); err != nil {
		return "", err
	}
	data, ext, err := media.ReadLimitedImage(r, media.MaxLogoBytes)
	if err != nil {
		return "", err
	}
	publicID := fmt.Sprintf("iqmalrpedia/vendors/%s/logo", vendorID.String())
	url, fullPath, err := s.persistVendorImage(ctx, vendorID, data, ext, publicID, "logo")
	if err != nil {
		return "", err
	}
	if err := s.repo.UpdateLogoURL(ctx, vendorID, url); err != nil {
		if fullPath != "" {
			_ = os.Remove(fullPath)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrNotFound
		}
		return "", err
	}
	return url, nil
}

func (s *VendorService) UploadBanner(ctx context.Context, vendorID, userID uuid.UUID, r io.Reader) (string, error) {
	if err := s.authorizeMediaUpload(ctx, vendorID, userID); err != nil {
		return "", err
	}
	data, ext, err := media.ReadLimitedImage(r, media.MaxBannerBytes)
	if err != nil {
		return "", err
	}
	publicID := fmt.Sprintf("iqmalrpedia/vendors/%s/banner", vendorID.String())
	url, fullPath, err := s.persistVendorImage(ctx, vendorID, data, ext, publicID, "banner")
	if err != nil {
		return "", err
	}
	if err := s.repo.UpdateBannerURL(ctx, vendorID, url); err != nil {
		if fullPath != "" {
			_ = os.Remove(fullPath)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrNotFound
		}
		return "", err
	}
	return url, nil
}

func (s *VendorService) persistVendorImage(ctx context.Context, vendorID uuid.UUID, data []byte, ext, publicID, localBaseName string) (url string, localFullPath string, err error) {
	_ = ctx // used by media client internally
	if s.mediaClient != nil {
		folder := fmt.Sprintf("vendors/%s", vendorID.String())
		u, err := s.mediaClient.UploadImage(data, folder, publicID)
		return u, "", err
	}
	if s.storageRoot == "" {
		return "", "", ErrMediaNotConfigured
	}
	filename := localBaseName + ext
	rel, fullPath, err := media.SaveVendorFile(s.storageRoot, vendorID, filename, data)
	if err != nil {
		return "", "", err
	}
	return media.PublicURL(s.mediaBaseURL, rel), fullPath, nil
}

func mapVendorDetail(v *domain.VendorStore) *dto.VendorDetail {
	return &dto.VendorDetail{
		ID:           v.ID,
		OwnerID:      v.OwnerID,
		Name:         v.Name,
		Slug:         v.Slug,
		Description:  v.Description,
		LogoURL:      v.LogoURL,
		BannerURL:    v.BannerURL,
		ContactEmail: v.ContactEmail,
		ContactPhone: v.ContactPhone,
		BusinessType: v.BusinessType,
		Status:       v.Status,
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
