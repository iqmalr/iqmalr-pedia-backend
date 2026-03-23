package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"gorm.io/gorm"
)

type TeamRepository struct {
	db *gorm.DB
}

func NewTeamRepository(db *gorm.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

func (r *TeamRepository) ListMembersByVendor(ctx context.Context, vendorID uuid.UUID) ([]domain.VendorUser, error) {
	var rows []domain.VendorUser
	err := r.db.WithContext(ctx).
		Where("vendor_id = ?", vendorID).
		Order("created_at ASC").
		Find(&rows).Error
	return rows, err
}

func (r *TeamRepository) GetMember(ctx context.Context, vendorID, userID uuid.UUID) (*domain.VendorUser, error) {
	var u domain.VendorUser
	err := r.db.WithContext(ctx).
		Where("vendor_id = ? AND user_id = ?", vendorID, userID).
		First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *TeamRepository) CreateMember(ctx context.Context, u *domain.VendorUser) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *TeamRepository) UpdateMember(ctx context.Context, vendorID, userID uuid.UUID, role string, permissions []byte, isActive bool) error {
	res := r.db.WithContext(ctx).Model(&domain.VendorUser{}).
		Where("vendor_id = ? AND user_id = ?", vendorID, userID).
		Updates(map[string]interface{}{
			"role":         role,
			"permissions":  permissions,
			"is_active":    isActive,
			"updated_at":   time.Now().UTC(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *TeamRepository) DeleteMember(ctx context.Context, vendorID, userID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("vendor_id = ? AND user_id = ?", vendorID, userID).
		Delete(&domain.VendorUser{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *TeamRepository) CreateInvitation(ctx context.Context, inv *domain.VendorInvitation) error {
	return r.db.WithContext(ctx).Create(inv).Error
}

func (r *TeamRepository) GetInvitationByToken(ctx context.Context, token string) (*domain.VendorInvitation, error) {
	var inv domain.VendorInvitation
	err := r.db.WithContext(ctx).Where("token = ?", token).First(&inv).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &inv, nil
}

func (r *TeamRepository) GetPendingInvitationByVendorEmail(ctx context.Context, vendorID uuid.UUID, email string) (*domain.VendorInvitation, error) {
	var inv domain.VendorInvitation
	err := r.db.WithContext(ctx).
		Where("vendor_id = ? AND LOWER(email) = ? AND status = ?", vendorID, strings.ToLower(strings.TrimSpace(email)), "pending").
		First(&inv).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &inv, nil
}

func (r *TeamRepository) SaveInvitation(ctx context.Context, inv *domain.VendorInvitation) error {
	return r.db.WithContext(ctx).Save(inv).Error
}
