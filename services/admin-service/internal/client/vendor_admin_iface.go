package client

import (
	"context"
	"time"
)

// VendorAdminClient is the subset of InternalClient methods consumed by
// VendorAdminService. Declaring it as an interface allows the service to be
// unit-tested with a mock without spinning up real upstream services.
type VendorAdminClient interface {
	// ListVendors fetches a paginated vendor list from vendor-service.
	// Endpoint: GET /internal/vendors?page=...&limit=...&...
	ListVendors(ctx context.Context, p ListVendorsParams) (*VendorListResult, error)

	// GetVendorFull fetches the full profile for a single vendor.
	// Endpoint: GET /internal/vendors/:id/full
	GetVendorFull(ctx context.Context, id string) (*VendorFullDTO, error)

	// ApproveVendor calls POST /internal/vendors/:id/approve on vendor-service.
	// adminID is forwarded as the X-Admin-Id header.
	// Returns ErrVendorStateConflict when vendor is not in 'pending' state (upstream 409).
	ApproveVendor(ctx context.Context, adminID, id, notes string) error

	// RejectVendor calls POST /internal/vendors/:id/reject on vendor-service.
	// Returns ErrVendorStateConflict when vendor is not in 'pending' state (upstream 409).
	RejectVendor(ctx context.Context, adminID, id, reason string) error

	// SuspendVendor calls POST /internal/vendors/:id/suspend on vendor-service.
	// Returns ErrVendorStateConflict when vendor is not in 'approved' state (upstream 409).
	SuspendVendor(ctx context.Context, adminID, id, reason string) error

	// ActivateVendor calls POST /internal/vendors/:id/activate on vendor-service.
	// Returns ErrVendorStateConflict when vendor is not in 'suspended' state (upstream 409).
	ActivateVendor(ctx context.Context, adminID, id string) error

	// UpdateVendorCommission calls PUT /internal/vendors/:id/commission on vendor-service.
	UpdateVendorCommission(ctx context.Context, adminID, id string, rate float64) error

	// GetProductCountByVendor calls GET /internal/products/count-by-vendor on product-service
	// and returns a map of vendorID -> product count.
	GetProductCountByVendor(ctx context.Context, vendorIDs []string) (map[string]int64, error)

	// GetSalesByVendor calls GET /internal/orders/sales-by-vendor on transaction-service
	// and returns a map of vendorID -> VendorSalesDTO.
	// from and to are optional; pass nil to omit the time window.
	GetSalesByVendor(ctx context.Context, vendorIDs []string, from, to *time.Time) (map[string]VendorSalesDTO, error)
}

// compile-time assertion: *InternalClient must satisfy VendorAdminClient.
var _ VendorAdminClient = (*InternalClient)(nil)
