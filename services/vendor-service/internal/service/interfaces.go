package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/repository"
)

// NotificationService sends invitation notifications (actual implementation to follow).
type NotificationService interface {
	SendInvitationEmail(email string, vendorName string, invitationToken string) error
}

// VendorRepository defines all vendor data-access operations used by the service and handler layers.
type VendorRepository interface {
	Create(ctx context.Context, v *domain.VendorStore) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.VendorStore, error)
	GetBySlug(ctx context.Context, slug string) (*domain.VendorStore, error)
	ExistsByOwnerID(ctx context.Context, ownerID uuid.UUID) (bool, error)
	SlugExists(ctx context.Context, slug string) (bool, error)
	List(ctx context.Context, f repository.ListFilters) ([]domain.VendorStore, int64, error)
	FindActiveMembership(ctx context.Context, vendorID, userID uuid.UUID) (*domain.VendorUser, error)
	UpdateLogoURL(ctx context.Context, vendorID uuid.UUID, url string) error
	UpdateBannerURL(ctx context.Context, vendorID uuid.UUID, url string) error
	UpdateProfileFields(ctx context.Context, id uuid.UUID, fields map[string]interface{}) error
	Save(ctx context.Context, v *domain.VendorStore) error

	// Admin stats and management
	GetStats(ctx context.Context, from, to time.Time) (repository.VendorStatsResult, error)
	GetPendingCount(ctx context.Context) (int64, error)
	CheckActive(ctx context.Context, id uuid.UUID) (verificationStatus string, isActive bool, found bool, err error)
	ListWithFilters(ctx context.Context, f repository.ListVendorsFilter) ([]domain.VendorStore, int64, error)
	GetFull(ctx context.Context, id uuid.UUID) (*domain.VendorStore, error)
	Approve(ctx context.Context, id, adminID uuid.UUID, notes string) error
	Reject(ctx context.Context, id, adminID uuid.UUID, reason string) error
	Suspend(ctx context.Context, id, adminID uuid.UUID, reason string) error
	Activate(ctx context.Context, id, adminID uuid.UUID) error
	UpdateCommission(ctx context.Context, id uuid.UUID, rate float64) error
	GetPerformance(ctx context.Context, f repository.VendorPerformanceFilter) ([]repository.VendorPerformanceRow, int64, error)
}

// TeamRepository defines all team and invitation data-access operations.
type TeamRepository interface {
	ListMembersByVendor(ctx context.Context, vendorID uuid.UUID) ([]domain.VendorUser, error)
	GetMember(ctx context.Context, vendorID, userID uuid.UUID) (*domain.VendorUser, error)
	CreateMember(ctx context.Context, u *domain.VendorUser) error
	UpdateMember(ctx context.Context, vendorID, userID uuid.UUID, role string, permissions []byte, isActive bool) error
	DeleteMember(ctx context.Context, vendorID, userID uuid.UUID) error
	CreateInvitation(ctx context.Context, inv *domain.VendorInvitation) error
	GetInvitationByToken(ctx context.Context, token string) (*domain.VendorInvitation, error)
	GetPendingInvitationByVendorEmail(ctx context.Context, vendorID uuid.UUID, email string) (*domain.VendorInvitation, error)
	SaveInvitation(ctx context.Context, inv *domain.VendorInvitation) error
}

// BankRepository defines all vendor bank-account data-access operations.
type BankRepository interface {
	ListByVendor(ctx context.Context, vendorID uuid.UUID) ([]domain.VendorBankAccount, error)
	GetByID(ctx context.Context, vendorID, accountID uuid.UUID) (*domain.VendorBankAccount, error)
	Create(ctx context.Context, a *domain.VendorBankAccount) error
	UpdateFields(ctx context.Context, vendorID, accountID uuid.UUID, updates map[string]interface{}) error
	SoftDelete(ctx context.Context, vendorID, accountID uuid.UUID) error
	SetPrimary(ctx context.Context, vendorID, accountID uuid.UUID) error
}

// SettingsRepository defines all vendor settings data-access operations.
type SettingsRepository interface {
	ListByVendor(ctx context.Context, vendorID uuid.UUID) ([]domain.VendorSetting, error)
	GetByKey(ctx context.Context, vendorID uuid.UUID, key string) (*domain.VendorSetting, error)
	SaveSettingValue(ctx context.Context, row *domain.VendorSetting) error
}
