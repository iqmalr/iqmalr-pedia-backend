package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/user-service/pkg/sanitizer"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("profile not found")
var ErrAddressNotFound = errors.New("address not found")
var ErrWishlistNotFound = errors.New("wishlist item not found")
var ErrWishlistDuplicate = errors.New("product already in wishlist")

type UserService struct {
	repo        *repository.ProfileRepository
	addressRepo *repository.AddressRepository
	wishRepo    *repository.WishlistRepository
	prefRepo    *repository.PreferenceRepository
}

func NewUserService(
	repo *repository.ProfileRepository,
	addressRepo *repository.AddressRepository,
	wishRepo *repository.WishlistRepository,
	prefRepo *repository.PreferenceRepository,
) *UserService {
	return &UserService{repo: repo, addressRepo: addressRepo, wishRepo: wishRepo, prefRepo: prefRepo}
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
		defaultAvatar := "https://placehold.co/200x200?text=User"
		profile := &domain.Profile{ID: userID, AvatarURL: &defaultAvatar}
		if err := s.repo.Create(ctx, profile); err != nil {
			return nil, err
		}
		return s.repo.GetByID(ctx, userID)
	}
	return nil, err
}

func (s *UserService) Update(ctx context.Context, id uuid.UUID, fullName, avatarURL, email *string) (*domain.Profile, error) {
	// Sanitize display name before persisting (ADR-006).
	if fullName != nil {
		clean := sanitizer.SanitizeStrict(*fullName)
		fullName = &clean
	}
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
	a.ID = uuid.Must(uuid.NewV7())
	a.UserID = userID
	// Sanitize free-text address fields before persisting (ADR-006).
	a.RecipientName = sanitizer.SanitizeStrict(a.RecipientName)
	a.AddressLine1 = sanitizer.SanitizeStrict(a.AddressLine1)
	if a.AddressLine2 != nil {
		clean := sanitizer.SanitizeStrict(*a.AddressLine2)
		a.AddressLine2 = &clean
	}
	if a.Label != nil {
		clean := sanitizer.SanitizeStrict(*a.Label)
		a.Label = &clean
	}
	a.City = sanitizer.SanitizeStrict(a.City)
	a.State = sanitizer.SanitizeStrict(a.State)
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
		clean := sanitizer.SanitizeStrict(*req.Label)
		existing.Label = &clean
	}
	if req.RecipientName != nil {
		existing.RecipientName = sanitizer.SanitizeStrict(*req.RecipientName)
	}
	if req.Phone != nil {
		existing.Phone = *req.Phone
	}
	if req.AddressLine1 != nil {
		existing.AddressLine1 = sanitizer.SanitizeStrict(*req.AddressLine1)
	}
	if req.AddressLine2 != nil {
		clean := sanitizer.SanitizeStrict(*req.AddressLine2)
		existing.AddressLine2 = &clean
	}
	if req.City != nil {
		existing.City = sanitizer.SanitizeStrict(*req.City)
	}
	if req.State != nil {
		existing.State = sanitizer.SanitizeStrict(*req.State)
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

// SetDefaultAddress marks an address as default and unsets others.
func (s *UserService) SetDefaultAddress(ctx context.Context, id, userID uuid.UUID) error {
	existing, err := s.addressRepo.GetByIDAndUserID(ctx, id, userID)
	if err != nil || existing == nil {
		return ErrAddressNotFound
	}
	_ = s.addressRepo.UnsetDefaultForUser(ctx, userID, &id)
	existing.IsDefault = true
	return s.addressRepo.Update(ctx, existing)
}

// Wishlist methods

func (s *UserService) ListWishlist(ctx context.Context, userID uuid.UUID, page, limit int) ([]domain.WishlistItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50 {
		limit = 20
	}
	return s.wishRepo.ListByUserID(ctx, userID, page, limit)
}

func (s *UserService) AddToWishlist(ctx context.Context, userID uuid.UUID, productID uuid.UUID, variantID *uuid.UUID, notes *string) (*domain.WishlistItem, error) {
	exists, err := s.wishRepo.ExistsByUserAndProduct(ctx, userID, productID, variantID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrWishlistDuplicate
	}

	item := &domain.WishlistItem{
		ID:        uuid.Must(uuid.NewV7()),
		UserID:    userID,
		ProductID: productID,
		VariantID: variantID,
		Notes:     notes,
	}
	if err := s.wishRepo.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *UserService) RemoveFromWishlist(ctx context.Context, id, userID uuid.UUID) error {
	err := s.wishRepo.DeleteByIDAndUser(ctx, id, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrWishlistNotFound
	}
	return err
}

// Preference methods

func (s *UserService) GetPreferences(ctx context.Context, userID uuid.UUID) (*domain.UserPreference, error) {
	pref, err := s.prefRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if pref == nil {
		// Return defaults for users who haven't set preferences yet.
		return &domain.UserPreference{
			UserID:             userID,
			NotificationOrder:  true,
			NotificationPromo:  true,
			NotificationReview: true,
			NotificationPrice:  false,
			Language:           "id",
			Currency:           "IDR",
			Theme:              "light",
		}, nil
	}
	return pref, nil
}

func (s *UserService) UpdatePreferences(ctx context.Context, userID uuid.UUID, req *dto.UpdatePreferencesRequest) (*domain.UserPreference, error) {
	pref, _ := s.prefRepo.GetByUserID(ctx, userID)
	if pref == nil {
		pref = &domain.UserPreference{
			UserID:             userID,
			NotificationOrder:  true,
			NotificationPromo:  true,
			NotificationReview: true,
			Language:           "id",
			Currency:           "IDR",
			Theme:              "light",
		}
	}

	if req.NotificationOrder != nil {
		pref.NotificationOrder = *req.NotificationOrder
	}
	if req.NotificationPromo != nil {
		pref.NotificationPromo = *req.NotificationPromo
	}
	if req.NotificationReview != nil {
		pref.NotificationReview = *req.NotificationReview
	}
	if req.NotificationPrice != nil {
		pref.NotificationPrice = *req.NotificationPrice
	}
	if req.Language != nil {
		pref.Language = *req.Language
	}
	if req.Currency != nil {
		pref.Currency = *req.Currency
	}
	if req.Theme != nil {
		pref.Theme = *req.Theme
	}

	if err := s.prefRepo.Upsert(ctx, pref); err != nil {
		return nil, err
	}
	return pref, nil
}
