package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// --- RajaOngkir response structs ---

type rajaOngkirEnvelope struct {
	RajaOngkir struct {
		Status struct {
			Code        int    `json:"code"`
			Description string `json:"description"`
		} `json:"status"`
		Results json.RawMessage `json:"results"`
	} `json:"rajaongkir"`
}

// ROProvince is a province from RajaOngkir API.
type ROProvince struct {
	ProvinceID string `json:"province_id"`
	Province   string `json:"province"`
}

// ROCity is a city from RajaOngkir API.
type ROCity struct {
	CityID     string `json:"city_id"`
	ProvinceID string `json:"province_id"`
	Province   string `json:"province"`
	Type       string `json:"type"`
	CityName   string `json:"city_name"`
	PostalCode string `json:"postal_code"`
}

// ROCostResult is one courier's cost results from RajaOngkir API.
type ROCostResult struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Costs []struct {
		Service     string `json:"service"`
		Description string `json:"description"`
		Cost        []struct {
			Value int    `json:"value"`
			ETD   string `json:"etd"`
			Note  string `json:"note"`
		} `json:"cost"`
	} `json:"costs"`
}

// --- Client interface ---

// RajaOngkirClient defines the contract for RajaOngkir API calls.
type RajaOngkirClient interface {
	GetProvinces(ctx context.Context) ([]ROProvince, error)
	GetCities(ctx context.Context, provinceID string) ([]ROCity, error)
	GetAllCities(ctx context.Context) ([]ROCity, error)
	GetCost(ctx context.Context, origin, destination string, weight int, courier string) ([]ROCostResult, error)
}

// --- HTTP implementation ---

type rajaOngkirHTTPClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewRajaOngkirClient creates a new RajaOngkir HTTP client.
func NewRajaOngkirClient(baseURL, apiKey string) RajaOngkirClient {
	return &rajaOngkirHTTPClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *rajaOngkirHTTPClient) doGet(ctx context.Context, path string, query url.Values) (json.RawMessage, error) {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("rajaongkir request: %w", err)
	}
	req.Header.Set("key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("rajaongkir unavailable: %w", err)
	}
	defer resp.Body.Close()

	return c.decodeEnvelope(resp)
}

func (c *rajaOngkirHTTPClient) doPost(ctx context.Context, path string, form url.Values) (json.RawMessage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("rajaongkir request: %w", err)
	}
	req.Header.Set("key", c.apiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("rajaongkir unavailable: %w", err)
	}
	defer resp.Body.Close()

	return c.decodeEnvelope(resp)
}

func (c *rajaOngkirHTTPClient) decodeEnvelope(resp *http.Response) (json.RawMessage, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("rajaongkir read body: %w", err)
	}

	var env rajaOngkirEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("rajaongkir decode: %w (status %d)", err, resp.StatusCode)
	}

	if env.RajaOngkir.Status.Code != 200 {
		return nil, fmt.Errorf("rajaongkir error %d: %s",
			env.RajaOngkir.Status.Code, env.RajaOngkir.Status.Description)
	}

	return env.RajaOngkir.Results, nil
}

// GetProvinces returns all provinces.
func (c *rajaOngkirHTTPClient) GetProvinces(ctx context.Context) ([]ROProvince, error) {
	raw, err := c.doGet(ctx, "/province", nil)
	if err != nil {
		return nil, err
	}
	var provinces []ROProvince
	if err := json.Unmarshal(raw, &provinces); err != nil {
		return nil, fmt.Errorf("rajaongkir decode provinces: %w", err)
	}
	return provinces, nil
}

// GetCities returns cities for a given province (empty provinceID = all cities).
func (c *rajaOngkirHTTPClient) GetCities(ctx context.Context, provinceID string) ([]ROCity, error) {
	q := url.Values{}
	if provinceID != "" {
		q.Set("province", provinceID)
	}
	raw, err := c.doGet(ctx, "/city", q)
	if err != nil {
		return nil, err
	}
	var cities []ROCity
	if err := json.Unmarshal(raw, &cities); err != nil {
		return nil, fmt.Errorf("rajaongkir decode cities: %w", err)
	}
	return cities, nil
}

// GetAllCities returns all cities (no province filter).
func (c *rajaOngkirHTTPClient) GetAllCities(ctx context.Context) ([]ROCity, error) {
	return c.GetCities(ctx, "")
}

// GetCost calculates shipping cost between two cities.
func (c *rajaOngkirHTTPClient) GetCost(ctx context.Context, origin, destination string, weight int, courier string) ([]ROCostResult, error) {
	form := url.Values{
		"origin":      {origin},
		"destination": {destination},
		"weight":      {fmt.Sprintf("%d", weight)},
		"courier":     {courier},
	}
	raw, err := c.doPost(ctx, "/cost", form)
	if err != nil {
		return nil, err
	}
	var results []ROCostResult
	if err := json.Unmarshal(raw, &results); err != nil {
		return nil, fmt.Errorf("rajaongkir decode cost: %w", err)
	}
	return results, nil
}
