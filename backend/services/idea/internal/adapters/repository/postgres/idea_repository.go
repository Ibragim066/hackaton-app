package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/mikail-tommard/team-manager/services/idea/internal/domain"
	"github.com/mikail-tommard/team-manager/services/idea/internal/usecase"
)

type IdeaRepository struct {
	db *sql.DB
}

func NewIdeaRepository(db *sql.DB) *IdeaRepository {
	return &IdeaRepository{db: db}
}

func (r *IdeaRepository) Create(ctx context.Context, idea *domain.Idea) error {
	query := `
		INSERT INTO ideas (title, description, author_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	var id int64
	err := r.db.QueryRowContext(
		ctx,
		query,
		idea.Title(),
		idea.Description(),
		idea.AuthorID(),
		string(idea.Status()),
		idea.CreatedAt(),
		idea.UpdatedAt(),
	).Scan(&id)
	if err != nil {
		return fmt.Errorf("create idea: %w", err)
	}

	idea.SetID(id)

	return nil
}

func (r *IdeaRepository) Update(ctx context.Context, idea *domain.Idea) error {
	query := `
		UPDATE ideas
		SET title = $1,
		    description = $2,
		    status = $3,
		    updated_at = $4
		WHERE id = $5
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		idea.Title(),
		idea.Description(),
		string(idea.Status()),
		idea.UpdatedAt(),
		idea.ID(),
	)
	if err != nil {
		return fmt.Errorf("update idea: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update idea rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrIdeaNotFound
	}

	return nil
}

func (r *IdeaRepository) ByID(ctx context.Context, id int64) (*domain.Idea, error) {
	query := `
		SELECT id, title, description, author_id, status, created_at, updated_at
		FROM ideas
		WHERE id = $1
	`

	var (
		ideaID      int64
		title       string
		description string
		authorID    int64
		status      string
		createdAt   sql.NullTime
		updatedAt   sql.NullTime
	)

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&ideaID,
		&title,
		&description,
		&authorID,
		&status,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get idea by id: %w", err)
	}

	return domain.RestoreIdea(
		ideaID,
		title,
		description,
		authorID,
		domain.IdeaStatus(status),
		createdAt.Time,
		updatedAt.Time,
	), nil
}

func (r *IdeaRepository) List(ctx context.Context, status *domain.IdeaStatus) ([]*domain.Idea, error) {
	baseQuery := `
		SELECT i.id, i.title, i.description, i.author_id, i.status, i.created_at, i.updated_at
		FROM ideas i
	`
	args := make([]any, 0, 1)

	if status != nil {
		baseQuery += ` WHERE status = $1`
		args = append(args, string(*status))
	}

	baseQuery += ` ORDER BY id ASC`

	rows, err := r.db.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list ideas: %w", err)
	}
	defer rows.Close()

	ideas := make([]*domain.Idea, 0)
	for rows.Next() {
		var (
			ideaID      int64
			title       string
			description string
			authorID    int64
			statusValue string
			createdAt   sql.NullTime
			updatedAt   sql.NullTime
		)

		if err := rows.Scan(
			&ideaID,
			&title,
			&description,
			&authorID,
			&statusValue,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan idea: %w", err)
		}

		ideas = append(ideas, domain.RestoreIdea(
			ideaID,
			title,
			description,
			authorID,
			domain.IdeaStatus(statusValue),
			createdAt.Time,
			updatedAt.Time,
		))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate ideas: %w", err)
	}

	return ideas, nil
}

func (r *IdeaRepository) Top(ctx context.Context, limit int) ([]usecase.IdeaRating, error) {
	if limit <= 0 {
		limit = 5
	}

	query := `
		SELECT 
			i.id,
			i.title,
			i.description,
			i.author_id,
			u.name,
			i.status,
			COALESCE(AVG(v.score::float), 0) AS avg_score,
			COUNT(v.id) AS votes_count
		FROM ideas i
		JOIN users u ON u.id = i.author_id
		LEFT JOIN votes v ON v.idea_id = i.id
		GROUP BY i.id, i.title, i.description, i.author_id, u.name, i.status
		ORDER BY avg_score DESC, votes_count DESC, i.id ASC
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("top ideas: %w", err)
	}
	defer rows.Close()

	result := make([]usecase.IdeaRating, 0)
	for rows.Next() {
		var rating usecase.IdeaRating
		if err := rows.Scan(
			&rating.IdeaID,
			&rating.Title,
			&rating.Description,
			&rating.AuthorID,
			&rating.AuthorName,
			&rating.Status,
			&rating.AvgScore,
			&rating.VotesCount,
		); err != nil {
			return nil, fmt.Errorf("scan idea rating: %w", err)
		}
		result = append(result, rating)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate top ideas: %w", err)
	}

	return result, nil
}

func (r *IdeaRepository) ListRatings(ctx context.Context, status *domain.IdeaStatus) ([]usecase.IdeaRating, error) {
	baseQuery := `
		SELECT
			i.id,
			i.title,
			i.description,
			i.author_id,
			u.name,
			i.status,
			COALESCE(AVG(v.score::float), 0) AS avg_score,
			COUNT(v.id) AS votes_count
		FROM ideas i
		JOIN users u ON u.id = i.author_id
		LEFT JOIN votes v ON v.idea_id = i.id
	`
	args := make([]any, 0, 1)

	if status != nil {
		baseQuery += ` WHERE i.status = $1`
		args = append(args, string(*status))
	}

	baseQuery += `
		GROUP BY i.id, i.title, i.description, i.author_id, u.name, i.status
		ORDER BY i.id ASC
	`

	rows, err := r.db.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list idea ratings: %w", err)
	}
	defer rows.Close()

	result := make([]usecase.IdeaRating, 0)
	for rows.Next() {
		var rating usecase.IdeaRating
		if err := rows.Scan(
			&rating.IdeaID,
			&rating.Title,
			&rating.Description,
			&rating.AuthorID,
			&rating.AuthorName,
			&rating.Status,
			&rating.AvgScore,
			&rating.VotesCount,
		); err != nil {
			return nil, fmt.Errorf("scan idea rating: %w", err)
		}
		result = append(result, rating)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate idea ratings: %w", err)
	}

	return result, nil
}

var _ usecase.IdeaRepository = (*IdeaRepository)(nil)
