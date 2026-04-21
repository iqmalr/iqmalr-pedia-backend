package dto

import "time"

// DeviceInfoRequest holds device metadata from the client.
type DeviceInfoRequest struct {
	Model     string `json:"model,omitempty"`
	OSVersion string `json:"osVersion,omitempty"`
	AppVersion string `json:"appVersion,omitempty"`
}

// RegisterDeviceRequest is the body for POST /devices/register.
type RegisterDeviceRequest struct {
	Token      string            `json:"token"      binding:"required"`
	Platform   string            `json:"platform"   binding:"required,oneof=ANDROID IOS WEB android ios web"`
	DeviceID   string            `json:"deviceId"   binding:"omitempty"`
	DeviceInfo DeviceInfoRequest `json:"deviceInfo" binding:"omitempty"`
}

// RegisterDeviceResponse is returned by POST /devices/register.
type RegisterDeviceResponse struct {
	DeviceID       string    `json:"deviceId"`
	Platform       string    `json:"platform"`
	Registered     bool      `json:"registered"`
	RegisteredAt   time.Time `json:"registeredAt"`
}

// DeviceIDUri holds the {deviceId} path parameter.
type DeviceIDUri struct {
	DeviceID string `uri:"deviceId" binding:"required"`
}

// UnregisterDeviceResponse is returned by DELETE /devices/{deviceId}.
type UnregisterDeviceResponse struct {
	DeviceID     string `json:"deviceId"`
	Unregistered bool   `json:"unregistered"`
}
