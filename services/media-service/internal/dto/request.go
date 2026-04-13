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
