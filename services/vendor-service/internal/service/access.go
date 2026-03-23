package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/repository"
)

// EnsureVendorExists memastikan toko ada; mengembalikan ErrNotFound jika tidak.
func EnsureVendorExists(ctx context.Context, vr *repository.VendorRepository, vendorID uuid.UUID) (*domain.VendorStore, error) {
	v, err := vr.GetByID(ctx, vendorID)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, ErrNotFound
	}
	return v, nil
}

// EnsureTeamMember: pemilik toko atau anggota aktif vendor_users.
func EnsureTeamMember(ctx context.Context, vr *repository.VendorRepository, vendorID, actorID uuid.UUID) error {
	store, err := EnsureVendorExists(ctx, vr, vendorID)
	if err != nil {
		return err
	}
	if store.OwnerID == actorID {
		return nil
	}
	m, err := vr.FindActiveMembership(ctx, vendorID, actorID)
	if err != nil {
		return err
	}
	if m != nil {
		return nil
	}
	return ErrForbiddenTeam
}

// EnsureTeamAdmin: pemilik toko atau owner/admin di vendor_users.
func EnsureTeamAdmin(ctx context.Context, vr *repository.VendorRepository, vendorID, actorID uuid.UUID) error {
	store, err := EnsureVendorExists(ctx, vr, vendorID)
	if err != nil {
		return err
	}
	if store.OwnerID == actorID {
		return nil
	}
	m, err := vr.FindActiveMembership(ctx, vendorID, actorID)
	if err != nil {
		return err
	}
	if m == nil {
		return ErrForbiddenTeamAdmin
	}
	if m.Role == "owner" || m.Role == "admin" {
		return nil
	}
	return ErrForbiddenTeamAdmin
}
