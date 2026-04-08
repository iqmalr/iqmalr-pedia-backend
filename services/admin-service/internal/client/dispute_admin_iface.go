package client

import "context"

// DisputeAdminClient is the subset of InternalClient methods consumed by
// DisputeAdminService. Declaring it as an interface allows the service to be
// unit-tested with a mock without spinning up real upstream services.
type DisputeAdminClient interface {
	// AdminListDisputes fetches a paginated list of disputes from transaction-service.
	// Endpoint: GET /internal/disputes
	//
	// TODO(task-06): transaction-service does not yet expose GET /internal/disputes.
	// The disputes table was added in transaction-service migration 000003; the
	// HTTP endpoint must still be wired in transaction-service before this returns
	// real data.
	AdminListDisputes(ctx context.Context, p AdminDisputeListParams) (*AdminDisputeListResult, error)

	// AdminGetDispute fetches a single dispute by ID from transaction-service.
	// Endpoint: GET /internal/disputes/:id
	//
	// TODO(task-06): transaction-service does not yet expose GET /internal/disputes/:id.
	AdminGetDispute(ctx context.Context, id string) (interface{}, error)

	// AdminResolveDispute closes a dispute and optionally triggers a refund.
	// Endpoint: POST /internal/disputes/:id/resolve
	// Returns ErrDisputeAlreadyResolved on HTTP 409.
	//
	// TODO(task-06): transaction-service does not yet expose
	// POST /internal/disputes/:id/resolve.
	AdminResolveDispute(ctx context.Context, adminID, id, resolutionNotes string, refund *AdminDisputeRefundInput) (map[string]interface{}, error)
}

// compile-time assertion: *InternalClient must satisfy DisputeAdminClient.
var _ DisputeAdminClient = (*InternalClient)(nil)
