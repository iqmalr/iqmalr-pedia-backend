package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// VendorCheckActiveResponse matches the vendor-service /internal/vendors/:id/check-active response body.
type VendorCheckActiveResponse struct {
	VendorID           string `json:"vendor_id"`
	IsActive           bool   `json:"is_active"`
	VerificationStatus string `json:"verification_status"`
}

// VendorServiceClient calls vendor-service internal endpoints.
type VendorServiceClient struct {
	baseURL       string
	internalToken string
	httpClient    *http.Client
}

// NewVendorServiceClient creates a client with a fixed 3-second timeout.
func NewVendorServiceClient(baseURL, internalToken string) *VendorServiceClient {
	return &VendorServiceClient{
		baseURL:       baseURL,
		internalToken: internalToken,
		httpClient: &http.Client{
			Timeout: 3 * time.Second,
		},
	}
}

// CheckActive calls GET /internal/vendors/:id/check-active on vendor-service.
//
// Returns:
//   - isActive=true, status=<verification_status>, nil  — vendor found and active
//   - isActive=false, status=<verification_status>, nil — vendor found but inactive
//   - isActive=false, status="not_found", nil           — vendor does not exist (HTTP 404)
//   - isActive=false, status="", err                   — upstream error (caller should treat as 503)
//
// TODO(M6 RabbitMQ): replace this hot-path call with locally cached vendor status synced via vendor.approved/suspended events
func (c *VendorServiceClient) CheckActive(ctx context.Context, vendorID string) (isActive bool, status string, err error) {
	url := fmt.Sprintf("%s/internal/vendors/%s/check-active", c.baseURL, vendorID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, "", fmt.Errorf("vendor client: build request: %w", err)
	}
	req.Header.Set("X-Internal-Token", c.internalToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, "", fmt.Errorf("vendor client: do request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return false, "not_found", nil
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return false, "", fmt.Errorf("vendor client: unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var payload struct {
		Data VendorCheckActiveResponse `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false, "", fmt.Errorf("vendor client: decode response: %w", err)
	}

	return payload.Data.IsActive, payload.Data.VerificationStatus, nil
}
