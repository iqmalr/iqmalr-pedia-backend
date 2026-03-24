package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/pkg/httpclient"
)

var (
	ErrUserNotFound    = errors.New("user not registered")
	ErrUserService     = errors.New("user service request failed")
	ErrInvalidResponse = errors.New("invalid response from user service")
)

// UserDTO is the subset of user profile needed for vendor integrations.
type UserDTO struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
}

type successEnvelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
}

type errorEnvelope struct {
	Success bool `json:"success"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// UserClient calls user-service internal APIs.
type UserClient struct {
	http       *httpclient.Client
	secret     string
	headerName string
}

func NewUserClient(baseURL, internalSecret string, timeout time.Duration) *UserClient {
	return &UserClient{
		http:       httpclient.New(baseURL, timeout),
		secret:     strings.TrimSpace(internalSecret),
		headerName: "X-Internal-Secret",
	}
}

// GetUserByEmail calls GET /internal/users/email/:email (email path-segment URL-encoded).
func (c *UserClient) GetUserByEmail(ctx context.Context, email string) (*UserDTO, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return nil, fmt.Errorf("%w: empty email", ErrInvalidResponse)
	}
	path := "/internal/users/email/" + url.PathEscape(email)
	req, err := c.http.NewRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	if c.secret != "" {
		req.Header.Set(c.headerName, c.secret)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(ctx, req)
	if err != nil {
		if errors.Is(err, httpclient.ErrCircuitOpen) {
			return nil, fmt.Errorf("%w: %v", ErrUserService, err)
		}
		return nil, fmt.Errorf("%w: %v", ErrUserService, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUserService, err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		var env successEnvelope
		if err := json.Unmarshal(body, &env); err != nil || !env.Success || len(env.Data) == 0 {
			return nil, ErrInvalidResponse
		}
		var u UserDTO
		if err := json.Unmarshal(env.Data, &u); err != nil {
			return nil, ErrInvalidResponse
		}
		if u.ID == uuid.Nil {
			return nil, ErrInvalidResponse
		}
		return &u, nil
	case http.StatusNotFound:
		return nil, ErrUserNotFound
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("%w: %s", ErrUserService, strings.TrimSpace(string(body)))
	default:
		return nil, fmt.Errorf("%w: status %d", ErrUserService, resp.StatusCode)
	}
}
