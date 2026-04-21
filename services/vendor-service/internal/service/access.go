package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
)

// EnsureVendorExists returns the store or ErrNotFound if the vendor does not exist.
func EnsureVendorExists(ctx context.Context, vr VendorRepository, vendorID uuid.UUID) (*domain.VendorStore, error) {
	v, err := vr.GetByID(ctx, vendorID)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, ErrNotFound
	}
	return v, nil
}

// EnsureTeamMember passes if the actor is the store owner or an active vendor_users member.
func EnsureTeamMember(ctx context.Context, vr VendorRepository, vendorID, actorID uuid.UUID) error {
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

// EnsureTeamAdmin passes if the actor is the store owner or has the owner/admin role in vendor_users.
func EnsureTeamAdmin(ctx context.Context, vr VendorRepository, vendorID, actorID uuid.UUID) error {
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
