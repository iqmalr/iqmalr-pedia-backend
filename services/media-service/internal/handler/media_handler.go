package handler

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// MediaHandler handles all media-related HTTP requests.
type MediaHandler struct {
	svc service.MediaService
	log *zap.Logger
}

// NewMediaHandler constructs a MediaHandler.
func NewMediaHandler(svc service.MediaService, log *zap.Logger) *MediaHandler {
	return &MediaHandler{svc: svc, log: log}
}

// Upload handles POST /api/v1/media/upload and POST /internal/media/upload.
func (h *MediaHandler) Upload(c *gin.Context) {
	var req dto.UploadRequest
	if err := c.ShouldBind(&req); err != nil {
		h.log.Warn("upload: bind error", zap.Error(err))
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "MEDIA_001", "file not provided")
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "MEDIA_004", "failed to read file")
		return
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, 10*1024*1024+1))
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "MEDIA_004", "failed to read file data")
		return
	}

	media, err := h.svc.Upload(c.Request.Context(), data, fileHeader.Filename, req)
	if err != nil {
		h.log.Error("upload failed", zap.Error(err))
		switch {
		case isValidationError(err):
			ErrorResponse(c, http.StatusBadRequest, "MEDIA_002", err.Error())
		default:
			ErrorResponse(c, http.StatusInternalServerError, "MEDIA_004", "upload failed")
		}
		return
	}

	SuccessResponse(c, http.StatusCreated, "Media uploaded successfully", toMediaResponse(media))
}

// UploadVideo handles POST /api/v1/media/video/upload and POST /internal/media/video/upload.
func (h *MediaHandler) UploadVideo(c *gin.Context) {
	var req dto.UploadRequest
	if err := c.ShouldBind(&req); err != nil {
		h.log.Warn("video upload: bind error", zap.Error(err))
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "MEDIA_001", "file not provided")
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "MEDIA_004", "failed to read file")
		return
	}
	defer f.Close()

	// Limit read to 100 MB + 1 byte so the service validator catches over-limit files cleanly.
	data, err := io.ReadAll(io.LimitReader(f, 100*1024*1024+1))
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "MEDIA_004", "failed to read file data")
		return
	}

	media, err := h.svc.UploadVideo(c.Request.Context(), data, fileHeader.Filename, req)
	if err != nil {
		h.log.Error("video upload failed", zap.Error(err))
		switch {
		case isValidationError(err):
			ErrorResponse(c, http.StatusBadRequest, "MEDIA_002", err.Error())
		default:
			ErrorResponse(c, http.StatusInternalServerError, "MEDIA_004", "upload failed")
		}
		return
	}

	SuccessResponse(c, http.StatusCreated, "Video uploaded successfully", toMediaResponse(media))
}

// GetUploadSignature handles GET /api/v1/media/upload-signature.
func (h *MediaHandler) GetUploadSignature(c *gin.Context) {
	var req dto.SignatureRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	sig, err := h.svc.GenerateUploadSignature(c.Request.Context(), req)
	if err != nil {
		h.log.Error("generate signature failed", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "MEDIA_004", "failed to generate signature")
		return
	}

	SuccessResponse(c, http.StatusOK, "Upload signature generated", sig)
}

// GetMedia handles GET /api/v1/media/:id and GET /internal/media/:id.
func (h *MediaHandler) GetMedia(c *gin.Context) {
	id, err := parseUUID(c, "id")
	if err != nil {
		return
	}

	media, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ErrorResponse(c, http.StatusNotFound, "MEDIA_005", "media not found")
			return
		}
		h.log.Error("get media failed", zap.String("id", id.String()), zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve media")
		return
	}

	SuccessResponse(c, http.StatusOK, "Media retrieved", toMediaResponse(media))
}

// ListMedia handles GET /api/v1/media.
func (h *MediaHandler) ListMedia(c *gin.Context) {
	var req dto.ListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	params := repository.ListParams{
		Folder:       req.Folder,
		Tags:         req.Tags,
		OwnerID:      req.OwnerID,
		ResourceType: req.ResourceType,
		StartDate:    req.StartDate,
		EndDate:      req.EndDate,
		Sort:         req.Sort,
		Page:         req.Page,
		Limit:        req.Limit,
	}

	files, total, summary, err := h.svc.List(c.Request.Context(), params)
	if err != nil {
		h.log.Error("list media failed", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list media")
		return
	}

	page := params.Page
	if page <= 0 {
		page = 1
	}
	limit := params.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	resp := make([]dto.MediaResponse, 0, len(files))
	for _, m := range files {
		resp = append(resp, toMediaResponse(m))
	}

	SuccessResponse(c, http.StatusOK, "Media listed", dto.ListResponse{
		Media: resp,
		Pagination: dto.PaginationMeta{
			Page:        page,
			Limit:       limit,
			TotalItems:  total,
			TotalPages:  totalPages,
			HasNextPage: page < totalPages,
		},
		Summary: summary,
	})
}

// UpdateMedia handles PUT /api/v1/media/:id.
func (h *MediaHandler) UpdateMedia(c *gin.Context) {
	id, err := parseUUID(c, "id")
	if err != nil {
		return
	}

	var req dto.UpdateMetadataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	media, err := h.svc.UpdateMetadata(c.Request.Context(), id, req)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ErrorResponse(c, http.StatusNotFound, "MEDIA_005", "media not found")
			return
		}
		h.log.Error("update media failed", zap.String("id", id.String()), zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update media")
		return
	}

	SuccessResponse(c, http.StatusOK, "Media updated", dto.UpdatedMetaResponse{
		MediaID:   media.ID.String(),
		PublicID:  media.PublicID,
		Tags:      jsonRaw(media.Tags),
		Context:   jsonRaw(media.Context),
		Access:    media.Access,
		UpdatedAt: media.UpdatedAt,
	})
}

// DeleteMedia handles DELETE /api/v1/media/:id and DELETE /internal/media/:id.
func (h *MediaHandler) DeleteMedia(c *gin.Context) {
	id, err := parseUUID(c, "id")
	if err != nil {
		return
	}

	media, err := h.svc.Delete(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ErrorResponse(c, http.StatusNotFound, "MEDIA_005", "media not found")
			return
		}
		h.log.Error("delete media failed", zap.String("id", id.String()), zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete media")
		return
	}

	SuccessResponse(c, http.StatusOK, "Media deleted", dto.DeletedResponse{
		MediaID:   media.ID.String(),
		PublicID:  media.PublicID,
		Deleted:   true,
		DeletedAt: time.Now().UTC(),
	})
}

// DeleteBatch handles POST /api/v1/media/delete-batch.
func (h *MediaHandler) DeleteBatch(c *gin.Context) {
	var req dto.DeleteBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	deleted, failed := h.svc.DeleteBatch(c.Request.Context(), req.MediaIDs)

	if deleted == nil {
		deleted = []dto.DeletedItem{}
	}
	if failed == nil {
		failed = []dto.FailedItem{}
	}

	SuccessResponse(c, http.StatusOK, "Batch delete completed", dto.BatchDeleteResult{
		Deleted:      deleted,
		Failed:       failed,
		DeletedCount: len(deleted),
		FailedCount:  len(failed),
		DeletedAt:    time.Now().UTC(),
	})
}

// UploadBatch handles POST /api/v1/media/upload-batch.
// It accepts a multipart form with one or more "files" fields and loops each
// through the single-upload pipeline, collecting results.
func (h *MediaHandler) UploadBatch(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "multipart form required")
		return
	}

	fileHeaders := form.File["files"]
	if len(fileHeaders) == 0 {
		ErrorResponse(c, http.StatusBadRequest, "MEDIA_001", "no files provided")
		return
	}

	var req dto.UploadRequest
	// Bind the metadata fields that share names with single upload.
	_ = c.ShouldBind(&req)

	files := make([]service.BatchFile, 0, len(fileHeaders))
	for _, fh := range fileHeaders {
		f, err := fh.Open()
		if err != nil {
			h.log.Warn("batch upload: cannot open file", zap.String("filename", fh.Filename), zap.Error(err))
			continue
		}
		data, err := io.ReadAll(io.LimitReader(f, 10*1024*1024+1))
		f.Close()
		if err != nil {
			h.log.Warn("batch upload: cannot read file", zap.String("filename", fh.Filename), zap.Error(err))
			continue
		}
		files = append(files, service.BatchFile{Data: data, Filename: fh.Filename})
	}

	if len(files) == 0 {
		ErrorResponse(c, http.StatusBadRequest, "MEDIA_001", "no readable files in request")
		return
	}

	result := h.svc.UploadBatch(c.Request.Context(), files, req)
	SuccessResponse(c, http.StatusCreated, "Batch upload completed", result)
}

// Transform handles POST /api/v1/media/:id/transform.
func (h *MediaHandler) Transform(c *gin.Context) {
	id, err := parseUUID(c, "id")
	if err != nil {
		return
	}

	var req dto.TransformRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	resp, err := h.svc.TransformURL(c.Request.Context(), id, req)
	if err != nil {
		if isNotFoundError(err) {
			ErrorResponse(c, http.StatusNotFound, "MEDIA_005", "media not found")
			return
		}
		h.log.Error("transform failed", zap.String("id", id.String()), zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "MEDIA_007", "failed to generate transform URL")
		return
	}

	SuccessResponse(c, http.StatusOK, "Transform URL generated", resp)
}

// Search handles POST /api/v1/media/search.
func (h *MediaHandler) Search(c *gin.Context) {
	var req dto.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	resp, err := h.svc.Search(c.Request.Context(), req)
	if err != nil {
		h.log.Error("media search failed", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "search failed")
		return
	}

	SuccessResponse(c, http.StatusOK, "Search completed", resp)
}

// OptimizedURLs handles POST /api/v1/media/optimized-urls.
func (h *MediaHandler) OptimizedURLs(c *gin.Context) {
	var req dto.OptimizedURLsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	resp, err := h.svc.OptimizedURLs(c.Request.Context(), req)
	if err != nil {
		h.log.Error("optimized-urls failed", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to generate optimized URLs")
		return
	}

	SuccessResponse(c, http.StatusOK, "Optimized URLs generated", resp)
}

// VideoThumbnail handles POST /api/v1/media/video/:id/thumbnail.
func (h *MediaHandler) VideoThumbnail(c *gin.Context) {
	id, err := parseUUID(c, "id")
	if err != nil {
		return
	}

	var req dto.VideoThumbnailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	resp, err := h.svc.VideoThumbnail(c.Request.Context(), id, req)
	if err != nil {
		if isNotFoundError(err) {
			ErrorResponse(c, http.StatusNotFound, "MEDIA_005", "media not found")
			return
		}
		h.log.Error("video thumbnail failed", zap.String("id", id.String()), zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "MEDIA_015", "video processing failed")
		return
	}

	SuccessResponse(c, http.StatusOK, "Thumbnail URL generated", resp)
}

// Statistics handles GET /api/v1/media/statistics.
func (h *MediaHandler) Statistics(c *gin.Context) {
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	resp, err := h.svc.Statistics(c.Request.Context(), startDate, endDate)
	if err != nil {
		h.log.Error("statistics failed", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve statistics")
		return
	}

	SuccessResponse(c, http.StatusOK, "Statistics retrieved", resp)
}

// CloudinaryWebhook handles POST /media/webhook/cloudinary.
// No JWT is required — Cloudinary sends this server-to-server.
func (h *MediaHandler) CloudinaryWebhook(c *gin.Context) {
	var payload dto.CloudinaryWebhookPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	if err := h.svc.ProcessWebhook(c.Request.Context(), payload); err != nil {
		h.log.Error("webhook processing failed", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "webhook processing failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Webhook processed"})
}

// --- helpers ---

func parseUUID(c *gin.Context, param string) (uuid.UUID, error) {
	raw := c.Param(param)
	id, err := uuid.Parse(raw)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_ID", "invalid media ID")
		return uuid.Nil, err
	}
	return id, nil
}

func isValidationError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "MB limit") || strings.Contains(msg, "unsupported format")
}

func isNotFoundError(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

func jsonRaw(raw interface{ MarshalJSON() ([]byte, error) }) interface{} {
	b, err := raw.MarshalJSON()
	if err != nil {
		return nil
	}
	var v interface{}
	_ = json.Unmarshal(b, &v)
	return v
}
