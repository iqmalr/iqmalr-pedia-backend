package dto

import "github.com/google/uuid"

// --- Request DTOs ---

// TrackViewRequest is the body for POST /api/v1/feed/views.
type TrackViewRequest struct {
	ProductID string `json:"product_id" binding:"required"`
}

// --- Response DTOs ---

// FeedProductResponse is a lightweight product representation for feed sections.
type FeedProductResponse struct {
	ID           string               `json:"id"`
	Name         string               `json:"name"`
	Slug         string               `json:"slug"`
	Price        float64              `json:"price"`
	ComparePrice *float64             `json:"compare_price,omitempty"`
	RatingAvg    float64              `json:"rating_avg"`
	ReviewCount  int                  `json:"review_count"`
	SoldCount    int                  `json:"sold_count"`
	PrimaryImage string               `json:"primary_image"`
	Vendor       *FeedVendorResponse  `json:"vendor,omitempty"`
	Badge        string               `json:"badge,omitempty"`
	StockStatus  string               `json:"stock_status"`
}

// FeedVendorResponse is a minimal vendor summary for feed products.
type FeedVendorResponse struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// FeedSection represents a single feed section with its products.
type FeedSection struct {
	Title    string                `json:"title"`
	Section  string                `json:"section"`
	Products []FeedProductResponse `json:"products"`
}

// FeedCategoryHighlight represents a category with its top products.
type FeedCategoryHighlight struct {
	Category FeedCategoryResponse  `json:"category"`
	Products []FeedProductResponse `json:"products"`
}

// FeedCategoryResponse is a minimal category summary for category_highlights.
type FeedCategoryResponse struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Slug    string  `json:"slug"`
	IconURL *string `json:"icon_url,omitempty"`
}

// HomepageFeedResponse is the full response for GET /api/v1/feed/homepage.
type HomepageFeedResponse struct {
	Banners            []interface{}           `json:"banners"`               // TODO: cross-service call to promotion-service
	FlashSale          interface{}             `json:"flash_sale"`            // TODO: cross-service call to promotion-service
	Trending           *FeedSection            `json:"trending,omitempty"`
	BestSellers        *FeedSection            `json:"best_sellers,omitempty"`
	TopRated           *FeedSection            `json:"top_rated,omitempty"`
	NewArrivals        *FeedSection            `json:"new_arrivals,omitempty"`
	BiggestDiscount    *FeedSection            `json:"biggest_discount,omitempty"`
	CategoryHighlights []FeedCategoryHighlight `json:"category_highlights,omitempty"`
	RecentlyViewed     *FeedSection            `json:"recently_viewed,omitempty"`
	Recommended        *FeedSection            `json:"recommended,omitempty"`
}

// SectionDetailResponse is the response for GET /api/v1/feed/sections/:section.
type SectionDetailResponse struct {
	Title      string                `json:"title"`
	Section    string                `json:"section"`
	Products   []FeedProductResponse `json:"products"`
	Pagination *Pagination           `json:"pagination"`
}

// --- Helper to determine badge ---

// DetermineBadge returns a display badge based on product metrics.
func DetermineBadge(soldCount int, ratingAvg float64, comparePrice *float64, price float64) string {
	if comparePrice != nil && *comparePrice > price {
		discount := ((*comparePrice - price) / *comparePrice) * 100
		if discount >= 30 {
			return "Sale"
		}
	}
	if soldCount >= 500 {
		return "Hot"
	}
	if ratingAvg >= 4.5 {
		return "Top Rated"
	}
	return ""
}

// --- Mapping helpers ---

// MapSectionName returns the display title for a section.
func MapSectionTitle(section string) string {
	titles := map[string]string{
		"trending":        "Sedang Trending",
		"best_sellers":    "Terlaris",
		"top_rated":       "Rating Tertinggi",
		"new_arrivals":    "Baru Datang",
		"biggest_discount": "Diskon Terbesar",
		"recently_viewed":  "Terakhir Dilihat",
		"recommended":      "Rekomendasi Untukmu",
	}
	if t, ok := titles[section]; ok {
		return t
	}
	return section
}

// ValidSections is the list of valid section names for section detail endpoint.
var ValidSections = map[string]bool{
	"trending":        true,
	"best_sellers":    true,
	"top_rated":       true,
	"new_arrivals":    true,
	"biggest_discount": true,
	"recently_viewed":  true,
}

// ParseUserID safely extracts a user_id UUID, returning nil if empty/invalid.
func ParseUserID(raw interface{}) *uuid.UUID {
	if raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case uuid.UUID:
		if v == uuid.Nil {
			return nil
		}
		return &v
	case string:
		if v == "" {
			return nil
		}
		id, err := uuid.Parse(v)
		if err != nil {
			return nil
		}
		return &id
	default:
		return nil
	}
}
