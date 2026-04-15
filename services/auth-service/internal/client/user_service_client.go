package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// UserStatusChecker is the interface for checking user account status from user-service.
// Keeping this behind an interface allows the auth service layer to be tested without
// a real HTTP dependency.
type UserStatusChecker interface {
	// CheckActive returns (isActive, status, err).
	// status is one of: "active", "banned", "inactive", "not_found".
	// A 404 from upstream is translated to (false, "not_found", nil) — caller decides.
	// Network/timeout errors are returned as err; caller must decide fail-open vs fail-closed.
	CheckActive(ctx context.Context, userID string) (isActive bool, status string, err error)
}

type userServiceClient struct {
	httpClient       *http.Client
	baseURL          string
	internalAPIToken string
}

// NewUserServiceClient constructs a UserStatusChecker that calls user-service's
// GET /internal/users/:id/check-active endpoint.
// A dedicated 3-second timeout is used because this call sits on the login hot path.
func NewUserServiceClient(baseURL, internalAPIToken string) UserStatusChecker {
	return &userServiceClient{
		httpClient: &http.Client{
			Timeout: 3 * time.Second,
		},
		baseURL:          baseURL,
		internalAPIToken: internalAPIToken,
	}
}

type checkActiveResponse struct {
	Success bool `json:"success"`
	Data    struct {
		UserID   string `json:"user_id"`
		IsActive bool   `json:"is_active"`
		Status   string `json:"status"`
	} `json:"data"`
}

func (c *userServiceClient) CheckActive(ctx context.Context, userID string) (bool, string, error) {
	url := fmt.Sprintf("%s/internal/users/%s/check-active", c.baseURL, userID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, "", fmt.Errorf("user_service_client: build request: %w", err)
	}
	req.Header.Set("X-Internal-Token", c.internalAPIToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, "", fmt.Errorf("user_service_client: do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return false, "not_found", nil
	}

	if resp.StatusCode != http.StatusOK {
		return false, "", fmt.Errorf("user_service_client: unexpected status %d", resp.StatusCode)
	}

	var body checkActiveResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return false, "", fmt.Errorf("user_service_client: decode response: %w", err)
	}

	return body.Data.IsActive, body.Data.Status, nil
}
