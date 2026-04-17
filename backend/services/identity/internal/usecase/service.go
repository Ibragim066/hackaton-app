package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"github.com/mikail-tommard/team-manager/services/identity/internal/domain"
)

func NewIdentityService(repo IdentityRepository, refreshToken RefreshTokenRepository, hasher PasswordHasher, token TokenIssuer) *Service {
	return &Service{
		repo:         repo,
		refreshToken: refreshToken,
		hasher:       hasher,
		token:        token,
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

func (s *Service) Login(ctx context.Context, email, password string) (*AuthTokens, error) {
	email = strings.TrimSpace(email)

	u, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrInvalidCredential
	}

	if err := s.hasher.Compare(u.PasswordHash(), password); err != nil {
		return nil, ErrInvalidCredential
	}

	return s.issueTokens(ctx, u.ID(), u.Role())
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (*AuthTokens, error) {
	claims, err := s.token.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, err
	}

	session, err := s.refreshToken.GetRefreshToken(ctx, claims.RegisteredClaims.ID)
	if err != nil {
		return nil, err
	}
	if session == nil || session.RevokedAt != nil || session.ExpiresAt.Before(time.Now().UTC()) {
		return nil, ErrInvalidRefresh
	}

	if err := s.refreshToken.RevokeRefreshToken(ctx, claims.RegisteredClaims.ID, time.Now().UTC()); err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByID(ctx, claims.ID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	return s.issueTokens(ctx, user.ID(), user.Role())
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if strings.TrimSpace(refreshToken) == "" {
		return nil
	}

	claims, err := s.token.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil
	}

	return s.refreshToken.RevokeRefreshToken(ctx, claims.RegisteredClaims.ID, time.Now().UTC())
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

func (s *Service) ListParticipants(ctx context.Context, filter ListParticipantsFilter) ([]*domain.User, error) {
	return s.repo.ListParticipants(ctx, filter)
}

func (s *Service) issueTokens(ctx context.Context, userID int64, role domain.Role) (*AuthTokens, error) {
	accessToken, err := s.token.GenerateAccessToken(userID, role)
	if err != nil {
		return nil, err
	}

	jti, err := newJTI()
	if err != nil {
		return nil, err
	}

	refreshToken, expiresAt, err := s.token.GenerateRefreshToken(userID, jti)
	if err != nil {
		return nil, err
	}

	if err := s.refreshToken.CreateRefreshToken(ctx, RefreshTokenSession{
		JTI:       jti,
		UserID:    userID,
		ExpiresAt: expiresAt,
	}); err != nil {
		return nil, err
	}

	return &AuthTokens{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		RefreshExpiresAt: expiresAt,
	}, nil
}

func newJTI() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes[:]), nil
}
