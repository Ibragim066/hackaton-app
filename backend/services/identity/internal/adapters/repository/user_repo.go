package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"
	"github.com/mikail-tommard/team-manager/services/identity/internal/domain"
)

type RepositoryUser struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *RepositoryUser {
	return &RepositoryUser{
		db: db,
	}
}

func (r *RepositoryUser) CreateUser(ctx context.Context, user *domain.User) (int64, error) {
	const q = `
		INSERT INTO users (email, password_hash, role, team_id, name, bio, skills)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	var id int64
	err := r.db.QueryRowContext(
		ctx,
		q,
		user.Email(),
		user.PasswordHash(),
		user.Role(),
		user.TeamID(),
		user.Profile().Name,
		user.Profile().Bio,
		pq.Array(user.Profile().Skills),
	).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *RepositoryUser) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	const q = `
		SELECT id, email, password_hash, role, team_id, name, bio, skills
		FROM users
		WHERE email = $1
	`

	var (
		id           int64
		emailUser    string
		passwordHash string
		role         domain.Role
		teamId       *int64
		name         string
		bio          string
		skills       []string
	)

	err := r.db.QueryRowContext(ctx, q, email).Scan(
		&id,
		&emailUser,
		&passwordHash,
		&role,
		&teamId,
		&name,
		&bio,
		pq.Array(&skills),
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	user, err := domain.RestoreUser(id, emailUser, passwordHash, role, teamId, domain.Profile{Name: name, Bio: bio, Skills: skills})
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *RepositoryUser) GetUserByID(ctx context.Context, userID int64) (*domain.User, error) {
	const q = `
		SELECT id, email, password_hash, role, team_id, name, bio, skills
		FROM users
		WHERE id = $1
	`

	var (
		id           int64
		emailUser    string
		passwordHash string
		role         domain.Role
		teamId       *int64
		name         string
		bio          string
		skills       []string
	)

	err := r.db.QueryRowContext(ctx, q, userID).Scan(
		&id,
		&emailUser,
		&passwordHash,
		&role,
		&teamId,
		&name,
		&bio,
		pq.Array(&skills),
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	user, err := domain.RestoreUser(id, emailUser, passwordHash, role, teamId, domain.Profile{Name: name, Bio: bio, Skills: skills})
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *RepositoryUser) UpdateUser(ctx context.Context, user *domain.User) error {
	const q = `
		UPDATE users
		SET email = $1, password_hash = $2, role = $3, team_id = $4, name = $5, bio = $6, skills = $7
		WHERE id = $8
	`

	_, err := r.db.ExecContext(
		ctx,
		q,
		user.Email(),
		user.PasswordHash(),
		user.Role(),
		user.TeamID(),
		user.Profile().Name,
		user.Profile().Bio,
		pq.Array(user.Profile().Skills),
		user.ID(),
	)
	return err
}
