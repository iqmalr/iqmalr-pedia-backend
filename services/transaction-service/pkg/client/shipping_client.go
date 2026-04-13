package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
)

// ShippingClient calculates shipping quotes.
type ShippingClient interface {
	CalculateShipping(ctx context.Context, address dto.SetShippingAddressRequest, cartWeightGrams float64) ([]dto.ShippingOption, error)
}

// --- HTTP implementation (calls shipping-service) ---

type shippingHTTPClient struct {
	baseURL       string
	internalToken string
	httpClient    *http.Client
}

// NewShippingHTTPClient returns a client that calls shipping-service over HTTP.
func NewShippingHTTPClient(baseURL, internalToken string) ShippingClient {
	return &shippingHTTPClient{
		baseURL:       baseURL,
		internalToken: internalToken,
		httpClient:    &http.Client{Timeout: 10 * time.Second},
	}
}

type calculateRequest struct {
	Address     string  `json:"address"`
	WeightGrams float64 `json:"weight_grams"`
}

type calculateResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Options []dto.ShippingOption `json:"options"`
	} `json:"data"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (c *shippingHTTPClient) CalculateShipping(ctx context.Context, address dto.SetShippingAddressRequest, cartWeightGrams float64) ([]dto.ShippingOption, error) {
	body, _ := json.Marshal(calculateRequest{
		Address:     fmt.Sprintf("%s, %s, %s %s", address.AddressLine1, address.City, address.State, address.PostalCode),
		WeightGrams: cartWeightGrams,
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/shipping/calculate", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("shipping request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", c.internalToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("shipping-service unavailable: %w", err)
	}
	defer resp.Body.Close()

	var result calculateResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode shipping response: %w", err)
	}
	if !result.Success || resp.StatusCode >= 400 {
		return nil, fmt.Errorf("shipping-service error: %s", result.Error.Message)
	}
	return result.Data.Options, nil
}

// --- Stub implementation (fallback when shipping-service not configured) ---

type shippingClientStub struct{}

// NewShippingClientStub returns a stub that serves mock shipping options.
func NewShippingClientStub() ShippingClient {
	return &shippingClientStub{}
}

func (shippingClientStub) CalculateShipping(_ context.Context, _ dto.SetShippingAddressRequest, _ float64) ([]dto.ShippingOption, error) {
	return []dto.ShippingOption{
		{ID: "jne_reg", Name: "JNE Reguler", Carrier: "JNE", EstimatedDays: "3-5", Cost: 15000},
		{ID: "jne_yes", Name: "JNE YES", Carrier: "JNE", EstimatedDays: "1-2", Cost: 35000},
		{ID: "sicepat_best", Name: "SiCepat BEST", Carrier: "SiCepat", EstimatedDays: "2-4", Cost: 18000},
	}, nil
}
