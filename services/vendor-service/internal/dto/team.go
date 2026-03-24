package dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type InviteTeamMemberRequest struct {
	Email       string          `json:"email" binding:"required,email"`
	Role        string          `json:"role" binding:"omitempty,oneof=staff admin"`
	Permissions json.RawMessage `json:"permissions" swaggertype:"object"`
}

type UpdateTeamMemberRequest struct {
	Role        string          `json:"role" binding:"required,oneof=owner admin staff"`
	Permissions json.RawMessage `json:"permissions" swaggertype:"object"`
	IsActive    *bool           `json:"is_active" binding:"required"`
}

type TeamUserStub struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name,omitempty"`
	Email     string    `json:"email,omitempty"`
	AvatarURL string    `json:"avatar_url,omitempty"`
}

type TeamMemberItem struct {
	ID          uuid.UUID              `json:"id"`
	UserID      uuid.UUID              `json:"user_id"`
	User        TeamUserStub           `json:"user"`
	Role        string                 `json:"role"`
	Permissions map[string]interface{} `json:"permissions"`
	IsActive    bool                   `json:"is_active"`
	JoinedAt    *time.Time             `json:"joined_at,omitempty"`
}

type ListTeamMembersData struct {
	Members []TeamMemberItem `json:"members"`
	Total   int              `json:"total"`
}

type InviteCreatedData struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	InviteeUserID uuid.UUID `json:"invitee_user_id"`
	Role          string    `json:"role"`
	Status        string    `json:"status"`
	ExpiresAt     time.Time `json:"expires_at"`
	CreatedAt     time.Time `json:"created_at"`
}

type AcceptInvitationData struct {
	VendorID   uuid.UUID `json:"vendor_id"`
	VendorName string    `json:"vendor_name"`
	Role       string    `json:"role"`
	JoinedAt   time.Time `json:"joined_at"`
}

type UpdateTeamMemberData struct {
	ID        uuid.UUID `json:"id"`
	Role      string    `json:"role"`
	UpdatedAt time.Time `json:"updated_at"`
}
