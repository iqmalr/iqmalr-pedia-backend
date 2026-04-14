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
	GetByID(ctx context.Context, id uuid.UUID) (*domain.MediaFile, error)
	List(ctx context.Context, params repository.ListParams) ([]*domain.MediaFile, int64, dto.ListSummary, error)
	Delete(ctx context.Context, id uuid.UUID) (*domain.MediaFile, error)
	DeleteBatch(ctx context.Context, ids []string) ([]dto.DeletedItem, []dto.FailedItem)
	GenerateUploadSignature(ctx context.Context, req dto.SignatureRequest) (*dto.SignatureResponse, error)
	UpdateMetadata(ctx context.Context, id uuid.UUID, req dto.UpdateMetadataRequest) (*domain.MediaFile, error)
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
