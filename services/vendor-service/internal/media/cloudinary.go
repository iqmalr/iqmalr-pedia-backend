package media

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

type Cloudinary struct {
	cld *cloudinary.Cloudinary
}

func NewCloudinaryFromURL(cloudinaryURL string) (*Cloudinary, error) {
	u := strings.TrimSpace(cloudinaryURL)
	if u == "" {
		return nil, fmt.Errorf("cloudinary: empty URL")
	}
	cld, err := cloudinary.NewFromURL(u)
	if err != nil {
		return nil, err
	}
	return &Cloudinary{cld: cld}, nil
}

func NewCloudinaryFromKeys(cloudName, apiKey, apiSecret string) (*Cloudinary, error) {
	if strings.TrimSpace(cloudName) == "" || strings.TrimSpace(apiKey) == "" || strings.TrimSpace(apiSecret) == "" {
		return nil, fmt.Errorf("cloudinary: cloud name, api key, and api secret are required")
	}
	cld, err := cloudinary.NewFromParams(cloudName, apiKey, apiSecret)
	if err != nil {
		return nil, err
	}
	return &Cloudinary{cld: cld}, nil
}

func (c *Cloudinary) UploadImage(ctx context.Context, publicID string, data []byte) (secureURL string, err error) {
	if c == nil || c.cld == nil {
		return "", fmt.Errorf("cloudinary: not initialized")
	}
	resp, err := c.cld.Upload.Upload(ctx, bytes.NewReader(data), uploader.UploadParams{
		PublicID:       publicID,
		Overwrite:      api.Bool(true),
		UniqueFilename: api.Bool(false),
		UseFilename:    api.Bool(false),
		ResourceType:   "image",
		AllowedFormats: api.CldAPIArray{"jpg", "jpeg", "png", "webp"},
		Invalidate:     api.Bool(true),
	})
	if err != nil {
		return "", err
	}
	if resp != nil && resp.Error.Message != "" {
		return "", fmt.Errorf("cloudinary: %s", resp.Error.Message)
	}
	if resp == nil || resp.SecureURL == "" {
		return "", fmt.Errorf("cloudinary: empty response")
	}
	return resp.SecureURL, nil
}
