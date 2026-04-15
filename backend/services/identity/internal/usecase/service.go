package usecase

import (
	"context"
	"strings"

	"github.com/mikail-tommard/team-manager/services/identity/internal/domain"
)

func NewIdentityService(repo IdentityRepository, hasher PasswordHasher, token TokenIssuer) *Service {
	return &Service{
		repo:   repo,
		hasher: hasher,
		token:  token,
	}
}

func (s *Service) Register(ctx context.Context, input RegisterUser) (int64, error) {
	input.Email = strings.TrimSpace(input.Email)

	u, err := s.repo.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return 0, err
	}
	if u != nil {
		return 0, ErrUserAlreadyExists
	}

	passwordHash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return 0, err
	}

	user, err := domain.NewUser(input.Email, passwordHash, input.Role, input.Profile)
	if err != nil {
		return 0, err
	}

	id, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.TrimSpace(email)

	u, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if u == nil {
		return "", ErrInvalidCredential
	}

	if err := s.hasher.Compare(u.PasswordHash(), password); err != nil {
		return "", ErrInvalidCredential
	}

	token, err := s.token.GenerateToken(u.ID(), u.Role())
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *Service) GetProfile(ctx context.Context, userID int64) (*domain.User, error) {
	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}

	return u, nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID int64, input UpdateProfileInput) (*domain.User, error) {
	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}

	u.UpdateProfile(domain.Profile{
		Name:           input.Name,
		Bio:            input.Bio,
		TeamRole:       input.TeamRole,
		Skills:         input.Skills,
		LookingForTeam: input.LookingForTeam,
	})
	if err := domain.Validate(u); err != nil {
		return nil, err
	}

	if err := s.repo.UpdateUser(ctx, u); err != nil {
		return nil, err
	}

	return u, nil
}
