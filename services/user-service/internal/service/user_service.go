package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/repository"
	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("profile not found")

type UserService struct {
	repo *repository.ProfileRepository
}

func NewUserService(repo *repository.ProfileRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Profile, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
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
