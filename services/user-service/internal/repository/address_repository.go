package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AddressRepository struct {
	pool *pgxpool.Pool
}

func NewAddressRepository(pool *pgxpool.Pool) *AddressRepository {
	return &AddressRepository{pool: pool}
}

func (r *AddressRepository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Address, error) {
	query := `
		SELECT id, user_id, label, recipient_name, phone, address_line1, address_line2,
		       city, state, postal_code, country, latitude, longitude, is_default, address_type,
		       created_at, updated_at
		FROM user_addresses
		WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY is_default DESC, created_at ASC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addrs []*domain.Address
	for rows.Next() {
		var a domain.Address
		err := rows.Scan(
			&a.ID, &a.UserID, &a.Label, &a.RecipientName, &a.Phone, &a.AddressLine1, &a.AddressLine2,
			&a.City, &a.State, &a.PostalCode, &a.Country, &a.Latitude, &a.Longitude,
			&a.IsDefault, &a.AddressType, &a.CreatedAt, &a.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		a.FullAddress = a.FullAddressString()
		addrs = append(addrs, &a)
	}
	return addrs, rows.Err()
}

func (r *AddressRepository) GetByIDAndUserID(ctx context.Context, id, userID uuid.UUID) (*domain.Address, error) {
	query := `
		SELECT id, user_id, label, recipient_name, phone, address_line1, address_line2,
		       city, state, postal_code, country, latitude, longitude, is_default, address_type,
		       created_at, updated_at
		FROM user_addresses
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
	`
	var a domain.Address
	err := r.pool.QueryRow(ctx, query, id, userID).Scan(
		&a.ID, &a.UserID, &a.Label, &a.RecipientName, &a.Phone, &a.AddressLine1, &a.AddressLine2,
		&a.City, &a.State, &a.PostalCode, &a.Country, &a.Latitude, &a.Longitude,
		&a.IsDefault, &a.AddressType, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	a.FullAddress = a.FullAddressString()
	return &a, nil
}

func (r *AddressRepository) Create(ctx context.Context, a *domain.Address) error {
	query := `
		INSERT INTO user_addresses (id, user_id, label, recipient_name, phone, address_line1, address_line2,
		                           city, state, postal_code, country, latitude, longitude, is_default, address_type)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`
	_, err := r.pool.Exec(ctx, query,
		a.ID, a.UserID, a.Label, a.RecipientName, a.Phone, a.AddressLine1, a.AddressLine2,
		a.City, a.State, a.PostalCode, a.Country, a.Latitude, a.Longitude, a.IsDefault, a.AddressType,
	)
	return err
}

func (r *AddressRepository) Update(ctx context.Context, a *domain.Address) error {
	query := `
		UPDATE user_addresses
		SET label = COALESCE($2, label),
		    recipient_name = COALESCE($3, recipient_name),
		    phone = COALESCE($4, phone),
		    address_line1 = COALESCE($5, address_line1),
		    address_line2 = $6,
		    city = COALESCE($7, city),
		    state = COALESCE($8, state),
		    postal_code = COALESCE($9, postal_code),
		    country = COALESCE($10, country),
		    latitude = $11,
		    longitude = $12,
		    is_default = $13,
		    address_type = COALESCE($14, address_type),
		    updated_at = NOW()
		WHERE id = $1 AND user_id = $15 AND deleted_at IS NULL
	`
	result, err := r.pool.Exec(ctx, query,
		a.ID, a.Label, a.RecipientName, a.Phone, a.AddressLine1, a.AddressLine2,
		a.City, a.State, a.PostalCode, a.Country, a.Latitude, a.Longitude, a.IsDefault, a.AddressType, a.UserID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *AddressRepository) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	query := `UPDATE user_addresses SET deleted_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`
	result, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// UnsetDefaultForUser sets is_default = false for all addresses of the user except the given id.
func (r *AddressRepository) UnsetDefaultForUser(ctx context.Context, userID uuid.UUID, exceptID *uuid.UUID) error {
	var err error
	if exceptID != nil {
		_, err = r.pool.Exec(ctx, `UPDATE user_addresses SET is_default = false, updated_at = NOW() WHERE user_id = $1 AND deleted_at IS NULL AND id != $2`, userID, *exceptID)
	} else {
		_, err = r.pool.Exec(ctx, `UPDATE user_addresses SET is_default = false, updated_at = NOW() WHERE user_id = $1 AND deleted_at IS NULL`, userID)
	}
	return err
}
