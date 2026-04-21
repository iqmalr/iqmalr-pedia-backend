package domain

import (
	"time"

	"github.com/google/uuid"
)

// DevicePlatform maps to the device_platform enum in the DB.
type DevicePlatform string

const (
	PlatformIOS     DevicePlatform = "ios"
	PlatformAndroid DevicePlatform = "android"
	PlatformWeb     DevicePlatform = "web"
)

// DeviceToken maps to the device_tokens table.
type DeviceToken struct {
	ID                uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID            uuid.UUID      `gorm:"type:uuid;not null;index"                       json:"user_id"`
	Token             string         `gorm:"type:varchar(500);not null;uniqueIndex"         json:"token"`
	Platform          DevicePlatform `gorm:"type:device_platform;not null"                  json:"platform"`
	DeviceName        *string        `gorm:"type:varchar(255)"                              json:"device_name,omitempty"`
	DeviceID          *string        `gorm:"type:varchar(255)"                              json:"device_id,omitempty"`
	DeviceModel       *string        `gorm:"type:varchar(100)"                              json:"device_model,omitempty"`
	AppVersion        *string        `gorm:"type:varchar(20)"                               json:"app_version,omitempty"`
	AppBuild          *string        `gorm:"type:varchar(20)"                               json:"app_build,omitempty"`
	OSVersion         *string        `gorm:"type:varchar(50)"                               json:"os_version,omitempty"`
	IsActive          bool           `gorm:"not null;default:true"                          json:"is_active"`
	LastUsedAt        *time.Time     `gorm:"type:timestamptz"                               json:"last_used_at,omitempty"`
	RegistrationCount int            `gorm:"not null;default:1"                             json:"registration_count"`
	CreatedAt         time.Time      `gorm:"not null;autoCreateTime"                        json:"created_at"`
	UpdatedAt         time.Time      `gorm:"not null;autoUpdateTime"                        json:"updated_at"`
}

func (DeviceToken) TableName() string {
	return "device_tokens"
}
