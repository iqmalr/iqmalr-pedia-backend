package dto

import "time"

// MediaResponse is the full representation returned for a single media asset.
type MediaResponse struct {
	MediaID          string                 `json:"mediaId"`
	PublicID         string                 `json:"publicId"`
	ResourceType     string                 `json:"resourceType"`
	Format           string                 `json:"format"`
	OriginalFilename string                 `json:"originalFilename"`
	URL              string                 `json:"url"`
	SecureURL        string                 `json:"secureUrl"`
	Thumbnail        *ThumbnailResponse     `json:"thumbnail,omitempty"`
	Dimensions       DimensionsResponse     `json:"dimensions"`
	FileSize         int64                  `json:"fileSize"`
	Folder           string                 `json:"folder"`
	Tags             interface{}            `json:"tags"`
	Context          interface{}            `json:"context"`
	OwnerType        string                 `json:"ownerType,omitempty"`
	OwnerID          string                 `json:"ownerId,omitempty"`
	Access           string                 `json:"access"`
	CreatedAt        time.Time              `json:"createdAt"`
	UpdatedAt        time.Time              `json:"updatedAt"`
}

type ThumbnailResponse struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type DimensionsResponse struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// SignatureResponse is the body returned by GET /api/v1/media/upload-signature.
type SignatureResponse struct {
	Signature string                 `json:"signature"`
	Timestamp int64                  `json:"timestamp"`
	APIKey    string                 `json:"apiKey"`
	CloudName string                 `json:"cloudName"`
	UploadURL string                 `json:"uploadUrl"`
	ExpiresAt time.Time              `json:"expiresAt"`
	Params    map[string]interface{} `json:"params"`
}

// DeletedResponse is the body returned after a successful single delete.
type DeletedResponse struct {
	MediaID   string    `json:"mediaId"`
	PublicID  string    `json:"publicId"`
	Deleted   bool      `json:"deleted"`
	DeletedAt time.Time `json:"deletedAt"`
}

// BatchDeleteResult is the result for POST /api/v1/media/delete-batch.
type BatchDeleteResult struct {
	Deleted      []DeletedItem `json:"deleted"`
	Failed       []FailedItem  `json:"failed"`
	DeletedCount int           `json:"deletedCount"`
	FailedCount  int           `json:"failedCount"`
	DeletedAt    time.Time     `json:"deletedAt"`
}

type DeletedItem struct {
	MediaID  string `json:"mediaId"`
	PublicID string `json:"publicId"`
}

type FailedItem struct {
	MediaID string `json:"mediaId"`
	Reason  string `json:"reason"`
}

// ListResponse is the body returned by GET /api/v1/media.
type ListResponse struct {
	Media      []MediaResponse `json:"media"`
	Pagination PaginationMeta  `json:"pagination"`
	Summary    ListSummary     `json:"summary"`
}

type PaginationMeta struct {
	Page        int   `json:"page"`
	Limit       int   `json:"limit"`
	TotalItems  int64 `json:"totalItems"`
	TotalPages  int   `json:"totalPages"`
	HasNextPage bool  `json:"hasNextPage"`
}

// ListSummary aggregates counts by resource type and total storage size.
type ListSummary struct {
	ByType    map[string]int64 `json:"byType"`
	TotalSize int64            `json:"totalSize"`
}

// UpdatedMetaResponse is the body returned by PUT /api/v1/media/:id.
type UpdatedMetaResponse struct {
	MediaID   string      `json:"mediaId"`
	PublicID  string      `json:"publicId"`
	Tags      interface{} `json:"tags"`
	Context   interface{} `json:"context"`
	Access    string      `json:"access"`
	UpdatedAt time.Time   `json:"updatedAt"`
}
