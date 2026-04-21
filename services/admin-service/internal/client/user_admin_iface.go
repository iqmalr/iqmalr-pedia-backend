package client

import "context"

// UserAdminClient is the subset of InternalClient methods consumed by
// UserAdminService. Declaring it as an interface allows the service to be
// unit-tested with a mock without spinning up real upstream services.
type UserAdminClient interface {
	// ListUsers fetches a paginated user list from user-service.
	// Endpoint: GET /internal/users
	ListUsers(ctx context.Context, p UserListParams) (*UserListResult, error)

	// GetUserFull fetches the full profile for a single user.
	// Endpoint: GET /internal/users/:id/full
	GetUserFull(ctx context.Context, id string) (*UserFullDTO, error)

	// BanUser calls POST /internal/users/:id/ban on user-service.
	BanUser(ctx context.Context, id, reason string) error

	// UnbanUser calls POST /internal/users/:id/unban on user-service.
	UnbanUser(ctx context.Context, id string) error

	// UpdateUser calls PUT /internal/users/:id on user-service with the given field map.
	UpdateUser(ctx context.Context, id string, fields map[string]any) error

	// GetOrderCountsByUser calls GET /internal/orders/count-by-user on transaction-service
	// and returns a map of userID -> order count.
	GetOrderCountsByUser(ctx context.Context, userIDs []string) (map[string]int64, error)
}

// compile-time assertion: *InternalClient must satisfy UserAdminClient.
var _ UserAdminClient = (*InternalClient)(nil)
