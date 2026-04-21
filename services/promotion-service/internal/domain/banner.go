package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Banner struct {
	ID                    uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Title                 string         `gorm:"type:varchar(255);not null" json:"title"`
	Subtitle              *string        `gorm:"type:varchar(500)" json:"subtitle,omitempty"`
	Description           *string        `gorm:"type:text" json:"description,omitempty"`
	ImageURL              string         `gorm:"type:varchar(500);not null" json:"imageUrl"`
	ImageMobileURL        *string        `gorm:"type:varchar(500)" json:"imageMobileUrl,omitempty"`
	ImageAlt              *string        `gorm:"type:varchar(255)" json:"imageAlt,omitempty"`
	VideoURL              *string        `gorm:"type:varchar(500)" json:"videoUrl,omitempty"`
	LinkURL               *string        `gorm:"type:varchar(500)" json:"linkUrl,omitempty"`
	LinkTarget            string         `gorm:"type:varchar(20);default:'_self'" json:"linkTarget"`
	LinkType              *string        `gorm:"type:varchar(50)" json:"linkType,omitempty"`
	Position              string         `gorm:"type:banner_position;not null;default:'hero'" json:"position"`
	SortOrder             int            `gorm:"type:integer;not null;default:0" json:"sortOrder"`
	StartDate             *time.Time     `gorm:"type:timestamptz" json:"startDate,omitempty"`
	EndDate               *time.Time     `gorm:"type:timestamptz" json:"endDate,omitempty"`
	Status                string         `gorm:"type:banner_status;not null;default:'draft'" json:"status"`
	TargetType            string         `gorm:"type:banner_target_type;not null;default:'all'" json:"targetType"`
	TargetIDs             JSON           `gorm:"type:jsonb;default:'[]'" json:"targetIds"`
	TargetRegions         JSON           `gorm:"type:jsonb;default:'[]'" json:"targetRegions"`
	TargetCountries       JSON           `gorm:"type:jsonb;default:'[]'" json:"targetCountries"`
	TargetDevices         JSON           `gorm:"type:jsonb;default:'[\"desktop\",\"mobile\",\"tablet\"]'" json:"targetDevices"`
	BackgroundColor       *string        `gorm:"type:varchar(20)" json:"backgroundColor,omitempty"`
	TextColor             *string        `gorm:"type:varchar(20)" json:"textColor,omitempty"`
	OverlayOpacity        float64        `gorm:"type:decimal(3,2);default:0" json:"overlayOpacity"`
	CustomCSS             *string        `gorm:"type:text" json:"customCss,omitempty"`
	AnimationType         *string        `gorm:"type:varchar(50)" json:"animationType,omitempty"`
	AnimationDuration     int            `gorm:"type:integer;default:500" json:"animationDuration"`
	PopupTrigger          *string        `gorm:"type:varchar(50)" json:"popupTrigger,omitempty"`
	PopupDelaySeconds     int            `gorm:"type:integer;default:0" json:"popupDelaySeconds"`
	PopupShowFrequency    string         `gorm:"type:varchar(50);default:'once_per_session'" json:"popupShowFrequency"`
	PopupDismissCookieDays int           `gorm:"type:integer;default:7" json:"popupDismissCookieDays"`
	ImpressionCount       int            `gorm:"type:integer;not null;default:0" json:"impressionCount"`
	ClickCount            int            `gorm:"type:integer;not null;default:0" json:"clickCount"`
	CloseCount            *int           `gorm:"type:integer;default:0" json:"closeCount,omitempty"`
	CreatedBy             *uuid.UUID     `gorm:"type:uuid" json:"createdBy,omitempty"`
	CreatedAt             time.Time      `gorm:"type:timestamptz;not null" json:"createdAt"`
	UpdatedAt             time.Time      `gorm:"type:timestamptz;not null" json:"updatedAt"`
	DeletedAt             gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Banner) TableName() string { return "banners" }
