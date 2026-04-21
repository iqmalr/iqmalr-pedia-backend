package dto

import (
	"time"

	"github.com/google/uuid"
)

type Pagination struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
}

type VendorAddress struct {
	AddressLine1 string `json:"address_line1"`
	AddressLine2 string `json:"address_line2,omitempty"`
	City         string `json:"city"`
	State        string `json:"state"`
	PostalCode   string `json:"postal_code"`
	Country      string `json:"country"`
}

type VendorSocial struct {
	Website   string `json:"website,omitempty"`
	Instagram string `json:"instagram,omitempty"`
	Facebook  string `json:"facebook,omitempty"`
	Twitter   string `json:"twitter,omitempty"`
	TikTok    string `json:"tiktok,omitempty"`
}

type VendorListItem struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug"`
	LogoURL        string    `json:"logo_url"`
	Description    string    `json:"description"`
	RatingAvg      float64   `json:"rating_avg"`
	TotalProducts  int       `json:"total_products"`
	TotalReviews   int       `json:"total_reviews"`
	City           string    `json:"city"`
	IsVerified     bool      `json:"is_verified"`
}

type VendorDetail struct {
	ID             uuid.UUID      `json:"id"`
	OwnerID        uuid.UUID      `json:"owner_id"`
	Name           string         `json:"name"`
	Slug           string         `json:"slug"`
	Description    string         `json:"description"`
	LogoURL        string         `json:"logo_url"`
	BannerURL      string         `json:"banner_url"`
	ContactEmail   string         `json:"contact_email"`
	ContactPhone   string         `json:"contact_phone"`
	BusinessType   string         `json:"business_type"`
	Status         string         `json:"status"`
	Address        VendorAddress  `json:"address"`
	TotalProducts  int            `json:"total_products"`
	TotalSales     float64        `json:"total_sales"`
	RatingAvg      float64        `json:"rating_avg"`
	TotalReviews   int            `json:"total_reviews"`
	IsVerified     bool           `json:"is_verified"`
	JoinedAt       time.Time      `json:"joined_at"`
	SocialMedia    VendorSocial   `json:"social_media"`
}

type ListVendorsData struct {
	Vendors    []VendorListItem `json:"vendors"`
	Pagination Pagination       `json:"pagination"`
}

type CreateVendorData struct {
	ID        uuid.UUID `json:"id"`
	OwnerID   uuid.UUID `json:"owner_id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type VendorLogoUploadData struct {
	LogoURL string `json:"logo_url"`
}

type VendorBannerUploadData struct {
	BannerURL string `json:"banner_url"`
}

type UpdateVendorData struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateVendorStatusData struct {
	ID         uuid.UUID  `json:"id"`
	Status     string     `json:"status"`
	ApprovedAt *time.Time `json:"approved_at,omitempty"`
	ApprovedBy *uuid.UUID `json:"approved_by,omitempty"`
}
