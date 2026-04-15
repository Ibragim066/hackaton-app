package usecase

import (
	"context"

	"github.com/mikail-tommard/team-manager/services/identity/internal/domain"
)

type IdentityRepository interface {
	CreateUser(ctx context.Context, user *domain.User) (int64, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	UpdateUser(ctx context.Context, user *domain.User) error
	GetUserByID(ctx context.Context, userID int64) (*domain.User, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type TokenIssuer interface {
	GenerateToken(id int64, role domain.Role) (string, error)
}

type Service struct {
	repo   IdentityRepository
	hasher PasswordHasher
	token  TokenIssuer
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
