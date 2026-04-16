package dto

// UploadRequest carries metadata sent alongside a multipart file upload.
type UploadRequest struct {
	Folder      string            `form:"folder"`
	Tags        string            `form:"tags"`        // comma-separated
	Context     string            `form:"context"`     // key=value|key2=value2
	OwnerType   string            `form:"ownerType"`
	OwnerID     string            `form:"ownerId"`
	Access      string            `form:"access"`      // public | private
	PublicID    string            `form:"publicId"`    // optional custom public_id
	Overwrite   bool              `form:"overwrite"`
}

// SignatureRequest are the query parameters for GET /api/v1/media/upload-signature.
type SignatureRequest struct {
	Folder         string `form:"folder" binding:"required"`
	Tags           string `form:"tags"`
	Timestamp      int64  `form:"timestamp"`
	Transformation string `form:"transformation"`
	PublicID       string `form:"publicId"`
}

// UpdateMetadataRequest is the body for PUT /api/v1/media/:id.
type UpdateMetadataRequest struct {
	Tags    []string               `json:"tags"`
	Context map[string]interface{} `json:"context"`
	Access  string                 `json:"access"`
}

// DeleteBatchRequest is the body for POST /api/v1/media/delete-batch.
type DeleteBatchRequest struct {
	MediaIDs []string `json:"mediaIds" binding:"required,min=1"`
}

// ListRequest maps query params for GET /api/v1/media.
type ListRequest struct {
	Folder       string `form:"folder"`
	Tags         string `form:"tags"`         // comma-separated filter
	OwnerID      string `form:"ownerId"`
	ResourceType string `form:"type"`         // image | video | raw
	StartDate    string `form:"startDate"`    // RFC3339 or YYYY-MM-DD
	EndDate      string `form:"endDate"`      // RFC3339 or YYYY-MM-DD
	Sort         string `form:"sort"`         // e.g. -createdAt, createdAt
	Page         int    `form:"page"`
	Limit        int    `form:"limit"`
}

// HealthResponse is the body returned by /health and /ready.
type HealthResponse struct {
	Status string `json:"status"`
}

// SearchRequest is the body for POST /api/v1/media/search.
type SearchRequest struct {
	Query        string                 `json:"query"`
	Folder       string                 `json:"folder"`
	Tags         []string               `json:"tags"`
	ResourceType string                 `json:"resourceType"`
	Context      map[string]string      `json:"context"`
	DateRange    *DateRangeFilter       `json:"dateRange"`
	Page         int                    `json:"page"`
	Limit        int                    `json:"limit"`
}

// DateRangeFilter is used in SearchRequest to filter by date.
type DateRangeFilter struct {
	Start string `json:"start"` // YYYY-MM-DD
	End   string `json:"end"`   // YYYY-MM-DD
}

// TransformRequest is the body for POST /api/v1/media/:id/transform.
type TransformRequest struct {
	Transformations []TransformationStep `json:"transformations" binding:"required,min=1"`
	Signed          bool                 `json:"signed"`
	ExpiresIn       int                  `json:"expiresIn"` // seconds
}

// TransformationStep holds one Cloudinary transformation operation.
type TransformationStep struct {
	Width   *int    `json:"width,omitempty"`
	Height  *int    `json:"height,omitempty"`
	Crop    string  `json:"crop,omitempty"`
	Gravity string  `json:"gravity,omitempty"`
	Quality string  `json:"quality,omitempty"`
	Format  string  `json:"format,omitempty"`
	Effect  string  `json:"effect,omitempty"`
}

// OptimizedURLsRequest is the body for POST /api/v1/media/optimized-urls.
type OptimizedURLsRequest struct {
	MediaIDs []string     `json:"mediaIds" binding:"required,min=1"`
	Sizes    []SizeSpec   `json:"sizes" binding:"required,min=1"`
	Format   string       `json:"format"`
	Quality  string       `json:"quality"`
}

// SizeSpec describes one named size variant in an optimized-urls request.
type SizeSpec struct {
	Name   string `json:"name" binding:"required"`
	Width  *int   `json:"width"`
	Height *int   `json:"height"`
	Crop   string `json:"crop"`
}

// VideoThumbnailRequest is the body for POST /api/v1/media/video/:id/thumbnail.
type VideoThumbnailRequest struct {
	Timestamp float64 `json:"timestamp"` // seconds into the video
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	Format    string  `json:"format"` // jpg | png | webp
	Save      bool    `json:"save"`
}

// CloudinaryWebhookPayload is the body sent by Cloudinary to POST /media/webhook/cloudinary.
type CloudinaryWebhookPayload struct {
	NotificationType string `json:"notification_type"`
	Timestamp        int64  `json:"timestamp"`
	PublicID         string `json:"public_id"`
	ResourceType     string `json:"resource_type"`
	Type             string `json:"type"`
	URL              string `json:"url"`
	SecureURL        string `json:"secure_url"`
	Width            int    `json:"width"`
	Height           int    `json:"height"`
	Bytes            int64  `json:"bytes"`
	Format           string `json:"format"`
}
