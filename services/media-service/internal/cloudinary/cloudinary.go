package cloudinary

import (
	"bytes"
	"context"
	"crypto/sha1"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

// Client wraps the Cloudinary SDK with helpers needed by media-service.
type Client struct {
	cld *cloudinary.Cloudinary
}

// UploadResult carries the relevant fields from a Cloudinary upload response.
type UploadResult struct {
	PublicID         string
	ResourceType     string
	Format           string
	OriginalFilename string
	URL              string
	SecureURL        string
	Width            int
	Height           int
	Bytes            int64
}

// NewFromURL initialises the Client from a CLOUDINARY_URL environment variable.
func NewFromURL(cloudinaryURL string) (*Client, error) {
	u := strings.TrimSpace(cloudinaryURL)
	if u == "" {
		return nil, fmt.Errorf("cloudinary: empty URL")
	}
	cld, err := cloudinary.NewFromURL(u)
	if err != nil {
		return nil, err
	}
	return &Client{cld: cld}, nil
}

// NewFromKeys initialises the Client from individual credential params.
func NewFromKeys(cloudName, apiKey, apiSecret string) (*Client, error) {
	if strings.TrimSpace(cloudName) == "" || strings.TrimSpace(apiKey) == "" || strings.TrimSpace(apiSecret) == "" {
		return nil, fmt.Errorf("cloudinary: cloud name, api key, and api secret are required")
	}
	cld, err := cloudinary.NewFromParams(cloudName, apiKey, apiSecret)
	if err != nil {
		return nil, err
	}
	return &Client{cld: cld}, nil
}

// Upload uploads raw image bytes to Cloudinary under the specified public ID and folder.
func (c *Client) Upload(ctx context.Context, data []byte, publicID, folder, originalFilename string, overwrite bool) (*UploadResult, error) {
	if c == nil || c.cld == nil {
		return nil, fmt.Errorf("cloudinary: not initialized")
	}

	params := uploader.UploadParams{
		PublicID:         publicID,
		Folder:           folder,
		Overwrite:        api.Bool(overwrite),
		UniqueFilename:   api.Bool(!overwrite),
		UseFilename:      api.Bool(false),
		ResourceType:     "image",
		AllowedFormats:   api.CldAPIArray{"jpg", "jpeg", "png", "webp", "gif"},
		Invalidate:       api.Bool(true),
	}

	resp, err := c.cld.Upload.Upload(ctx, bytes.NewReader(data), params)
	if err != nil {
		return nil, fmt.Errorf("cloudinary upload: %w", err)
	}
	if resp != nil && resp.Error.Message != "" {
		return nil, fmt.Errorf("cloudinary: %s", resp.Error.Message)
	}
	if resp == nil || resp.SecureURL == "" {
		return nil, fmt.Errorf("cloudinary: empty response")
	}

	return &UploadResult{
		PublicID:         resp.PublicID,
		ResourceType:     resp.ResourceType,
		Format:           resp.Format,
		OriginalFilename: originalFilename,
		URL:              resp.URL,
		SecureURL:        resp.SecureURL,
		Width:            resp.Width,
		Height:           resp.Height,
		Bytes:            int64(resp.Bytes),
	}, nil
}

// UploadVideo uploads raw video bytes to Cloudinary with resource_type "video".
func (c *Client) UploadVideo(ctx context.Context, data []byte, publicID, folder, originalFilename string, overwrite bool) (*UploadResult, error) {
	if c == nil || c.cld == nil {
		return nil, fmt.Errorf("cloudinary: not initialized")
	}

	params := uploader.UploadParams{
		PublicID:       publicID,
		Folder:         folder,
		Overwrite:      api.Bool(overwrite),
		UniqueFilename: api.Bool(!overwrite),
		UseFilename:    api.Bool(false),
		ResourceType:   "video",
		AllowedFormats: api.CldAPIArray{"mp4", "webm", "mov", "avi"},
		Invalidate:     api.Bool(true),
	}

	resp, err := c.cld.Upload.Upload(ctx, bytes.NewReader(data), params)
	if err != nil {
		return nil, fmt.Errorf("cloudinary upload: %w", err)
	}
	if resp != nil && resp.Error.Message != "" {
		return nil, fmt.Errorf("cloudinary: %s", resp.Error.Message)
	}
	if resp == nil || resp.SecureURL == "" {
		return nil, fmt.Errorf("cloudinary: empty response")
	}

	return &UploadResult{
		PublicID:         resp.PublicID,
		ResourceType:     resp.ResourceType,
		Format:           resp.Format,
		OriginalFilename: originalFilename,
		URL:              resp.URL,
		SecureURL:        resp.SecureURL,
		Width:            resp.Width,
		Height:           resp.Height,
		Bytes:            int64(resp.Bytes),
	}, nil
}

// Delete destroys a resource on Cloudinary by public ID.
func (c *Client) Delete(ctx context.Context, publicID, resourceType string) error {
	if c == nil || c.cld == nil {
		return fmt.Errorf("cloudinary: not initialized")
	}
	if resourceType == "" {
		resourceType = "image"
	}
	resp, err := c.cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID:     publicID,
		ResourceType: resourceType,
		Invalidate:   api.Bool(true),
	})
	if err != nil {
		return fmt.Errorf("cloudinary destroy: %w", err)
	}
	if resp != nil && resp.Error.Message != "" {
		return fmt.Errorf("cloudinary: %s", resp.Error.Message)
	}
	return nil
}

// GenerateSignature produces a Cloudinary upload signature for client-side uploads.
// It follows the canonical signing algorithm: HMAC-SHA1 over sorted param string + API secret.
func (c *Client) GenerateSignature(params map[string]string, apiSecret string) (string, int64) {
	ts := time.Now().Unix()
	params["timestamp"] = fmt.Sprintf("%d", ts)

	// Build sorted key=value string (exclude api_key and file).
	keys := make([]string, 0, len(params))
	for k := range params {
		if k != "api_key" && k != "file" && k != "resource_type" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	toSign := strings.Join(parts, "&") + apiSecret

	h := sha1.New()
	h.Write([]byte(toSign))
	sig := fmt.Sprintf("%x", h.Sum(nil))

	return sig, ts
}

// CloudName returns the configured cloud name (extracted from the underlying SDK config).
func (c *Client) CloudName() string {
	if c == nil || c.cld == nil {
		return ""
	}
	return c.cld.Config.Cloud.CloudName
}

// APIKey returns the configured API key.
func (c *Client) APIKey() string {
	if c == nil || c.cld == nil {
		return ""
	}
	return c.cld.Config.Cloud.APIKey
}

// APISecret returns the configured API secret (needed for signature generation).
func (c *Client) APISecret() string {
	if c == nil || c.cld == nil {
		return ""
	}
	return c.cld.Config.Cloud.APISecret
}

// ThumbnailURL derives a Cloudinary thumbnail transformation URL from a secure URL.
// It injects width/height crop parameters into the upload path.
func ThumbnailURL(secureURL string, width, height int) string {
	transform := fmt.Sprintf("w_%d,h_%d,c_fill", width, height)
	return strings.Replace(secureURL, "/upload/", "/upload/"+transform+"/", 1)
}
