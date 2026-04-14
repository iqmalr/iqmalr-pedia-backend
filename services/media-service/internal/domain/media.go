package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// MediaFile stores Cloudinary upload metadata persisted in media_db.
type MediaFile struct {
	ID               uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	PublicID         string         `gorm:"type:varchar(500);uniqueIndex;not null"`
	ResourceType     string         `gorm:"type:varchar(50);not null;default:image"`
	Format           string         `gorm:"type:varchar(20)"`
	OriginalFilename string         `gorm:"type:varchar(255)"`
	URL              string         `gorm:"type:text;not null"`
	SecureURL        string         `gorm:"type:text;not null"`
	Width            int            `gorm:"type:int"`
	Height           int            `gorm:"type:int"`
	FileSize         int64          `gorm:"type:bigint"`
	Folder           string         `gorm:"type:varchar(255)"`
	Tags             datatypes.JSON `gorm:"type:jsonb;default:'[]'"`
	Context          datatypes.JSON `gorm:"type:jsonb;default:'{}'"`
	OwnerType        string         `gorm:"type:varchar(50)"`
	OwnerID          *uuid.UUID     `gorm:"type:uuid"`
	Access           string         `gorm:"type:varchar(20);not null;default:public"`
	CreatedAt        time.Time      `gorm:"not null;autoCreateTime"`
	UpdatedAt        time.Time      `gorm:"not null;autoUpdateTime"`
	DeletedAt        *time.Time     `gorm:"index"`

	Variants []MediaVariant `gorm:"foreignKey:MediaFileID"`
}

func (MediaFile) TableName() string { return "media_files" }

// MediaVariant stores Cloudinary-derived transformation URLs for a parent MediaFile.
type MediaVariant struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MediaFileID uuid.UUID `gorm:"type:uuid;not null;index"`
	Name        string    `gorm:"type:varchar(50);not null"`
	URL         string    `gorm:"type:text;not null"`
	Width       int       `gorm:"type:int"`
	Height      int       `gorm:"type:int"`
	FileSize    *int64    `gorm:"type:bigint"`
	Quality     *int      `gorm:"type:int"`
	Format      *string   `gorm:"type:varchar(20)"`
	CreatedAt   time.Time `gorm:"not null;autoCreateTime"`
}

func (MediaVariant) TableName() string { return "media_variants" }
