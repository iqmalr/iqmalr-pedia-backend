package domain

import (
	"time"

	"github.com/google/uuid"
)

type VendorSetting struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	VendorID     uuid.UUID `gorm:"type:uuid;not null;index"`
	SettingKey   string    `gorm:"size:100;not null"`
	SettingValue []byte    `gorm:"type:jsonb;not null"`
	Description  string    `gorm:"type:text"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (VendorSetting) TableName() string {
	return "vendor_settings"
}
