package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/repository"
	"go.uber.org/zap"
)

type preferenceService struct {
	prefRepo repository.PreferenceRepository
	logger   *zap.Logger
}

// NewPreferenceService constructs a PreferenceService.
func NewPreferenceService(prefRepo repository.PreferenceRepository, logger *zap.Logger) PreferenceService {
	return &preferenceService{prefRepo: prefRepo, logger: logger}
}

func (s *preferenceService) GetPreferences(ctx context.Context, userID uuid.UUID) (*dto.GetPreferencesResponse, error) {
	p, err := s.prefRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get preferences: %w", err)
	}
	return &dto.GetPreferencesResponse{
		UserID:      userID.String(),
		Preferences: buildPreferencesDetail(p),
	}, nil
}

func (s *preferenceService) UpdatePreferences(
	ctx context.Context,
	userID uuid.UUID,
	req *dto.UpdatePreferencesRequest,
) (*dto.UpdatePreferencesResponse, error) {
	p, err := s.prefRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get preferences for update: %w", err)
	}

	applyChannelPref := func(existing domain.JSONB, patch *dto.ChannelPreference) domain.JSONB {
		if patch == nil {
			return existing
		}
		m := jsonbToMap(existing)
		if patch.InApp != nil {
			m["in_app"] = *patch.InApp
		}
		if patch.Email != nil {
			m["email"] = *patch.Email
		}
		if patch.Push != nil {
			m["push"] = *patch.Push
		}
		if patch.SMS != nil {
			m["sms"] = *patch.SMS
		}
		return mapToJSONB(m)
	}

	p.OrderUpdates = applyChannelPref(p.OrderUpdates, req.OrderUpdates)
	p.PaymentUpdates = applyChannelPref(p.PaymentUpdates, req.PaymentUpdates)
	p.ShippingUpdates = applyChannelPref(p.ShippingUpdates, req.ShippingUpdates)
	p.Promotions = applyChannelPref(p.Promotions, req.Promotions)
	p.Reviews = applyChannelPref(p.Reviews, req.Reviews)
	p.System = applyChannelPref(p.System, req.System)
	p.Account = applyChannelPref(p.Account, req.Account)
	p.Vendor = applyChannelPref(p.Vendor, req.Vendor)

	if req.QuietHours != nil {
		qh := req.QuietHours
		if qh.Enabled != nil {
			p.QuietHoursEnabled = *qh.Enabled
		}
		if qh.Start != nil {
			p.QuietHoursStart = qh.Start
		}
		if qh.End != nil {
			p.QuietHoursEnd = qh.End
		}
		if qh.Timezone != nil {
			p.QuietHoursTimezone = *qh.Timezone
		}
	}

	if err := s.prefRepo.Upsert(ctx, p); err != nil {
		return nil, fmt.Errorf("upsert preferences: %w", err)
	}

	// Re-fetch to get accurate updated_at.
	updated, err := s.prefRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("re-fetch preferences: %w", err)
	}

	qhResp := dto.QuietHoursResponse{
		Enabled:  updated.QuietHoursEnabled,
		Timezone: updated.QuietHoursTimezone,
	}
	if updated.QuietHoursStart != nil {
		qhResp.Start = *updated.QuietHoursStart
	}
	if updated.QuietHoursEnd != nil {
		qhResp.End = *updated.QuietHoursEnd
	}

	return &dto.UpdatePreferencesResponse{
		UserID:     userID.String(),
		QuietHours: qhResp,
		UpdatedAt:  updated.UpdatedAt,
	}, nil
}

// buildPreferencesDetail converts a domain.NotificationPreference into the DTO detail struct.
func buildPreferencesDetail(p *domain.NotificationPreference) dto.PreferencesDetail {
	qhResp := dto.QuietHoursResponse{
		Enabled:  p.QuietHoursEnabled,
		Timezone: p.QuietHoursTimezone,
	}
	if p.QuietHoursStart != nil {
		qhResp.Start = *p.QuietHoursStart
	}
	if p.QuietHoursEnd != nil {
		qhResp.End = *p.QuietHoursEnd
	}
	return dto.PreferencesDetail{
		OrderUpdates:    jsonbToMap(p.OrderUpdates),
		PaymentUpdates:  jsonbToMap(p.PaymentUpdates),
		ShippingUpdates: jsonbToMap(p.ShippingUpdates),
		Promotions:      jsonbToMap(p.Promotions),
		Reviews:         jsonbToMap(p.Reviews),
		System:          jsonbToMap(p.System),
		Account:         jsonbToMap(p.Account),
		Vendor:          jsonbToMap(p.Vendor),
		QuietHours:      qhResp,
	}
}

// jsonbToMap deserialises a JSONB value into map[string]bool.
func jsonbToMap(j domain.JSONB) map[string]bool {
	m := map[string]bool{}
	if len(j) == 0 {
		return m
	}
	raw := map[string]interface{}{}
	if err := json.Unmarshal([]byte(j), &raw); err != nil {
		return m
	}
	for k, v := range raw {
		if b, ok := v.(bool); ok {
			m[k] = b
		}
	}
	return m
}

// mapToJSONB serialises a map[string]bool into a JSONB value.
func mapToJSONB(m map[string]bool) domain.JSONB {
	b, _ := json.Marshal(m)
	return domain.JSONB(b)
}
