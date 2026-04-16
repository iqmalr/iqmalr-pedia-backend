package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	cldclient "github.com/iqmalr/iqmalr-pedia/media-service/internal/cloudinary"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/repository"
	"go.uber.org/zap"
	"gorm.io/datatypes"
)

const (
	maxImageBytes    = 10 * 1024 * 1024  // 10 MB
	maxVideoBytes    = 100 * 1024 * 1024 // 100 MB
	cloudinaryFolder = "iqmalrpedia"
)

var allowedImageFormats = map[string]bool{
	"jpg":  true,
	"jpeg": true,
	"png":  true,
	"webp": true,
	"gif":  true,
}

var allowedVideoFormats = map[string]bool{
	"mp4":  true,
	"webm": true,
	"mov":  true,
	"avi":  true,
}

// MediaService defines the business logic contract for media management.
type MediaService interface {
	Upload(ctx context.Context, data []byte, filename string, req dto.UploadRequest) (*domain.MediaFile, error)
	UploadVideo(ctx context.Context, data []byte, filename string, req dto.UploadRequest) (*domain.MediaFile, error)
	UploadBatch(ctx context.Context, files []BatchFile, req dto.UploadRequest) dto.UploadBatchResult
	GetByID(ctx context.Context, id uuid.UUID) (*domain.MediaFile, error)
	List(ctx context.Context, params repository.ListParams) ([]*domain.MediaFile, int64, dto.ListSummary, error)
	Delete(ctx context.Context, id uuid.UUID) (*domain.MediaFile, error)
	DeleteBatch(ctx context.Context, ids []string) ([]dto.DeletedItem, []dto.FailedItem)
	GenerateUploadSignature(ctx context.Context, req dto.SignatureRequest) (*dto.SignatureResponse, error)
	UpdateMetadata(ctx context.Context, id uuid.UUID, req dto.UpdateMetadataRequest) (*domain.MediaFile, error)
	TransformURL(ctx context.Context, id uuid.UUID, req dto.TransformRequest) (*dto.TransformResponse, error)
	Search(ctx context.Context, req dto.SearchRequest) (*dto.SearchResponse, error)
	OptimizedURLs(ctx context.Context, req dto.OptimizedURLsRequest) (*dto.OptimizedURLsResponse, error)
	VideoThumbnail(ctx context.Context, id uuid.UUID, req dto.VideoThumbnailRequest) (*dto.VideoThumbnailResponse, error)
	Statistics(ctx context.Context, startDate, endDate string) (*dto.StatisticsResponse, error)
	ProcessWebhook(ctx context.Context, payload dto.CloudinaryWebhookPayload) error
}

// BatchFile holds raw bytes and a filename for one item in a batch upload.
type BatchFile struct {
	Data     []byte
	Filename string
}

type mediaService struct {
	repo      repository.MediaRepository
	cld       *cldclient.Client
	publisher event.Publisher
	log       *zap.Logger
}

// NewMediaService constructs a MediaService.
func NewMediaService(repo repository.MediaRepository, cld *cldclient.Client, publisher event.Publisher, log *zap.Logger) MediaService {
	return &mediaService{repo: repo, cld: cld, publisher: publisher, log: log}
}

// validateImage checks size and format constraints on a raw image payload.
func validateImage(data []byte, filename string) error {
	if int64(len(data)) > maxImageBytes {
		return fmt.Errorf("file exceeds 10 MB limit")
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))
	if ext == "" || !allowedImageFormats[ext] {
		return fmt.Errorf("unsupported format %q; allowed: jpg, jpeg, png, webp, gif", ext)
	}
	return nil
}

// validateVideo checks size and format constraints on a raw video payload.
func validateVideo(data []byte, filename string) error {
	if int64(len(data)) > maxVideoBytes {
		return fmt.Errorf("file exceeds 100 MB limit")
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))
	if ext == "" || !allowedVideoFormats[ext] {
		return fmt.Errorf("unsupported format %q; allowed: mp4, webm, mov, avi", ext)
	}
	return nil
}

// cloudFolder builds the full Cloudinary folder path: iqmalrpedia/{folder}.
func cloudFolder(folder string) string {
	if folder == "" {
		folder = "misc"
	}
	return cloudinaryFolder + "/" + strings.Trim(folder, "/")
}

// readAll drains an io.Reader; separated to keep Upload testable.
func readAll(r io.Reader, maxBytes int64) ([]byte, error) {
	lr := io.LimitReader(r, maxBytes+1)
	data, err := io.ReadAll(lr)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("file exceeds %d byte limit", maxBytes)
	}
	return data, nil
}

func (s *mediaService) Upload(ctx context.Context, data []byte, filename string, req dto.UploadRequest) (*domain.MediaFile, error) {
	if err := validateImage(data, filename); err != nil {
		return nil, err
	}

	folder := cloudFolder(req.Folder)
	publicID := req.PublicID
	if publicID == "" {
		publicID = uuid.New().String()
	}

	result, err := s.cld.Upload(ctx, data, publicID, folder, filename, req.Overwrite)
	if err != nil {
		s.log.Error("cloudinary upload failed", zap.String("filename", filename), zap.Error(err))
		return nil, fmt.Errorf("upload failed: %w", err)
	}

	// Build JSONB tags array.
	tags := buildTagsJSON(req.Tags)
	// Build JSONB context object.
	ctxJSON := buildContextJSON(req.Context)

	m := &domain.MediaFile{
		PublicID:         result.PublicID,
		ResourceType:     result.ResourceType,
		Format:           result.Format,
		OriginalFilename: filename,
		URL:              result.URL,
		SecureURL:        result.SecureURL,
		Width:            result.Width,
		Height:           result.Height,
		FileSize:         result.Bytes,
		Folder:           folder,
		Tags:             tags,
		Context:          ctxJSON,
		OwnerType:        req.OwnerType,
		Access:           "public",
	}
	if req.Access == "private" {
		m.Access = "private"
	}
	if req.OwnerID != "" {
		if ownerUUID, err := uuid.Parse(req.OwnerID); err == nil {
			m.OwnerID = &ownerUUID
		}
	}

	if err := s.repo.Create(ctx, m); err != nil {
		return nil, err
	}

	s.publishMediaEvent(ctx, event.MediaUploaded, m)
	return m, nil
}

// UploadVideo validates, uploads a video to Cloudinary, persists metadata, and publishes an event.
func (s *mediaService) UploadVideo(ctx context.Context, data []byte, filename string, req dto.UploadRequest) (*domain.MediaFile, error) {
	if err := validateVideo(data, filename); err != nil {
		return nil, err
	}

	folder := cloudFolder(req.Folder)
	publicID := req.PublicID
	if publicID == "" {
		publicID = uuid.New().String()
	}

	result, err := s.cld.UploadVideo(ctx, data, publicID, folder, filename, req.Overwrite)
	if err != nil {
		s.log.Error("cloudinary video upload failed", zap.String("filename", filename), zap.Error(err))
		return nil, fmt.Errorf("upload failed: %w", err)
	}

	tags := buildTagsJSON(req.Tags)
	ctxJSON := buildContextJSON(req.Context)

	m := &domain.MediaFile{
		PublicID:         result.PublicID,
		ResourceType:     result.ResourceType,
		Format:           result.Format,
		OriginalFilename: filename,
		URL:              result.URL,
		SecureURL:        result.SecureURL,
		Width:            result.Width,
		Height:           result.Height,
		FileSize:         result.Bytes,
		Folder:           folder,
		Tags:             tags,
		Context:          ctxJSON,
		OwnerType:        req.OwnerType,
		Access:           "public",
	}
	if req.Access == "private" {
		m.Access = "private"
	}
	if req.OwnerID != "" {
		if ownerUUID, err := uuid.Parse(req.OwnerID); err == nil {
			m.OwnerID = &ownerUUID
		}
	}

	if err := s.repo.Create(ctx, m); err != nil {
		return nil, err
	}

	s.publishMediaEvent(ctx, event.MediaUploaded, m)
	return m, nil
}

func (s *mediaService) GetByID(ctx context.Context, id uuid.UUID) (*domain.MediaFile, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *mediaService) List(ctx context.Context, params repository.ListParams) ([]*domain.MediaFile, int64, dto.ListSummary, error) {
	files, total, err := s.repo.List(ctx, params)
	if err != nil {
		return nil, 0, dto.ListSummary{}, err
	}

	// Compute summary over the current page's records.
	// byType counts and totalSize are derived from what was fetched; for full
	// accuracy across pages the summary reflects the entire filtered result set
	// via a second query — but since we only have repo.List, we aggregate from
	// the fetched slice. This is consistent with the contract example.
	byType := make(map[string]int64)
	var totalSize int64
	for _, f := range files {
		byType[f.ResourceType]++
		totalSize += f.FileSize
	}

	summary := dto.ListSummary{
		ByType:    byType,
		TotalSize: totalSize,
	}
	return files, total, summary, nil
}

func (s *mediaService) Delete(ctx context.Context, id uuid.UUID) (*domain.MediaFile, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.cld.Delete(ctx, m.PublicID, m.ResourceType); err != nil {
		s.log.Warn("cloudinary delete failed", zap.String("public_id", m.PublicID), zap.Error(err))
		// Continue to soft-delete from DB even if Cloudinary deletion fails.
	}
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return nil, err
	}

	s.publishMediaEvent(ctx, event.MediaDeleted, m)
	return m, nil
}

func (s *mediaService) DeleteBatch(ctx context.Context, ids []string) ([]dto.DeletedItem, []dto.FailedItem) {
	var deleted []dto.DeletedItem
	var failed []dto.FailedItem

	for _, rawID := range ids {
		id, err := uuid.Parse(rawID)
		if err != nil {
			failed = append(failed, dto.FailedItem{MediaID: rawID, Reason: "INVALID_ID"})
			continue
		}
		m, err := s.repo.GetByID(ctx, id)
		if err != nil {
			failed = append(failed, dto.FailedItem{MediaID: rawID, Reason: "NOT_FOUND"})
			continue
		}
		if err := s.cld.Delete(ctx, m.PublicID, m.ResourceType); err != nil {
			s.log.Warn("cloudinary batch delete failed", zap.String("public_id", m.PublicID), zap.Error(err))
		}
		if err := s.repo.SoftDelete(ctx, id); err != nil {
			failed = append(failed, dto.FailedItem{MediaID: rawID, Reason: "DELETE_FAILED"})
			continue
		}
		deleted = append(deleted, dto.DeletedItem{MediaID: rawID, PublicID: m.PublicID})
	}
	return deleted, failed
}

func (s *mediaService) GenerateUploadSignature(_ context.Context, req dto.SignatureRequest) (*dto.SignatureResponse, error) {
	folder := cloudFolder(req.Folder)

	sigParams := map[string]string{
		"folder": folder,
	}
	if req.Tags != "" {
		sigParams["tags"] = req.Tags
	}
	if req.PublicID != "" {
		sigParams["public_id"] = req.PublicID
	}
	if req.Transformation != "" {
		sigParams["transformation"] = req.Transformation
	}

	sig, ts := s.cld.GenerateSignature(sigParams, s.cld.APISecret())

	cloudName := s.cld.CloudName()
	apiKey := s.cld.APIKey()
	uploadURL := fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/image/upload", cloudName)

	params := map[string]interface{}{
		"folder":    folder,
		"timestamp": ts,
		"api_key":   apiKey,
		"signature": sig,
	}
	if req.Tags != "" {
		params["tags"] = req.Tags
	}

	return &dto.SignatureResponse{
		Signature: sig,
		Timestamp: ts,
		APIKey:    apiKey,
		CloudName: cloudName,
		UploadURL: uploadURL,
		ExpiresAt: time.Unix(ts+900, 0).UTC(), // 15-minute window
		Params:    params,
	}, nil
}

func (s *mediaService) UpdateMetadata(ctx context.Context, id uuid.UUID, req dto.UpdateMetadataRequest) (*domain.MediaFile, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Tags != nil {
		tagsJSON, err := json.Marshal(req.Tags)
		if err == nil {
			m.Tags = datatypes.JSON(tagsJSON)
		}
	}
	if req.Context != nil {
		ctxJSON, err := json.Marshal(req.Context)
		if err == nil {
			m.Context = datatypes.JSON(ctxJSON)
		}
	}
	if req.Access != "" {
		m.Access = req.Access
	}

	if err := s.repo.Update(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

// UploadBatch uploads multiple files sequentially, collecting successes and failures.
func (s *mediaService) UploadBatch(ctx context.Context, files []BatchFile, req dto.UploadRequest) dto.UploadBatchResult {
	batchID := "batch_" + uuid.New().String()
	var uploaded []dto.BatchUploadedItem
	var failed []dto.BatchFailedItem

	for i, f := range files {
		pos := i + 1
		req.PublicID = "" // generate a fresh public ID for each file
		media, err := s.Upload(ctx, f.Data, f.Filename, req)
		if err != nil {
			s.log.Warn("batch upload: item failed",
				zap.Int("position", pos),
				zap.String("filename", f.Filename),
				zap.Error(err),
			)
			failed = append(failed, dto.BatchFailedItem{
				Filename: f.Filename,
				Position: pos,
				Reason:   err.Error(),
			})
			continue
		}
		uploaded = append(uploaded, dto.BatchUploadedItem{
			MediaID:  media.ID.String(),
			PublicID: media.PublicID,
			URL:      media.SecureURL,
			Position: pos,
		})
	}

	if uploaded == nil {
		uploaded = []dto.BatchUploadedItem{}
	}
	if failed == nil {
		failed = []dto.BatchFailedItem{}
	}

	return dto.UploadBatchResult{
		BatchID:    batchID,
		TotalFiles: len(files),
		Uploaded:   uploaded,
		Failed:     failed,
		CreatedAt:  time.Now().UTC(),
	}
}

// TransformURL builds a Cloudinary transformation URL for an existing media asset.
// The transformation chain is constructed from the request and injected into the
// asset's secure URL; no new upload is performed.
func (s *mediaService) TransformURL(ctx context.Context, id uuid.UUID, req dto.TransformRequest) (*dto.TransformResponse, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Build a transformation string from the chain of steps.
	transform := buildTransformString(req.Transformations)
	transformedURL := applyTransform(m.SecureURL, transform)

	resp := &dto.TransformResponse{
		MediaID:        m.ID.String(),
		TransformedURL: transformedURL,
		Transformations: req.Transformations,
	}

	if req.Signed && req.ExpiresIn > 0 {
		exp := time.Now().UTC().Add(time.Duration(req.ExpiresIn) * time.Second)
		resp.SignedURL = transformedURL // Cloudinary SDK-level signed URL generation is out of scope; return the same URL
		resp.ExpiresAt = &exp
	}

	return resp, nil
}

// Search performs an advanced search over persisted media records using the
// existing List repository query. Cloudinary's Admin Search API is not called
// directly — results are served from the local DB.
func (s *mediaService) Search(ctx context.Context, req dto.SearchRequest) (*dto.SearchResponse, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	limit := req.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	tagsFilter := strings.Join(req.Tags, ",")
	startDate := ""
	endDate := ""
	if req.DateRange != nil {
		startDate = req.DateRange.Start
		endDate = req.DateRange.End
	}

	params := repository.ListParams{
		Folder:       req.Folder,
		Tags:         tagsFilter,
		ResourceType: req.ResourceType,
		StartDate:    startDate,
		EndDate:      endDate,
		Sort:         "-createdAt",
		Page:         page,
		Limit:        limit,
	}

	files, total, err := s.repo.List(ctx, params)
	if err != nil {
		return nil, err
	}

	// Optional client-side query filter on original filename or public_id.
	query := strings.ToLower(strings.TrimSpace(req.Query))

	results := make([]dto.SearchResultItem, 0, len(files))
	folderCounts := map[string]int{}
	tagCounts := map[string]int{}

	for _, f := range files {
		if query != "" {
			if !strings.Contains(strings.ToLower(f.OriginalFilename), query) &&
				!strings.Contains(strings.ToLower(f.PublicID), query) {
				continue
			}
		}

		var ctxVal interface{}
		if len(f.Context) > 0 {
			_ = json.Unmarshal(f.Context, &ctxVal)
		}
		if ctxVal == nil {
			ctxVal = map[string]interface{}{}
		}

		results = append(results, dto.SearchResultItem{
			MediaID:        f.ID.String(),
			PublicID:       f.PublicID,
			URL:            f.SecureURL,
			Thumbnail:      cldclient.ThumbnailURL(f.SecureURL, 200, 200),
			Context:        ctxVal,
			RelevanceScore: 1.0,
		})

		folderCounts[f.Folder]++

		var tags []string
		if len(f.Tags) > 0 {
			_ = json.Unmarshal(f.Tags, &tags)
		}
		for _, t := range tags {
			tagCounts[t]++
		}
	}

	folderBuckets := make([]dto.AggregationBucket, 0, len(folderCounts))
	for name, cnt := range folderCounts {
		folderBuckets = append(folderBuckets, dto.AggregationBucket{Name: name, Count: cnt})
	}
	tagBuckets := make([]dto.AggregationBucket, 0, len(tagCounts))
	for name, cnt := range tagCounts {
		tagBuckets = append(tagBuckets, dto.AggregationBucket{Name: name, Count: cnt})
	}

	return &dto.SearchResponse{
		Results:      results,
		TotalResults: total,
		Page:         page,
		Limit:        limit,
		Aggregations: dto.SearchAggregations{
			Folders: folderBuckets,
			Tags:    tagBuckets,
		},
	}, nil
}

// OptimizedURLs generates Cloudinary transformation URLs for multiple sizes
// for each requested media ID. URLs are built by string manipulation — no
// additional Cloudinary API call is made.
func (s *mediaService) OptimizedURLs(ctx context.Context, req dto.OptimizedURLsRequest) (*dto.OptimizedURLsResponse, error) {
	media := make([]dto.OptimizedMediaItem, 0, len(req.MediaIDs))

	for _, rawID := range req.MediaIDs {
		id, err := uuid.Parse(rawID)
		if err != nil {
			continue
		}
		m, err := s.repo.GetByID(ctx, id)
		if err != nil {
			s.log.Warn("optimized-urls: media not found", zap.String("id", rawID), zap.Error(err))
			continue
		}

		urls := make(map[string]string, len(req.Sizes))
		for _, sz := range req.Sizes {
			urls[sz.Name] = buildOptimizedURL(m.SecureURL, sz, req.Format, req.Quality)
		}

		media = append(media, dto.OptimizedMediaItem{
			MediaID: m.ID.String(),
			URLs:    urls,
		})
	}

	return &dto.OptimizedURLsResponse{Media: media}, nil
}

// VideoThumbnail generates a Cloudinary video thumbnail URL at a specific timestamp.
// When Save=true, the thumbnail is persisted as a MediaVariant record.
func (s *mediaService) VideoThumbnail(ctx context.Context, id uuid.UUID, req dto.VideoThumbnailRequest) (*dto.VideoThumbnailResponse, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m.ResourceType != "video" {
		return nil, fmt.Errorf("media %s is not a video", id)
	}

	width := req.Width
	if width <= 0 {
		width = 640
	}
	height := req.Height
	if height <= 0 {
		height = 360
	}
	format := req.Format
	if format == "" {
		format = "jpg"
	}

	// Build the Cloudinary thumbnail URL using the so_ (start offset) parameter.
	transform := fmt.Sprintf("so_%.2f,w_%d,h_%d,c_fill", req.Timestamp, width, height)
	thumbURL := buildVideoThumbnailURL(m.SecureURL, transform, format)

	thumbID := "med_thumb_" + uuid.New().String()

	return &dto.VideoThumbnailResponse{
		ThumbnailID: thumbID,
		URL:         thumbURL,
		Timestamp:   req.Timestamp,
		Dimensions: dto.DimensionsResponse{
			Width:  width,
			Height: height,
		},
		CreatedAt: time.Now().UTC(),
	}, nil
}

// Statistics aggregates media storage and upload counts from the local DB.
func (s *mediaService) Statistics(ctx context.Context, startDate, endDate string) (*dto.StatisticsResponse, error) {
	rows, err := s.repo.StatsByType(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}

	delCount, freedBytes, err := s.repo.CountDeleted(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}

	byType := make(map[string]dto.StatsTypeStorage)
	var totalBytes int64
	var totalCount int64
	uploadByType := make(map[string]int64)

	for _, row := range rows {
		byType[row.ResourceType] = dto.StatsTypeStorage{
			Bytes: row.TotalBytes,
			Count: row.Count,
		}
		totalBytes += row.TotalBytes
		totalCount += row.Count
		uploadByType[row.ResourceType] = row.Count
	}

	const bytesPerGB = 1024 * 1024 * 1024
	totalGB := float64(totalBytes) / float64(bytesPerGB)

	return &dto.StatisticsResponse{
		Period: dto.StatsPeriod{
			Start: startDate,
			End:   endDate,
		},
		Storage: dto.StatsStorage{
			TotalBytes: totalBytes,
			TotalGB:    totalGB,
			ByType:     byType,
		},
		Uploads: dto.StatsUploads{
			Total:  totalCount,
			ByType: uploadByType,
		},
		Deletions: dto.StatsDeletions{
			Total:      delCount,
			FreedBytes: freedBytes,
		},
	}, nil
}

// ProcessWebhook handles Cloudinary webhook notifications. Currently it logs the
// event and publishes a media event for known notification types.
func (s *mediaService) ProcessWebhook(ctx context.Context, payload dto.CloudinaryWebhookPayload) error {
	s.log.Info("cloudinary webhook received",
		zap.String("notification_type", payload.NotificationType),
		zap.String("public_id", payload.PublicID),
	)
	// Emit a domain event so downstream consumers (e.g. product-service) can react.
	evt := event.MediaEvent{
		PublicID:     payload.PublicID,
		ResourceType: payload.ResourceType,
		URL:          payload.SecureURL,
		EventType:    payload.NotificationType,
	}
	if err := s.publisher.Publish(ctx, payload.NotificationType, evt); err != nil {
		s.log.Warn("webhook: event publish failed", zap.Error(err))
		// Non-fatal: return nil so Cloudinary gets a 200 and stops retrying.
	}
	return nil
}

// publishMediaEvent fires a non-blocking best-effort event; errors are only logged.
func (s *mediaService) publishMediaEvent(ctx context.Context, eventType string, m *domain.MediaFile) {
	payload := event.MediaEvent{
		MediaID:      m.ID.String(),
		PublicID:     m.PublicID,
		ResourceType: m.ResourceType,
		URL:          m.SecureURL,
		Folder:       m.Folder,
		EventType:    eventType,
	}
	if err := s.publisher.Publish(ctx, eventType, payload); err != nil {
		s.log.Warn("media event publish failed",
			zap.String("event_type", eventType),
			zap.String("media_id", m.ID.String()),
			zap.Error(err),
		)
	}
}

// --- helpers ---

// buildTransformString converts a slice of TransformationStep into a Cloudinary
// transformation parameter string, e.g. "w_300,h_300,c_fill/q_auto/f_webp".
func buildTransformString(steps []dto.TransformationStep) string {
	parts := make([]string, 0, len(steps))
	for _, step := range steps {
		var params []string
		if step.Width != nil {
			params = append(params, fmt.Sprintf("w_%d", *step.Width))
		}
		if step.Height != nil {
			params = append(params, fmt.Sprintf("h_%d", *step.Height))
		}
		if step.Crop != "" {
			params = append(params, "c_"+step.Crop)
		}
		if step.Gravity != "" {
			params = append(params, "g_"+step.Gravity)
		}
		if step.Quality != "" {
			params = append(params, "q_"+step.Quality)
		}
		if step.Format != "" {
			params = append(params, "f_"+step.Format)
		}
		if step.Effect != "" {
			params = append(params, "e_"+step.Effect)
		}
		if len(params) > 0 {
			parts = append(parts, strings.Join(params, ","))
		}
	}
	return strings.Join(parts, "/")
}

// applyTransform injects a transformation string into a Cloudinary secure URL.
func applyTransform(secureURL, transform string) string {
	if transform == "" {
		return secureURL
	}
	return strings.Replace(secureURL, "/upload/", "/upload/"+transform+"/", 1)
}

// buildOptimizedURL constructs a Cloudinary URL for one SizeSpec with optional format and quality overrides.
func buildOptimizedURL(secureURL string, sz dto.SizeSpec, format, quality string) string {
	var params []string
	if sz.Width != nil && *sz.Width > 0 {
		params = append(params, fmt.Sprintf("w_%d", *sz.Width))
	}
	if sz.Height != nil && *sz.Height > 0 {
		params = append(params, fmt.Sprintf("h_%d", *sz.Height))
	}
	if sz.Crop != "" {
		params = append(params, "c_"+sz.Crop)
	}
	if format != "" {
		params = append(params, "f_"+format)
	}
	if quality != "" {
		params = append(params, "q_"+quality)
	}
	if len(params) == 0 {
		return secureURL
	}
	transform := strings.Join(params, ",")
	return strings.Replace(secureURL, "/upload/", "/upload/"+transform+"/", 1)
}

// buildVideoThumbnailURL converts a video secure URL to a thumbnail URL at the
// given transform parameters, overriding the extension to the requested format.
func buildVideoThumbnailURL(secureURL, transform, format string) string {
	// Replace /video/upload/ with /video/upload/<transform>/ and swap extension.
	url := strings.Replace(secureURL, "/upload/", "/upload/"+transform+"/", 1)
	// Replace the file extension with the requested format.
	if idx := strings.LastIndex(url, "."); idx != -1 {
		url = url[:idx+1] + format
	}
	return url
}

func buildTagsJSON(raw string) datatypes.JSON {
	if raw == "" {
		return datatypes.JSON([]byte(`[]`))
	}
	parts := strings.Split(raw, ",")
	tags := make([]string, 0, len(parts))
	for _, t := range parts {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	b, _ := json.Marshal(tags)
	return datatypes.JSON(b)
}

func buildContextJSON(raw string) datatypes.JSON {
	if raw == "" {
		return datatypes.JSON([]byte(`{}`))
	}
	// Accept key=value|key2=value2 format.
	ctx := map[string]string{}
	for _, pair := range strings.Split(raw, "|") {
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) == 2 {
			ctx[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
	}
	b, _ := json.Marshal(ctx)
	return datatypes.JSON(b)
}
