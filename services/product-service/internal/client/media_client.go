package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

// MediaClient calls media-service to upload/delete images.
type MediaClient struct {
	baseURL       string
	internalToken string
	httpClient    *http.Client
}

func NewMediaClient(baseURL, internalToken string) *MediaClient {
	return &MediaClient{
		baseURL:       baseURL,
		internalToken: internalToken,
		httpClient:    &http.Client{Timeout: 30 * time.Second},
	}
}

// uploadResponse is the media-service JSON envelope.
type uploadResponse struct {
	Success bool `json:"success"`
	Data    struct {
		SecureURL string `json:"secureUrl"`
		MediaID   string `json:"mediaId"`
		PublicID  string `json:"publicId"`
	} `json:"data"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// UploadImage sends image bytes to media-service and returns the secure URL.
func (c *MediaClient) UploadImage(data []byte, folder, publicID string) (secureURL string, err error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", "image.jpg")
	if err != nil {
		return "", fmt.Errorf("create form file: %w", err)
	}
	if _, err := io.Copy(part, bytes.NewReader(data)); err != nil {
		return "", fmt.Errorf("copy file data: %w", err)
	}
	if folder != "" {
		_ = writer.WriteField("folder", folder)
	}
	if publicID != "" {
		_ = writer.WriteField("publicId", publicID)
	}
	_ = writer.WriteField("overwrite", "true")
	_ = writer.Close()

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/internal/media/upload", body)
	if err != nil {
		return "", fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-Internal-Token", c.internalToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("media-service request: %w", err)
	}
	defer resp.Body.Close()

	var result uploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if !result.Success || resp.StatusCode >= 400 {
		return "", fmt.Errorf("media-service error: %s", result.Error.Message)
	}
	return result.Data.SecureURL, nil
}
