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

// UploadBatchResult is the body returned by POST /api/v1/media/upload-batch.
type UploadBatchResult struct {
	BatchID    string            `json:"batchId"`
	TotalFiles int               `json:"totalFiles"`
	Uploaded   []BatchUploadedItem `json:"uploaded"`
	Failed     []BatchFailedItem   `json:"failed"`
	CreatedAt  time.Time         `json:"createdAt"`
}

// BatchUploadedItem is one successfully uploaded entry in a batch upload.
type BatchUploadedItem struct {
	MediaID  string `json:"mediaId"`
	PublicID string `json:"publicId"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

// BatchFailedItem is one failed entry in a batch upload.
type BatchFailedItem struct {
	Filename string `json:"filename"`
	Position int    `json:"position"`
	Reason   string `json:"reason"`
}

// TransformResponse is the body returned by POST /api/v1/media/:id/transform.
type TransformResponse struct {
	MediaID         string      `json:"mediaId"`
	TransformedURL  string      `json:"transformedUrl"`
	SignedURL       string      `json:"signedUrl,omitempty"`
	ExpiresAt       *time.Time  `json:"expiresAt,omitempty"`
	Transformations interface{}  `json:"transformations"`
}

// SearchResponse is the body returned by POST /api/v1/media/search.
type SearchResponse struct {
	Results      []SearchResultItem    `json:"results"`
	TotalResults int64                 `json:"totalResults"`
	Page         int                   `json:"page"`
	Limit        int                   `json:"limit"`
	Aggregations SearchAggregations    `json:"aggregations"`
}

// SearchResultItem is a single hit in the search results.
type SearchResultItem struct {
	MediaID        string      `json:"mediaId"`
	PublicID       string      `json:"publicId"`
	URL            string      `json:"url"`
	Thumbnail      string      `json:"thumbnail"`
	Context        interface{} `json:"context"`
	RelevanceScore float64     `json:"relevanceScore"`
}

// SearchAggregations groups search counts for folders and tags.
type SearchAggregations struct {
	Folders []AggregationBucket `json:"folders"`
	Tags    []AggregationBucket `json:"tags"`
}

// AggregationBucket holds a name/count pair for aggregation results.
type AggregationBucket struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// OptimizedURLsResponse is the body returned by POST /api/v1/media/optimized-urls.
type OptimizedURLsResponse struct {
	Media []OptimizedMediaItem `json:"media"`
}

// OptimizedMediaItem holds named URLs for one media asset.
type OptimizedMediaItem struct {
	MediaID string            `json:"mediaId"`
	URLs    map[string]string `json:"urls"`
}

// VideoThumbnailResponse is the body returned by POST /api/v1/media/video/:id/thumbnail.
type VideoThumbnailResponse struct {
	ThumbnailID string             `json:"thumbnailId"`
	URL         string             `json:"url"`
	Timestamp   float64            `json:"timestamp"`
	Dimensions  DimensionsResponse `json:"dimensions"`
	CreatedAt   time.Time          `json:"createdAt"`
}

// StatisticsResponse is the body returned by GET /api/v1/media/statistics.
type StatisticsResponse struct {
	Period    StatsPeriod   `json:"period"`
	Storage   StatsStorage  `json:"storage"`
	Uploads   StatsUploads  `json:"uploads"`
	Deletions StatsDeletions `json:"deletions"`
}

// StatsPeriod defines the query window for statistics.
type StatsPeriod struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// StatsStorage holds byte/count breakdown by resource type.
type StatsStorage struct {
	TotalBytes     int64                       `json:"totalBytes"`
	TotalGB        float64                     `json:"totalGB"`
	ByType         map[string]StatsTypeStorage `json:"byType"`
}

// StatsTypeStorage holds storage stats for one resource type.
type StatsTypeStorage struct {
	Bytes int64 `json:"bytes"`
	Count int64 `json:"count"`
}

// StatsUploads holds upload counts by resource type.
type StatsUploads struct {
	Total  int64            `json:"total"`
	ByType map[string]int64 `json:"byType"`
}

// StatsDeletions holds deletion stats.
type StatsDeletions struct {
	Total      int64 `json:"total"`
	FreedBytes int64 `json:"freedBytes"`
}
