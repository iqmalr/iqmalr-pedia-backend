package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	userclient "github.com/iqmalr/iqmalr-pedia/vendor-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/repository"
	"gorm.io/gorm"
)

var (
	ErrForbiddenTeam            = errors.New("forbidden: team membership required")
	ErrForbiddenTeamAdmin       = errors.New("forbidden: owner or admin role required")
	ErrInvitationExpired        = errors.New("invitation expired")
	ErrInvitationAlreadyHandled = errors.New("invitation already accepted or no longer pending")
	ErrInvitationNotFound       = errors.New("invitation not found")
	ErrTeamMemberNotFound       = errors.New("team member not found")
	ErrCannotRemoveOwner        = errors.New("cannot remove owner from team")
	ErrCannotDemoteOwner        = errors.New("cannot change owner role")
	ErrCannotAssignOwner        = errors.New("cannot assign owner role via team API")
	ErrDuplicateInvitation      = errors.New("pending invitation already exists for this email")
	ErrInvalidInviteRole        = errors.New("cannot invite with owner role")
	ErrEmailMismatch            = errors.New("authenticated email does not match invitation")
	ErrMissingEmailClaim        = errors.New("token has no email claim")
	ErrInviteeNotRegistered     = errors.New("user is not registered; invitee must have an account")
	ErrUserServiceUnavailable   = errors.New("user directory is temporarily unavailable")
)

const defaultInvitationTTL = 7 * 24 * time.Hour

type TeamService struct {
	vendorRepo *repository.VendorRepository
	teamRepo   *repository.TeamRepository
	notify     NotificationService
	users      *userclient.UserClient
}

func NewTeamService(vendorRepo *repository.VendorRepository, teamRepo *repository.TeamRepository, notify NotificationService, users *userclient.UserClient) *TeamService {
	if notify == nil {
		notify = MockNotificationService{}
	}
	return &TeamService{vendorRepo: vendorRepo, teamRepo: teamRepo, notify: notify, users: users}
}

func bytesToPermissionsMap(b []byte) map[string]interface{} {
	if len(b) == 0 {
		return map[string]interface{}{}
	}
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil || m == nil {
		return map[string]interface{}{}
	}
	return m
}

func normalizePermissionsJSON(raw json.RawMessage) ([]byte, error) {
	if len(raw) == 0 {
		return []byte("{}"), nil
	}
	var v interface{}
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return json.Marshal(v)
}

func randomInvitationToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func (s *TeamService) ListMembers(ctx context.Context, vendorID, actorID uuid.UUID) (*dto.ListTeamMembersData, error) {
	if err := EnsureTeamMember(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return nil, err
	}
	rows, err := s.teamRepo.ListMembersByVendor(ctx, vendorID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.TeamMemberItem, 0, len(rows))
	for _, r := range rows {
		joined := r.JoinedAt
		out = append(out, dto.TeamMemberItem{
			ID:     r.ID,
			UserID: r.UserID,
			User: dto.TeamUserStub{
				ID: r.UserID,
			},
			Role:        r.Role,
			Permissions: bytesToPermissionsMap(r.Permissions),
			IsActive:    r.IsActive,
			JoinedAt:    joined,
		})
	}
	return &dto.ListTeamMembersData{Members: out, Total: len(out)}, nil
}

func (s *TeamService) InviteMember(ctx context.Context, vendorID, actorID uuid.UUID, req *dto.InviteTeamMemberRequest) (*dto.InviteCreatedData, error) {
	if err := EnsureTeamAdmin(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return nil, err
	}
	role := strings.TrimSpace(req.Role)
	if role == "" {
		role = "staff"
	}
	if role == "owner" {
		return nil, ErrInvalidInviteRole
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	perms, err := normalizePermissionsJSON(req.Permissions)
	if err != nil {
		return nil, err
	}
	store, err := EnsureVendorExists(ctx, s.vendorRepo, vendorID)
	if err != nil {
		return nil, err
	}
	dup, err := s.teamRepo.GetPendingInvitationByVendorEmail(ctx, vendorID, email)
	if err != nil {
		return nil, err
	}
	if dup != nil {
		return nil, ErrDuplicateInvitation
	}
	if s.users == nil {
		return nil, ErrUserServiceUnavailable
	}
	u, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, userclient.ErrUserNotFound) {
			return nil, ErrInviteeNotRegistered
		}
		return nil, fmt.Errorf("%w: %v", ErrUserServiceUnavailable, err)
	}
	token, err := randomInvitationToken()
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	uid := u.ID
	inv := &domain.VendorInvitation{
		ID:          id,
		VendorID:    vendorID,
		InvitedBy:   actorID,
		Email:       email,
		UserID:      &uid,
		Role:        role,
		Token:       token,
		Status:      "pending",
		ExpiresAt:   now.Add(defaultInvitationTTL),
		Permissions: perms,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.teamRepo.CreateInvitation(ctx, inv); err != nil {
		return nil, err
	}
	if err := s.notify.SendInvitationEmail(email, store.Name, token); err != nil {
		log.Printf("team invitation: email send failed (invitation saved): %v", err)
	}
	return &dto.InviteCreatedData{
		ID:             inv.ID,
		Email:          email,
		InviteeUserID:  u.ID,
		Role:           role,
		Status:         inv.Status,
		ExpiresAt:      inv.ExpiresAt,
		CreatedAt:      inv.CreatedAt,
	}, nil
}

func (s *TeamService) AcceptInvitation(ctx context.Context, token string, claimsEmail string, claimsUserID uuid.UUID) (*dto.AcceptInvitationData, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, ErrInvitationNotFound
	}
	email := strings.TrimSpace(claimsEmail)
	if email == "" {
		return nil, ErrMissingEmailClaim
	}
	email = strings.ToLower(email)

	inv, err := s.teamRepo.GetInvitationByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if inv == nil {
		return nil, ErrInvitationNotFound
	}
	if inv.Status != "pending" {
		return nil, ErrInvitationAlreadyHandled
	}
	if time.Now().UTC().After(inv.ExpiresAt) {
		return nil, ErrInvitationExpired
	}
	if !strings.EqualFold(strings.TrimSpace(inv.Email), email) {
		return nil, ErrEmailMismatch
	}

	existing, err := s.teamRepo.GetMember(ctx, inv.VendorID, claimsUserID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrInvitationAlreadyHandled
	}

	store, err := EnsureVendorExists(ctx, s.vendorRepo, inv.VendorID)
	if err != nil {
		return nil, err
	}

	memberID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	perms := inv.Permissions
	if len(perms) == 0 {
		perms = []byte("{}")
	}
	member := &domain.VendorUser{
		ID:          memberID,
		VendorID:    inv.VendorID,
		UserID:      claimsUserID,
		Role:        inv.Role,
		Permissions: perms,
		IsActive:    true,
		InvitedBy:   &inv.InvitedBy,
		InvitedAt:   &inv.CreatedAt,
		JoinedAt:    &now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.teamRepo.CreateMember(ctx, member); err != nil {
		return nil, err
	}

	uid := claimsUserID
	inv.UserID = &uid
	inv.Status = "accepted"
	inv.RespondedAt = &now
	if err := s.teamRepo.SaveInvitation(ctx, inv); err != nil {
		return nil, err
	}

	return &dto.AcceptInvitationData{
		VendorID:   store.ID,
		VendorName: store.Name,
		Role:       inv.Role,
		JoinedAt:   now,
	}, nil
}

func (s *TeamService) UpdateMember(ctx context.Context, vendorID, actorID, targetUserID uuid.UUID, req *dto.UpdateTeamMemberRequest) (*dto.UpdateTeamMemberData, error) {
	if err := EnsureTeamAdmin(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return nil, err
	}
	target, err := s.teamRepo.GetMember(ctx, vendorID, targetUserID)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, ErrTeamMemberNotFound
	}
	if target.Role == "owner" && req.Role != "owner" {
		return nil, ErrCannotDemoteOwner
	}
	if target.Role != "owner" && req.Role == "owner" {
		return nil, ErrCannotAssignOwner
	}
	var perms []byte
	if len(req.Permissions) == 0 {
		perms = target.Permissions
		if len(perms) == 0 {
			perms = []byte("{}")
		}
	} else {
		var err error
		perms, err = normalizePermissionsJSON(req.Permissions)
		if err != nil {
			return nil, err
		}
	}
	if err := s.teamRepo.UpdateMember(ctx, vendorID, targetUserID, req.Role, perms, *req.IsActive); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTeamMemberNotFound
		}
		return nil, err
	}
	updated, err := s.teamRepo.GetMember(ctx, vendorID, targetUserID)
	if err != nil || updated == nil {
		return &dto.UpdateTeamMemberData{ID: target.ID, Role: req.Role, UpdatedAt: time.Now().UTC()}, nil
	}
	return &dto.UpdateTeamMemberData{ID: updated.ID, Role: updated.Role, UpdatedAt: updated.UpdatedAt}, nil
}

func (s *TeamService) RemoveMember(ctx context.Context, vendorID, actorID, targetUserID uuid.UUID) error {
	if err := EnsureTeamAdmin(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return err
	}
	target, err := s.teamRepo.GetMember(ctx, vendorID, targetUserID)
	if err != nil {
		return err
	}
	if target == nil {
		return ErrTeamMemberNotFound
	}
	if target.Role == "owner" {
		return ErrCannotRemoveOwner
	}
	if err := s.teamRepo.DeleteMember(ctx, vendorID, targetUserID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTeamMemberNotFound
		}
		return err
	}
	return nil
}
