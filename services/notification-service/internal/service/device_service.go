package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/repository"
	"go.uber.org/zap"
)

type deviceService struct {
	deviceRepo repository.DeviceTokenRepository
	logger     *zap.Logger
}

// NewDeviceService constructs a DeviceService.
func NewDeviceService(deviceRepo repository.DeviceTokenRepository, logger *zap.Logger) DeviceService {
	return &deviceService{deviceRepo: deviceRepo, logger: logger}
}

func (s *deviceService) RegisterDevice(
	ctx context.Context,
	userID uuid.UUID,
	req *dto.RegisterDeviceRequest,
) (*dto.RegisterDeviceResponse, error) {
	platform := domain.DevicePlatform(strings.ToLower(req.Platform))

	now := time.Now().UTC()
	dt := &domain.DeviceToken{
		UserID:     userID,
		Token:      req.Token,
		Platform:   platform,
		IsActive:   true,
		LastUsedAt: &now,
	}
	if req.DeviceID != "" {
		dt.DeviceID = &req.DeviceID
	}
	if req.DeviceInfo.Model != "" {
		dt.DeviceModel = &req.DeviceInfo.Model
	}
	if req.DeviceInfo.OSVersion != "" {
		dt.OSVersion = &req.DeviceInfo.OSVersion
	}
	if req.DeviceInfo.AppVersion != "" {
		dt.AppVersion = &req.DeviceInfo.AppVersion
	}

	if err := s.deviceRepo.Upsert(ctx, dt); err != nil {
		return nil, fmt.Errorf("register device: %w", err)
	}

	deviceID := req.DeviceID
	if deviceID == "" {
		deviceID = dt.ID.String()
	}

	return &dto.RegisterDeviceResponse{
		DeviceID:     deviceID,
		Platform:     string(platform),
		Registered:   true,
		RegisteredAt: dt.CreatedAt,
	}, nil
}

func (s *deviceService) UnregisterDevice(
	ctx context.Context,
	userID uuid.UUID,
	deviceID string,
) (*dto.UnregisterDeviceResponse, error) {
	if err := s.deviceRepo.Deactivate(ctx, userID, deviceID); err != nil {
		return nil, fmt.Errorf("unregister device: %w", err)
	}
	return &dto.UnregisterDeviceResponse{
		DeviceID:     deviceID,
		Unregistered: true,
	}, nil
}
