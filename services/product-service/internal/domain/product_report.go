package domain

import (
	"time"

	"github.com/google/uuid"
)

// ProductReport records a user-submitted report against a product.
// The public endpoint for creating reports is deferred to a future task;
// the table exists now so admin-service can query it.
type ProductReport struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID      uuid.UUID `gorm:"type:uuid;not null;index" json:"product_id"`
	ReporterUserID *uuid.UUID `gorm:"type:uuid" json:"reporter_user_id"`
	Reason         *string   `gorm:"type:text" json:"reason"`
	Status         string    `gorm:"not null;default:open" json:"status"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (ProductReport) TableName() string { return "product_reports" }
