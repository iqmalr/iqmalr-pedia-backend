package dto

import "time"

// --- Requests ---

type CreateBannerRequest struct {
	Title          string     `json:"title" binding:"required,max=255"`
	Subtitle       *string    `json:"subtitle"`
	Description    *string    `json:"description"`
	ImageURL       string     `json:"imageUrl" binding:"required"`
	ImageMobileURL *string    `json:"imageMobileUrl"`
	LinkURL        *string    `json:"linkUrl"`
	LinkType       *string    `json:"linkType"`
	Position       string     `json:"position" binding:"required,oneof=hero carousel sidebar footer popup category product"`
	SortOrder      *int       `json:"sortOrder"`
	StartDate      *time.Time `json:"startDate"`
	EndDate        *time.Time `json:"endDate"`
	TargetType     *string    `json:"targetType"`
	IsActive       *bool      `json:"isActive"`
}

type UpdateBannerRequest struct {
	Title          *string    `json:"title"`
	Subtitle       *string    `json:"subtitle"`
	ImageURL       *string    `json:"imageUrl"`
	ImageMobileURL *string    `json:"imageMobileUrl"`
	LinkURL        *string    `json:"linkUrl"`
	Position       *string    `json:"position"`
	SortOrder      *int       `json:"sortOrder"`
	StartDate      *time.Time `json:"startDate"`
	EndDate        *time.Time `json:"endDate"`
	IsActive       *bool      `json:"isActive"`
}

type ListBannersQuery struct {
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=20"`
	Position string `form:"position"`
	Status   string `form:"status"`
}

// --- Responses ---

type BannerResponse struct {
	BannerID       string     `json:"bannerId"`
	Title          string     `json:"title"`
	Subtitle       *string    `json:"subtitle,omitempty"`
	ImageURL       string     `json:"imageUrl"`
	ImageMobileURL *string    `json:"imageMobileUrl,omitempty"`
	LinkURL        *string    `json:"linkUrl,omitempty"`
	LinkType       *string    `json:"linkType,omitempty"`
	Position       string     `json:"position"`
	SortOrder      int        `json:"sortOrder"`
	StartDate      *time.Time `json:"startDate,omitempty"`
	EndDate        *time.Time `json:"endDate,omitempty"`
	Status         string     `json:"status"`
	ImpressionCount int       `json:"impressionCount"`
	ClickCount     int        `json:"clickCount"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

type ListBannersResponse struct {
	Banners    []BannerResponse `json:"banners"`
	Pagination Pagination       `json:"pagination"`
}
