package usecase

import (
	"context"
	"time"

	"github.com/mikail-tommard/team-manager/services/identity/internal/adapters/token"
	"github.com/mikail-tommard/team-manager/services/identity/internal/domain"
)

type IdentityRepository interface {
	CreateUser(ctx context.Context, user *domain.User) (int64, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	UpdateUser(ctx context.Context, user *domain.User) error
	GetUserByID(ctx context.Context, userID int64) (*domain.User, error)
	ListParticipants(ctx context.Context, filter ListParticipantsFilter) ([]*domain.User, error)
}

type RefreshTokenRepository interface {
	CreateRefreshToken(ctx context.Context, session RefreshTokenSession) error
	GetRefreshToken(ctx context.Context, jti string) (*RefreshTokenSession, error)
	RevokeRefreshToken(ctx context.Context, jti string, revokedAt time.Time) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type TokenIssuer interface {
	GenerateAccessToken(id int64, role domain.Role) (string, error)
	GenerateRefreshToken(id int64, jti string) (string, time.Time, error)
	ParseRefreshToken(token string) (*token.RefreshClaims, error)
}

type Service struct {
	repo         IdentityRepository
	refreshToken RefreshTokenRepository
	hasher       PasswordHasher
	token        TokenIssuer
}

type RegisterUser struct {
	Email    string
	Password string
	Role     domain.Role
	Profile  domain.Profile
}

type UpdateProfileInput struct {
	Name           string
	Bio            string
	TeamRole       *domain.TeamRole
	Skills         []string
	LookingForTeam bool
}

type ListParticipantsFilter struct {
	TeamRole       *domain.TeamRole
	Skill          string
	LookingForTeam *bool
}

type RefreshTokenSession struct {
	JTI       string
	UserID    int64
	ExpiresAt time.Time
	RevokedAt *time.Time
}

type AuthTokens struct {
	AccessToken      string
	RefreshToken     string
	RefreshExpiresAt time.Time
}
