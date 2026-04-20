package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FlashSale struct {
	ID                   uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Name                 string         `gorm:"type:varchar(255);not null" json:"name"`
	Slug                 string         `gorm:"type:varchar(255);uniqueIndex" json:"slug"`
	Description          *string        `gorm:"type:text" json:"description,omitempty"`
	StartTime            time.Time      `gorm:"type:timestamptz;not null" json:"startTime"`
	EndTime              time.Time      `gorm:"type:timestamptz;not null" json:"endTime"`
	Status               string         `gorm:"type:flash_sale_status;not null;default:'draft'" json:"status"`
	BannerURL            *string        `gorm:"type:varchar(500)" json:"bannerUrl,omitempty"`
	BannerMobileURL      *string        `gorm:"type:varchar(500)" json:"bannerMobileUrl,omitempty"`
	BackgroundColor      string         `gorm:"type:varchar(20);default:'#FF0000'" json:"backgroundColor"`
	TextColor            string         `gorm:"type:varchar(20);default:'#FFFFFF'" json:"textColor"`
	IsFeatured           bool           `gorm:"type:boolean;not null;default:false" json:"isFeatured"`
	ShowTimer            bool           `gorm:"type:boolean;not null;default:true" json:"showTimer"`
	ShowStockProgress    bool           `gorm:"type:boolean;not null;default:true" json:"showStockProgress"`
	NotifyBeforeMinutes  *int           `gorm:"type:integer;default:30" json:"notifyBeforeMinutes,omitempty"`
	IsNotificationSent   bool           `gorm:"type:boolean;not null;default:false" json:"isNotificationSent"`
	MaxItemsPerUser      *int           `gorm:"type:integer;default:5" json:"maxItemsPerUser,omitempty"`
	AllowCart            bool           `gorm:"type:boolean;not null;default:true" json:"allowCart"`
	TotalProducts        int            `gorm:"type:integer;not null;default:0" json:"totalProducts"`
	TotalStock           int            `gorm:"type:integer;not null;default:0" json:"totalStock"`
	TotalSold            int            `gorm:"type:integer;not null;default:0" json:"totalSold"`
	TotalRevenue         float64        `gorm:"type:decimal(15,2);not null;default:0" json:"totalRevenue"`
	TotalVisitors        int            `gorm:"type:integer;not null;default:0" json:"totalVisitors"`
	PeakConcurrentUsers  int            `gorm:"type:integer;not null;default:0" json:"peakConcurrentUsers"`
	CreatedBy            *uuid.UUID     `gorm:"type:uuid" json:"createdBy,omitempty"`
	CreatedAt            time.Time      `gorm:"type:timestamptz;not null" json:"createdAt"`
	UpdatedAt            time.Time      `gorm:"type:timestamptz;not null" json:"updatedAt"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`
	Products             []FlashSaleProduct `gorm:"foreignKey:FlashSaleID" json:"products,omitempty"`
}

func (FlashSale) TableName() string { return "flash_sales" }

type FlashSaleProduct struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	FlashSaleID        uuid.UUID  `gorm:"type:uuid;not null" json:"flashSaleId"`
	ProductID          uuid.UUID  `gorm:"type:uuid;not null" json:"productId"`
	VariantID          *uuid.UUID `gorm:"type:uuid" json:"variantId,omitempty"`
	OriginalPrice      float64    `gorm:"type:decimal(15,2);not null" json:"originalPrice"`
	FlashPrice         float64    `gorm:"type:decimal(15,2);not null" json:"flashPrice"`
	DiscountPercentage float64    `gorm:"type:decimal(5,2);not null" json:"discountPercentage"`
	StockLimit         int        `gorm:"type:integer;not null" json:"stockLimit"`
	StockSold          int        `gorm:"type:integer;not null;default:0" json:"stockSold"`
	StockReserved      int        `gorm:"type:integer;not null;default:0" json:"stockReserved"`
	MaxPerUser         int        `gorm:"type:integer;not null;default:1" json:"maxPerUser"`
	SortOrder          int        `gorm:"type:integer;not null;default:0" json:"sortOrder"`
	HighlightBadge     *string    `gorm:"type:varchar(50)" json:"highlightBadge,omitempty"`
	Status             string     `gorm:"type:flash_sale_product_status;not null;default:'active'" json:"status"`
	ViewCount          int        `gorm:"type:integer;not null;default:0" json:"viewCount"`
	CartAddCount       int        `gorm:"type:integer;not null;default:0" json:"cartAddCount"`
	CreatedAt          time.Time  `gorm:"type:timestamptz;not null" json:"createdAt"`
	UpdatedAt          time.Time  `gorm:"type:timestamptz;not null" json:"updatedAt"`
}

func (FlashSaleProduct) TableName() string { return "flash_sale_products" }
