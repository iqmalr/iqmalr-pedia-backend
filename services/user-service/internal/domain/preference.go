package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserPreference struct {
	UserID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	NotificationOrder  bool      `gorm:"not null;default:true" json:"notification_order"`
	NotificationPromo  bool      `gorm:"not null;default:true" json:"notification_promo"`
	NotificationReview bool      `gorm:"not null;default:true" json:"notification_review"`
	NotificationPrice  bool      `gorm:"not null;default:false" json:"notification_price"`
	Language           string    `gorm:"size:10;not null;default:id" json:"language"`
	Currency           string    `gorm:"size:5;not null;default:IDR" json:"currency"`
	Theme              string    `gorm:"size:10;not null;default:light" json:"theme"`
	CreatedAt          time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (UserPreference) TableName() string { return "user_preferences" }
