package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository"
)

func (s *SearchService) RecordResultClick(ctx context.Context, query, productID string, position int, sessionID string, userID *uuid.UUID) error {
	if s.analytics == nil {
		return nil
	}
	return s.analytics.RecordClick(ctx, query, productID, position, sessionID, userID)
}

func (s *SearchService) AdminAnalytics(ctx context.Context, days int) (*repository.AdminAnalyticsSummary, error) {
	if days <= 0 {
		days = 7
	}
	if days > 366 {
		days = 366
	}
	until := time.Now().UTC()
	since := until.AddDate(0, 0, -days)
	if s.analytics == nil {
		return &repository.AdminAnalyticsSummary{PeriodStart: since, PeriodEnd: until}, nil
	}
	return s.analytics.AdminSummary(ctx, since, until)
}

func (s *SearchService) ListSynonyms(ctx context.Context) ([]repository.SynonymRow, error) {
	if s.config == nil {
		return nil, nil
	}
	return s.config.ListSynonyms(ctx)
}

func (s *SearchService) AddSynonyms(ctx context.Context, terms []string) (*repository.SynonymRow, error) {
	if s.config == nil {
		return nil, fmt.Errorf("search configuration store unavailable")
	}
	return s.config.AddSynonyms(ctx, terms)
}

func (s *SearchService) DeleteSynonym(ctx context.Context, id uuid.UUID) error {
	if s.config == nil {
		return nil
	}
	return s.config.DeleteSynonym(ctx, id)
}

func (s *SearchService) ListStopWords(ctx context.Context) ([]repository.StopWordRow, error) {
	if s.config == nil {
		return nil, nil
	}
	return s.config.ListStopWords(ctx)
}

func (s *SearchService) AddStopWords(ctx context.Context, words []string) (int64, error) {
	if s.config == nil {
		return 0, nil
	}
	return s.config.AddStopWords(ctx, words)
}

func (s *SearchService) DeleteStopWord(ctx context.Context, id uuid.UUID) error {
	if s.config == nil {
		return nil
	}
	return s.config.DeleteStopWord(ctx, id)
}

func (s *SearchService) ListFieldBoosts(ctx context.Context) ([]repository.FieldBoost, error) {
	if s.config == nil {
		return nil, nil
	}
	return s.config.ListBoosts(ctx)
}

func (s *SearchService) UpsertFieldBoosts(ctx context.Context, fields map[string]float64) error {
	if s.config == nil {
		return nil
	}
	for k, w := range fields {
		if err := s.config.UpsertBoost(ctx, k, w); err != nil {
			return err
		}
	}
	return nil
}
