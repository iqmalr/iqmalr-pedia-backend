package client

import (
	"context"
	"net/url"
)

// ProductAdminClient is the subset of InternalClient methods consumed by
// ProductAdminService. Declaring it as an interface allows the service to be
// unit-tested with a mock without spinning up real upstream services.
type ProductAdminClient interface {
	// ListProductsForModeration fetches a paginated list of products from the
	// moderation queue.
	// Endpoint: GET /internal/products/moderation?page=...&limit=...&...
	ListProductsForModeration(ctx context.Context, adminID string, q url.Values) (*ProductListResult, error)

	// GetProductForAdmin fetches the full product record including moderation
	// fields.
	// Endpoint: GET /internal/products/:id/admin
	GetProductForAdmin(ctx context.Context, adminID, id string) (*ProductFullItem, error)

	// ModerateProduct calls POST /internal/products/:id/moderate on product-service.
	// action must be one of: approve | reject | request_changes | takedown.
	// Returns ErrProductStateConflict on HTTP 409.
	ModerateProduct(ctx context.Context, adminID, id, action, notes string) (*ProductFullItem, error)

	// FeatureProduct calls POST /internal/products/:id/feature on product-service.
	// Returns the updated product record.
	FeatureProduct(ctx context.Context, adminID, id string, featured bool) (*ProductFullItem, error)
}

// compile-time assertion: *InternalClient must satisfy ProductAdminClient.
var _ ProductAdminClient = (*InternalClient)(nil)
