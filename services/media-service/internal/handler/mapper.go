package handler

import (
	"encoding/json"

	cldclient "github.com/iqmalr/iqmalr-pedia/media-service/internal/cloudinary"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/dto"
)

// toMediaResponse maps a domain.MediaFile to the API response DTO.
func toMediaResponse(m *domain.MediaFile) dto.MediaResponse {
	thumbURL := cldclient.ThumbnailURL(m.SecureURL, 200, 200)

	var tags interface{}
	if len(m.Tags) > 0 {
		var t interface{}
		if err := json.Unmarshal(m.Tags, &t); err == nil {
			tags = t
		}
	}
	if tags == nil {
		tags = []interface{}{}
	}

	var ctx interface{}
	if len(m.Context) > 0 {
		var c interface{}
		if err := json.Unmarshal(m.Context, &c); err == nil {
			ctx = c
		}
	}
	if ctx == nil {
		ctx = map[string]interface{}{}
	}

	resp := dto.MediaResponse{
		MediaID:          m.ID.String(),
		PublicID:         m.PublicID,
		ResourceType:     m.ResourceType,
		Format:           m.Format,
		OriginalFilename: m.OriginalFilename,
		URL:              m.URL,
		SecureURL:        m.SecureURL,
		Thumbnail: &dto.ThumbnailResponse{
			URL:    thumbURL,
			Width:  200,
			Height: 200,
		},
		Dimensions: dto.DimensionsResponse{
			Width:  m.Width,
			Height: m.Height,
		},
		FileSize:  m.FileSize,
		Folder:    m.Folder,
		Tags:      tags,
		Context:   ctx,
		OwnerType: m.OwnerType,
		Access:    m.Access,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
	if m.OwnerID != nil {
		resp.OwnerID = m.OwnerID.String()
	}
	return resp
}
