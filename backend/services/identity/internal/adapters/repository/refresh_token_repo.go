package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/mikail-tommard/team-manager/services/identity/internal/usecase"
)

type RefreshTokenRepository struct {
	db *sql.DB
}

func NewRefreshTokenRepository(db *sql.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) CreateRefreshToken(ctx context.Context, session usecase.RefreshTokenSession) error {
	const q = `
		INSERT INTO refresh_tokens (jti, user_id, expires_at, created_at)
		VALUES ($1, $2, $3, NOW())
	`

	_, err := r.db.ExecContext(ctx, q, session.JTI, session.UserID, session.ExpiresAt.UTC())
	return err
}

func (r *RefreshTokenRepository) GetRefreshToken(ctx context.Context, jti string) (*usecase.RefreshTokenSession, error) {
	const q = `
		SELECT jti, user_id, expires_at, revoked_at
		FROM refresh_tokens
		WHERE jti = $1
	`

	var (
		session   usecase.RefreshTokenSession
		revokedAt sql.NullTime
	)

	err := r.db.QueryRowContext(ctx, q, jti).Scan(
		&session.JTI,
		&session.UserID,
		&session.ExpiresAt,
		&revokedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if revokedAt.Valid {
		value := revokedAt.Time.UTC()
		session.RevokedAt = &value
	}
	session.ExpiresAt = session.ExpiresAt.UTC()

	return &session, nil
}

func (r *RefreshTokenRepository) RevokeRefreshToken(ctx context.Context, jti string, revokedAt time.Time) error {
	const q = `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE jti = $1 AND revoked_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, q, jti, revokedAt.UTC())
	return err
}
