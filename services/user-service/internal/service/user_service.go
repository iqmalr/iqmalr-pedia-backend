package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/repository"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("profile not found")
var ErrAddressNotFound = errors.New("address not found")

type UserService struct {
	repo        *repository.ProfileRepository
	addressRepo *repository.AddressRepository
}

func NewUserService(repo *repository.ProfileRepository, addressRepo *repository.AddressRepository) *UserService {
	return &UserService{repo: repo, addressRepo: addressRepo}
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Profile, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

// GetByEmail returns a profile by email for internal service calls (requires email on profile row).
func (s *UserService) GetByEmail(ctx context.Context, email string) (*domain.Profile, error) {
	p, err := s.repo.GetByEmailLower(ctx, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

func (s *UserService) GetMe(ctx context.Context, userID uuid.UUID) (*domain.Profile, error) {
	p, err := s.GetByID(ctx, userID)
	if err == nil {
		return p, nil
	}
	if errors.Is(err, ErrNotFound) {
		// Lazy create minimal profile so Auth-only users get a profile on first /me
		profile := &domain.Profile{ID: userID}
		if err := s.repo.Create(ctx, profile); err != nil {
			return nil, err
		}
		return s.repo.GetByID(ctx, userID)
	}
	return nil, err
}

func (s *UserService) Update(ctx context.Context, id uuid.UUID, fullName, avatarURL, email *string) (*domain.Profile, error) {
	if err := s.repo.Update(ctx, id, fullName, avatarURL, email); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) CreateProfile(ctx context.Context, p *domain.Profile) error {
	return s.repo.Create(ctx, p)
}

// Address methods
func (s *UserService) ListAddresses(ctx context.Context, userID uuid.UUID) ([]*domain.Address, error) {
	return s.addressRepo.ListByUserID(ctx, userID)
}

func (s *UserService) GetAddress(ctx context.Context, id, userID uuid.UUID) (*domain.Address, error) {
	a, err := s.addressRepo.GetByIDAndUserID(ctx, id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAddressNotFound
		}
		return nil, err
	}
	return a, nil
}

func (s *UserService) CreateAddress(ctx context.Context, userID uuid.UUID, a *domain.Address) (*domain.Address, error) {
	a.ID = uuid.New()
	a.UserID = userID
	if a.Country == "" {
		a.Country = "Indonesia"
	}
	if a.AddressType == "" {
		a.AddressType = "shipping"
	}
	if a.IsDefault {
		_ = s.addressRepo.UnsetDefaultForUser(ctx, userID, nil)
	}
	if err := s.addressRepo.Create(ctx, a); err != nil {
		return nil, err
	}
	return s.addressRepo.GetByIDAndUserID(ctx, a.ID, userID)
}

func (s *UserService) UpdateAddress(ctx context.Context, id, userID uuid.UUID, req *dto.UpdateAddressRequest) (*domain.Address, error) {
	existing, err := s.addressRepo.GetByIDAndUserID(ctx, id, userID)
	if err != nil || existing == nil {
		return nil, ErrAddressNotFound
	}
	if req.Label != nil {
		existing.Label = req.Label
	}
	if req.RecipientName != nil {
		existing.RecipientName = *req.RecipientName
	}
	if req.Phone != nil {
		existing.Phone = *req.Phone
	}
	if req.AddressLine1 != nil {
		existing.AddressLine1 = *req.AddressLine1
	}
	if req.AddressLine2 != nil {
		existing.AddressLine2 = req.AddressLine2
	}
	if req.City != nil {
		existing.City = *req.City
	}
	if req.State != nil {
		existing.State = *req.State
	}
	if req.PostalCode != nil {
		existing.PostalCode = *req.PostalCode
	}
	if req.Country != nil {
		existing.Country = *req.Country
	}
	if req.Latitude != nil {
		existing.Latitude = req.Latitude
	}
	if req.Longitude != nil {
		existing.Longitude = req.Longitude
	}
	if req.IsDefault != nil && *req.IsDefault && !existing.IsDefault {
		_ = s.addressRepo.UnsetDefaultForUser(ctx, userID, &id)
		existing.IsDefault = true
	}
	if req.AddressType != nil {
		existing.AddressType = *req.AddressType
	}
	if err := s.addressRepo.Update(ctx, existing); err != nil {
		return nil, err
	}
	existing.FullAddress = existing.FullAddressString()
	return existing, nil
}

func (s *UserService) DeleteAddress(ctx context.Context, id, userID uuid.UUID) error {
	err := s.addressRepo.SoftDelete(ctx, id, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrAddressNotFound
	}
	return err
}
