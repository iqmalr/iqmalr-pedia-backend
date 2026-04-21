package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/domain"
	"gorm.io/gorm"
)

type AddressRepository struct {
	db *gorm.DB
}

func NewAddressRepository(db *gorm.DB) *AddressRepository {
	return &AddressRepository{db: db}
}

func (r *AddressRepository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Address, error) {
	var addrs []*domain.Address
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("is_default DESC, created_at ASC").
		Find(&addrs).Error
	if err != nil {
		return nil, err
	}
	for _, a := range addrs {
		a.FullAddress = a.FullAddressString()
	}
	return addrs, nil
}

func (r *AddressRepository) GetByIDAndUserID(ctx context.Context, id, userID uuid.UUID) (*domain.Address, error) {
	var a domain.Address
	err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&a).Error
	if err != nil {
		return nil, err
	}
	a.FullAddress = a.FullAddressString()
	return &a, nil
}

func (r *AddressRepository) Create(ctx context.Context, a *domain.Address) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *AddressRepository) Update(ctx context.Context, a *domain.Address) error {
	res := r.db.WithContext(ctx).Model(&domain.Address{}).
		Where("id = ? AND user_id = ?", a.ID, a.UserID).
		Updates(map[string]interface{}{
			"label":           a.Label,
			"recipient_name":  a.RecipientName,
			"phone":           a.Phone,
			"address_line1":   a.AddressLine1,
			"address_line2":   a.AddressLine2,
			"city":            a.City,
			"state":           a.State,
			"postal_code":     a.PostalCode,
			"country":         a.Country,
			"latitude":        a.Latitude,
			"longitude":       a.Longitude,
			"is_default":      a.IsDefault,
			"address_type":    a.AddressType,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *AddressRepository) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&domain.Address{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *AddressRepository) UnsetDefaultForUser(ctx context.Context, userID uuid.UUID, exceptID *uuid.UUID) error {
	q := r.db.WithContext(ctx).Model(&domain.Address{}).
		Where("user_id = ?", userID)
	if exceptID != nil {
		q = q.Where("id != ?", *exceptID)
	}
	return q.Updates(map[string]interface{}{
		"is_default": false,
	}).Error
}
