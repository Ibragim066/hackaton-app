package usecase

import (
	"context"

	"github.com/mikail-tommard/team-manager/services/idea/internal/domain"
)

type IdeaRepository interface {
	Create(ctx context.Context, idea *domain.Idea) error
	Update(ctx context.Context, idea *domain.Idea) error
	ByID(ctx context.Context, id int64) (*domain.Idea, error)
	List(ctx context.Context, status *domain.IdeaStatus) ([]*domain.Idea, error)
	ListRatings(ctx context.Context, status *domain.IdeaStatus) ([]IdeaRating, error)
	Top(ctx context.Context, limit int) ([]IdeaRating, error)
}

type VoteRepository interface {
	ByIdeaAndUser(ctx context.Context, ideaID, userID int64) (*domain.Vote, error)
	Upsert(ctx context.Context, vote *domain.Vote) error
	StatsByIdea(ctx context.Context, ideaID int64) (float64, int, error)
}

type UserRepository interface {
	ByID(ctx context.Context, id int64) (*User, error)
}

type User struct {
	ID   int64
	Name string
	Role string
}

type IdeaRating struct {
	IdeaID      int64
	Title       string
	Description string
	AuthorID    int64
	AuthorName  string
	AvgScore    float64
	VotesCount  int
	Status      string
}
