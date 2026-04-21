package dto

import "time"

// ChannelPreference represents per-channel on/off settings for one category.
type ChannelPreference struct {
	InApp *bool `json:"in_app,omitempty"`
	Email *bool `json:"email,omitempty"`
	Push  *bool `json:"push,omitempty"`
	SMS   *bool `json:"sms,omitempty"`
}

// QuietHoursRequest is the quiet-hours sub-object in the update request.
type QuietHoursRequest struct {
	Enabled  *bool   `json:"enabled,omitempty"`
	Start    *string `json:"start,omitempty"`
	End      *string `json:"end,omitempty"`
	Timezone *string `json:"timezone,omitempty"`
}

// UpdatePreferencesRequest is the body for PUT /notifications/preferences.
type UpdatePreferencesRequest struct {
	OrderUpdates    *ChannelPreference `json:"order_updates,omitempty"`
	PaymentUpdates  *ChannelPreference `json:"payment_updates,omitempty"`
	ShippingUpdates *ChannelPreference `json:"shipping_updates,omitempty"`
	Promotions      *ChannelPreference `json:"promotions,omitempty"`
	Reviews         *ChannelPreference `json:"reviews,omitempty"`
	System          *ChannelPreference `json:"system,omitempty"`
	Account         *ChannelPreference `json:"account,omitempty"`
	Vendor          *ChannelPreference `json:"vendor,omitempty"`
	QuietHours      *QuietHoursRequest `json:"quietHours,omitempty"`
}

// QuietHoursResponse is the quiet-hours sub-object in the get/update response.
type QuietHoursResponse struct {
	Enabled  bool   `json:"enabled"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Timezone string `json:"timezone"`
}

// PreferencesDetail is the full preferences object returned in GET/PUT responses.
type PreferencesDetail struct {
	OrderUpdates    map[string]bool    `json:"order_updates"`
	PaymentUpdates  map[string]bool    `json:"payment_updates"`
	ShippingUpdates map[string]bool    `json:"shipping_updates"`
	Promotions      map[string]bool    `json:"promotions"`
	Reviews         map[string]bool    `json:"reviews"`
	System          map[string]bool    `json:"system"`
	Account         map[string]bool    `json:"account"`
	Vendor          map[string]bool    `json:"vendor"`
	QuietHours      QuietHoursResponse `json:"quietHours"`
}

// GetPreferencesResponse is returned by GET /notifications/preferences.
type GetPreferencesResponse struct {
	UserID      string            `json:"userId"`
	Preferences PreferencesDetail `json:"preferences"`
}

// UpdatePreferencesResponse is returned by PUT /notifications/preferences.
type UpdatePreferencesResponse struct {
	UserID     string             `json:"userId"`
	QuietHours QuietHoursResponse `json:"quietHours"`
	UpdatedAt  time.Time          `json:"updatedAt"`
}
