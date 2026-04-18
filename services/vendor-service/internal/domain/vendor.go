package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VendorStore struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	OwnerID       uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	Name          string    `gorm:"size:255;not null"`
	Slug          string    `gorm:"size:255;not null;uniqueIndex"`
	Description   string    `gorm:"type:text"`
	LogoURL       string    `gorm:"size:500"`
	BannerURL     string    `gorm:"size:500"`
	ContactEmail  string    `gorm:"size:255;not null"`
	ContactPhone  string    `gorm:"size:20"`
	BusinessType  string    `gorm:"type:business_type;not null;default:individual"`
	TaxID         string    `gorm:"size:50"`
	Status        string    `gorm:"type:vendor_status;not null;default:pending"`
	AddressLine1  string    `gorm:"size:500"`
	AddressLine2  string    `gorm:"size:500"`
	City          string    `gorm:"size:100"`
	State         string    `gorm:"size:100"`
	PostalCode    string    `gorm:"size:10"`
	Country       string    `gorm:"size:100;not null;default:Indonesia"`
	Latitude      *float64  `gorm:"type:decimal(10,8)"`
	Longitude     *float64  `gorm:"type:decimal(11,8)"`
	TotalProducts int       `gorm:"not null;default:0"`
	TotalSales    float64   `gorm:"type:decimal(15,2);not null;default:0"`
	RatingAvg     float64   `gorm:"type:decimal(3,2);not null;default:0"`
	TotalReviews  int       `gorm:"not null;default:0"`
	VerificationStatus  string     `gorm:"size:20;not null;default:pending"`
	CommissionRate      float64    `gorm:"type:decimal(5,2);not null;default:5.00"`
	VerificationNotes   *string    `gorm:"type:text"`
	VerifiedByAdminID   *uuid.UUID `gorm:"type:uuid;column:verified_by_admin_id"`
	VerifiedAt          *time.Time
	VerifiedBy          *uuid.UUID `gorm:"type:uuid"`
	ApprovedAt          *time.Time
	ApprovedBy          *uuid.UUID `gorm:"type:uuid"`
	RejectionReason     string     `gorm:"type:text"`
	Website       string    `gorm:"size:500"`
	Instagram     string    `gorm:"size:100"`
	Facebook      string    `gorm:"size:100"`
	Twitter       string    `gorm:"size:100"`
	TikTok        string    `gorm:"column:tiktok;size:100"`
	MetaTitle     string    `gorm:"size:60"`
	MetaDescription string  `gorm:"size:160"`
	CreatedAt     time.Time      `gorm:"autoCreateTime"`
	UpdatedAt     time.Time      `gorm:"autoUpdateTime"`
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}

func (VendorStore) TableName() string {
	return "vendor_stores"
}
