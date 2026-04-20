package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/repository"
	"go.uber.org/zap"
)

type templateService struct {
	tmplRepo repository.TemplateRepository
	logger   *zap.Logger
}

// NewTemplateService constructs a TemplateService.
func NewTemplateService(tmplRepo repository.TemplateRepository, logger *zap.Logger) TemplateService {
	return &templateService{tmplRepo: tmplRepo, logger: logger}
}

func (s *templateService) List(ctx context.Context, req dto.ListTemplatesRequest) (*dto.ListTemplatesResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 20
	}

	filter := repository.TemplateFilter{
		Category: req.Type,
	}

	templates, total, err := s.tmplRepo.List(ctx, filter, page, limit)
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}

	items := make([]dto.TemplateItem, 0, len(templates))
	for _, t := range templates {
		vars := variablesFromJSON(t.Variables)
		items = append(items, dto.TemplateItem{
			TemplateID: t.ID.String(),
			Name:       t.Name,
			Type:       string(t.Category),
			Channel:    "in_app",
			IsActive:   t.IsActive,
			Variables:  vars,
			UpdatedAt:  t.UpdatedAt,
		})
	}

	totalPages := 1
	if limit > 0 && total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	return &dto.ListTemplatesResponse{
		Templates: items,
		Pagination: dto.Pagination{
			Page:        page,
			Limit:       limit,
			TotalItems:  total,
			TotalPages:  totalPages,
			HasNextPage: page < totalPages,
		},
	}, nil
}

func (s *templateService) CreateOrUpdate(ctx context.Context, req *dto.UpsertTemplateRequest) (*dto.UpsertTemplateResponse, error) {
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	// Build variables JSON from []string.
	varsJSON, err := json.Marshal(req.Variables)
	if err != nil {
		return nil, fmt.Errorf("marshal variables: %w", err)
	}

	body := req.Body
	t := &domain.NotificationTemplate{
		Code:          req.Type + "_" + req.Name,
		Name:          req.Name,
		Category:      domain.NotificationCategory(req.Type),
		TitleTemplate: req.Name,
		BodyTemplate:  body,
		IsActive:      isActive,
		Variables:     domain.JSON(varsJSON),
	}
	if req.Subject != nil {
		t.EmailSubject = req.Subject
	}

	if err := s.tmplRepo.Upsert(ctx, t); err != nil {
		return nil, fmt.Errorf("upsert template: %w", err)
	}

	return &dto.UpsertTemplateResponse{
		TemplateID: t.ID.String(),
		Name:       t.Name,
		Type:       string(t.Category),
		Channel:    req.Channel,
		Subject:    t.EmailSubject,
		IsActive:   t.IsActive,
		CreatedAt:  t.CreatedAt,
	}, nil
}

// variablesFromJSON converts a domain.JSON (which is a []string in the DB) into []string.
func variablesFromJSON(j domain.JSON) []string {
	if len(j) == 0 {
		return []string{}
	}
	var vars []string
	if err := json.Unmarshal([]byte(j), &vars); err != nil {
		return []string{}
	}
	return vars
}
