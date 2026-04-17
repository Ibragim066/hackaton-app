package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/mikail-tommard/team-manager/services/idea/internal/domain"
	"github.com/mikail-tommard/team-manager/services/idea/internal/usecase"
)

type VoteRepository struct {
	db *sql.DB
}

func NewVoteRepository(db *sql.DB) *VoteRepository {
	return &VoteRepository{db: db}
}

func (r *VoteRepository) ByIdeaAndUser(ctx context.Context, ideaID, userID int64) (*domain.Vote, error) {
	query := `
		SELECT id, idea_id, user_id, score, created_at, updated_at
		FROM votes
		WHERE idea_id = $1 AND user_id = $2
	`

	var (
		id        int64
		dbIdeaID  int64
		dbUserID  int64
		score     int
		createdAt sql.NullTime
		updatedAt sql.NullTime
	)

	err := r.db.QueryRowContext(ctx, query, ideaID, userID).Scan(
		&id,
		&dbIdeaID,
		&dbUserID,
		&score,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get vote by idea and user: %w", err)
	}

	return domain.RestoreVote(
		id,
		dbIdeaID,
		dbUserID,
		score,
		createdAt.Time,
		updatedAt.Time,
	), nil
}

func (r *VoteRepository) Upsert(ctx context.Context, vote *domain.Vote) error {
	query := `
		INSERT INTO votes (idea_id, user_id, score, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (idea_id, user_id)
		DO UPDATE SET
			score = EXCLUDED.score,
			updated_at = EXCLUDED.updated_at
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		vote.IdeaID(),
		vote.UserID(),
		vote.Score(),
		vote.CreatedAt(),
		vote.UpdatedAt(),
	)
	if err != nil {
		return fmt.Errorf("upsert vote: %w", err)
	}

	return nil
}

func (r *VoteRepository) StatsByIdea(ctx context.Context, ideaID int64) (float64, int, error) {
	query := `
		SELECT
			COALESCE(AVG(score::float), 0),
			COUNT(*)
		FROM votes
		WHERE idea_id = $1
	`

	var avg float64
	var count int

	err := r.db.QueryRowContext(ctx, query, ideaID).Scan(&avg, &count)
	if err != nil {
		return 0, 0, fmt.Errorf("stats by idea: %w", err)
	}

	return avg, count, nil
}

var _ usecase.VoteRepository = (*VoteRepository)(nil)
