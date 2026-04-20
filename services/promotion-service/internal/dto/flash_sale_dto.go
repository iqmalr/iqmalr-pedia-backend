package dto

import (
	"time"

	"github.com/google/uuid"
)

// --- Requests ---

type CreateFlashSaleRequest struct {
	Name        string                    `json:"name" binding:"required,max=255"`
	Description *string                   `json:"description"`
	StartDate   time.Time                 `json:"startDate" binding:"required"`
	EndDate     time.Time                 `json:"endDate" binding:"required"`
	Products    []FlashSaleProductRequest `json:"products" binding:"required,min=1"`
	BannerImage *string                   `json:"bannerImage"`
	IsActive    *bool                     `json:"isActive"`
}

type FlashSaleProductRequest struct {
	ProductID      uuid.UUID `json:"productId" binding:"required"`
	VariantID      *uuid.UUID `json:"variantId"`
	OriginalPrice  float64   `json:"originalPrice" binding:"required,gt=0"`
	FlashSalePrice float64   `json:"flashSalePrice" binding:"required,gt=0"`
	Stock          int       `json:"stock" binding:"required,gt=0"`
	MaxPerUser     int       `json:"maxPerUser" binding:"required,gt=0"`
}

type ReserveFlashSaleRequest struct {
	ProductID uuid.UUID  `json:"productId" binding:"required"`
	VariantID *uuid.UUID `json:"variantId"`
	Quantity  int        `json:"quantity" binding:"required,gt=0"`
}

// --- Responses ---

type FlashSaleResponse struct {
	FlashSaleID string                     `json:"flashSaleId"`
	Name        string                     `json:"name"`
	Description *string                    `json:"description,omitempty"`
	StartDate   time.Time                  `json:"startDate"`
	EndDate     time.Time                  `json:"endDate"`
	Products    []FlashSaleProductResponse `json:"products"`
	Status      string                     `json:"status"`
	BannerImage *string                    `json:"bannerImage,omitempty"`
	CreatedAt   time.Time                  `json:"createdAt"`
}

type FlashSaleProductResponse struct {
	ProductID      uuid.UUID `json:"productId"`
	VariantID      *uuid.UUID `json:"variantId,omitempty"`
	OriginalPrice  float64   `json:"originalPrice"`
	FlashSalePrice float64   `json:"flashSalePrice"`
	Discount       float64   `json:"discount"`
	Stock          int       `json:"stock"`
	AvailableStock int       `json:"availableStock"`
	SoldCount      int       `json:"soldCount"`
	MaxPerUser     int       `json:"maxPerUser"`
}

type ActiveFlashSaleResponse struct {
	FlashSaleID   string                       `json:"flashSaleId"`
	Name          string                       `json:"name"`
	Description   *string                      `json:"description,omitempty"`
	EndDate       time.Time                    `json:"endDate"`
	RemainingTime int64                        `json:"remainingTime"`
	BannerImage   *string                      `json:"bannerImage,omitempty"`
	Products      []ActiveFlashSaleProductResp `json:"products"`
}

type ActiveFlashSaleProductResp struct {
	ProductID      uuid.UUID `json:"productId"`
	OriginalPrice  float64   `json:"originalPrice"`
	FlashSalePrice float64   `json:"flashSalePrice"`
	Discount       float64   `json:"discount"`
	AvailableStock int       `json:"availableStock"`
	SoldPercentage float64   `json:"soldPercentage"`
	MaxPerUser     int       `json:"maxPerUser"`
}

type ReservationResponse struct {
	ReservationID string    `json:"reservationId"`
	FlashSaleID   string    `json:"flashSaleId"`
	ProductID     uuid.UUID `json:"productId"`
	Quantity      int       `json:"quantity"`
	Price         float64   `json:"price"`
	ExpiresAt     time.Time `json:"expiresAt"`
	ReservedAt    time.Time `json:"reservedAt"`
}
