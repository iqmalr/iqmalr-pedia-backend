package domain

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// ShippingProvider represents a courier company (JNE, SiCepat, J&T, etc.).
type ShippingProvider struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	Code        string    `gorm:"uniqueIndex;not null"`
	Name        string    `gorm:"not null"`
	LogoURL     string
	Description string

	// API Integration
	IntegrationType string         `gorm:"type:provider_integration_type;not null;default:'api'"`
	APIEndpoint     sql.NullString `gorm:"column:api_endpoint"`
	APIKey          sql.NullString `gorm:"column:api_key"`
	APISecret       sql.NullString `gorm:"column:api_secret"`
	APITimeoutMs    int            `gorm:"column:api_timeout_ms;not null;default:10000"`
	WebhookURL      sql.NullString `gorm:"column:webhook_url"`

	// Tracking
	TrackingURLTemplate string `gorm:"column:tracking_url_template"`
	SupportsTracking    bool   `gorm:"not null;default:true"`

	// Capabilities
	SupportsCOD           bool `gorm:"not null;default:false"`
	SupportsSameDay       bool `gorm:"not null;default:false"`
	SupportsNextDay       bool `gorm:"not null;default:true"`
	SupportsRegular       bool `gorm:"not null;default:true"`
	SupportsCargo         bool `gorm:"not null;default:false"`
	SupportsInternational bool `gorm:"not null;default:false"`

	// Config bag
	Config []byte `gorm:"type:jsonb;not null;default:'{}'"`

	// Statistics
	RatingAvg      float64 `gorm:"type:decimal(3,2);not null;default:0"`
	RatingCount    int     `gorm:"not null;default:0"`
	TotalShipments int     `gorm:"not null;default:0"`
	SuccessRate    float64 `gorm:"type:decimal(5,2);not null;default:0"`

	// Status
	IsActive  bool           `gorm:"not null;default:true"`
	DeletedAt sql.NullTime   `gorm:"index"`
	CreatedAt time.Time      `gorm:"not null;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"not null;autoUpdateTime"`
}

func (ShippingProvider) TableName() string { return "shipping_providers" }

// ShippingMethod represents a service tier offered by a provider (Reguler, YES, BEST, etc.).
type ShippingMethod struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProviderID  uuid.UUID `gorm:"type:uuid;not null"`
	Code        string    `gorm:"uniqueIndex;not null"`
	Name        string    `gorm:"not null"`
	Description string

	// Service classification
	ServiceType string `gorm:"type:shipping_service_type;not null;default:'regular'"`

	// Delivery estimates
	EstimatedMinDays int            `gorm:"not null;default:1"`
	EstimatedMaxDays int            `gorm:"not null;default:7"`
	CutoffTime       sql.NullString `gorm:"column:cutoff_time"` // stored as TIME; string repr e.g. "14:00:00"

	// Weight / volumetric
	BaseWeightKg     float64 `gorm:"type:decimal(10,3);not null;default:1"`
	MaxWeightKg      float64 `gorm:"type:decimal(10,3);not null;default:30"`
	VolumetricDivisor float64 `gorm:"type:decimal(10,2);not null;default:6000"`

	// Insurance
	IsInsuranceAvailable bool    `gorm:"not null;default:false"`
	InsuranceFeePercent  float64 `gorm:"type:decimal(5,2);not null;default:0.20"`
	MinInsuranceFee      float64 `gorm:"type:decimal(15,2);not null;default:500"`

	// COD
	IsCODAvailable bool    `gorm:"column:is_cod_available;not null;default:false"`
	CODFeePercent  float64 `gorm:"column:cod_fee_percent;type:decimal(5,2);not null;default:1"`
	MinCODFee      float64 `gorm:"column:min_cod_fee;type:decimal(15,2);not null;default:1000"`
	MaxCODAmount   float64 `gorm:"column:max_cod_amount;type:decimal(15,2);not null;default:50000000"`

	// Pricing rules
	MinOrderValue         sql.NullFloat64 `gorm:"type:decimal(15,2)"`
	FreeShippingThreshold sql.NullFloat64 `gorm:"type:decimal(15,2)"`

	// Additional fees
	HandlingFee          float64 `gorm:"type:decimal(15,2);not null;default:0"`
	FuelSurchargePercent float64 `gorm:"type:decimal(5,2);not null;default:0"`

	// Dimension limits
	MaxLengthCm sql.NullFloat64 `gorm:"type:decimal(10,2)"`
	MaxWidthCm  sql.NullFloat64 `gorm:"type:decimal(10,2)"`
	MaxHeightCm sql.NullFloat64 `gorm:"type:decimal(10,2)"`

	// Status & display
	IsActive          bool           `gorm:"not null;default:true"`
	IsFeatured        bool           `gorm:"not null;default:false"`
	SortOrder         int            `gorm:"not null;default:0"`
	ProviderServiceCode sql.NullString `gorm:"column:provider_service_code"`

	// Soft-delete
	DeletedAt sql.NullTime `gorm:"index"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`

	Provider ShippingProvider `gorm:"foreignKey:ProviderID"`
}

func (ShippingMethod) TableName() string { return "shipping_methods" }

// ShippingOption is a calculated result returned to callers — not persisted.
// Kept for backward compatibility with existing transaction-service callers.
type ShippingOption struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Carrier       string  `json:"carrier"`
	EstimatedDays string  `json:"estimated_days"`
	Cost          float64 `json:"cost"`
}

// CourierService represents a single service tier within a courier (e.g. JNE REG).
// Used in both the calculate response and the couriers list response.
type CourierService struct {
	Code              string   `json:"code"`
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Cost              float64  `json:"cost,omitempty"`
	ETD               string   `json:"etd,omitempty"`
	ETDUnit           string   `json:"etdUnit,omitempty"`
	Insurance         float64  `json:"insurance,omitempty"`
	IsAvailable       bool     `json:"isAvailable"`
	UnavailableReason string   `json:"unavailableReason,omitempty"`
	Features          []string `json:"features,omitempty"`
}

// CourierWithServices groups a courier with its service tiers.
// Used in the calculate response (couriers[]) and the couriers list response.
type CourierWithServices struct {
	Code     string           `json:"code"`
	Name     string           `json:"name"`
	Logo     string           `json:"logo,omitempty"`
	Coverage string           `json:"coverage,omitempty"`
	IsActive bool             `json:"isActive"`
	Services []CourierService `json:"services"`
}
