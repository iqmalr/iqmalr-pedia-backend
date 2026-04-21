package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Promotion struct {
	ID                   uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Name                 string         `gorm:"type:varchar(255);not null" json:"name"`
	Slug                 string         `gorm:"type:varchar(255);uniqueIndex" json:"slug"`
	Description          *string        `gorm:"type:text" json:"description,omitempty"`
	Type                 string         `gorm:"type:promotion_type;not null;default:'discount'" json:"type"`
	DiscountType         *string        `gorm:"type:discount_type" json:"discountType,omitempty"`
	DiscountValue        *float64       `gorm:"type:decimal(15,2)" json:"discountValue,omitempty"`
	MaxDiscount          *float64       `gorm:"type:decimal(15,2)" json:"maxDiscount,omitempty"`
	MinOrderValue        *float64       `gorm:"type:decimal(15,2);default:0" json:"minOrderValue,omitempty"`
	MinQuantity          *int           `gorm:"type:integer;default:1" json:"minQuantity,omitempty"`
	BundleSettings       JSON           `gorm:"type:jsonb" json:"bundleSettings,omitempty"`
	GiftProductIDs       JSON           `gorm:"type:jsonb;default:'[]'" json:"giftProductIds,omitempty"`
	CashbackPercentage   *float64       `gorm:"type:decimal(5,2)" json:"cashbackPercentage,omitempty"`
	MaxCashback          *float64       `gorm:"type:decimal(15,2)" json:"maxCashback,omitempty"`
	CashbackValidityDays *int           `gorm:"type:integer;default:30" json:"cashbackValidityDays,omitempty"`
	StartDate            time.Time      `gorm:"type:timestamptz;not null" json:"startDate"`
	EndDate              time.Time      `gorm:"type:timestamptz;not null" json:"endDate"`
	Status               string         `gorm:"type:promotion_status;not null;default:'draft'" json:"status"`
	BannerURL            *string        `gorm:"type:varchar(500)" json:"bannerUrl,omitempty"`
	BannerMobileURL      *string        `gorm:"type:varchar(500)" json:"bannerMobileUrl,omitempty"`
	ThumbnailURL         *string        `gorm:"type:varchar(500)" json:"thumbnailUrl,omitempty"`
	IsFeatured           bool           `gorm:"type:boolean;not null;default:false" json:"isFeatured"`
	ShowCountdown        bool           `gorm:"type:boolean;not null;default:true" json:"showCountdown"`
	ShowBadge            bool           `gorm:"type:boolean;not null;default:true" json:"showBadge"`
	BadgeText            *string        `gorm:"type:varchar(50)" json:"badgeText,omitempty"`
	BadgeColor           *string        `gorm:"type:varchar(20)" json:"badgeColor,omitempty"`
	MetaTitle            *string        `gorm:"type:varchar(60)" json:"metaTitle,omitempty"`
	MetaDescription      *string        `gorm:"type:varchar(160)" json:"metaDescription,omitempty"`
	TargetAudience       string         `gorm:"type:varchar(50);default:'all'" json:"targetAudience"`
	ApplicableRegions    JSON           `gorm:"type:jsonb;default:'[]'" json:"applicableRegions"`
	ApplicablePlatforms  JSON           `gorm:"type:jsonb;default:'[\"web\",\"mobile\",\"api\"]'" json:"applicablePlatforms"`
	TotalViews           int            `gorm:"type:integer;not null;default:0" json:"totalViews"`
	TotalParticipations  int            `gorm:"type:integer;not null;default:0" json:"totalParticipations"`
	TotalRevenue         float64        `gorm:"type:decimal(15,2);not null;default:0" json:"totalRevenue"`
	TotalDiscountGiven   float64        `gorm:"type:decimal(15,2);not null;default:0" json:"totalDiscountGiven"`
	CreatedBy            *uuid.UUID     `gorm:"type:uuid" json:"createdBy,omitempty"`
	CreatedAt            time.Time      `gorm:"type:timestamptz;not null" json:"createdAt"`
	UpdatedAt            time.Time      `gorm:"type:timestamptz;not null" json:"updatedAt"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`
	Products             []PromotionProduct `gorm:"foreignKey:PromotionID" json:"products,omitempty"`
}

func (Promotion) TableName() string { return "promotions" }

type PromotionProduct struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PromotionID    uuid.UUID `gorm:"type:uuid;not null" json:"promotionId"`
	ProductID      uuid.UUID `gorm:"type:uuid;not null" json:"productId"`
	VariantID      *uuid.UUID `gorm:"type:uuid" json:"variantId,omitempty"`
	DiscountType   *string   `gorm:"type:discount_type" json:"discountType,omitempty"`
	DiscountValue  *float64  `gorm:"type:decimal(15,2)" json:"discountValue,omitempty"`
	MaxDiscount    *float64  `gorm:"type:decimal(15,2)" json:"maxDiscount,omitempty"`
	IsBundleMain   bool      `gorm:"type:boolean;default:false" json:"isBundleMain"`
	IsBundleBonus  bool      `gorm:"type:boolean;default:false" json:"isBundleBonus"`
	IsGift         bool      `gorm:"type:boolean;default:false" json:"isGift"`
	BundleQuantity int       `gorm:"type:integer;default:1" json:"bundleQuantity"`
	SortOrder      int       `gorm:"type:integer;not null;default:0" json:"sortOrder"`
	CreatedAt      time.Time `gorm:"type:timestamptz;not null" json:"createdAt"`
	UpdatedAt      time.Time `gorm:"type:timestamptz;not null" json:"updatedAt"`
}

func (PromotionProduct) TableName() string { return "promotion_products" }
