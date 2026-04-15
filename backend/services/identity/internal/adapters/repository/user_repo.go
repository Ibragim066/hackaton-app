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
		INSERT INTO users (email, password_hash, role, team_id, name, bio, team_role, skills, looking_for_team, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`

	var id int64
	var teamRole *string
	if user.Profile().TeamRole != nil {
		value := string(*user.Profile().TeamRole)
		teamRole = &value
	}
	err := r.db.QueryRowContext(
		ctx,
		q,
		user.Email(),
		user.PasswordHash(),
		user.Role(),
		user.TeamID(),
		user.Profile().Name,
		user.Profile().Bio,
		teamRole,
		pq.Array(user.Profile().Skills),
		user.Profile().LookingForTeam,
		user.CreatedAt(),
	).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *RepositoryUser) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	const q = `
		SELECT id, email, password_hash, role, team_id, created_at, name, bio, team_role, skills, looking_for_team
		FROM users
		WHERE email = $1
	`

	var (
		id             int64
		emailUser      string
		passwordHash   string
		role           domain.Role
		teamId         *int64
		createdAt      sql.NullTime
		name           string
		bio            string
		teamRoleRaw    sql.NullString
		skills         []string
		lookingForTeam bool
	)

	err := r.db.QueryRowContext(ctx, q, email).Scan(
		&id,
		&emailUser,
		&passwordHash,
		&role,
		&teamId,
		&createdAt,
		&name,
		&bio,
		&teamRoleRaw,
		pq.Array(&skills),
		&lookingForTeam,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	var teamRole *domain.TeamRole
	if teamRoleRaw.Valid {
		value := domain.TeamRole(teamRoleRaw.String)
		teamRole = &value
	}

	user, err := domain.RestoreUser(id, emailUser, passwordHash, role, teamId, createdAt.Time, domain.Profile{
		Name:           name,
		Bio:            bio,
		TeamRole:       teamRole,
		Skills:         skills,
		LookingForTeam: lookingForTeam,
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *RepositoryUser) GetUserByID(ctx context.Context, userID int64) (*domain.User, error) {
	const q = `
		SELECT id, email, password_hash, role, team_id, created_at, name, bio, team_role, skills, looking_for_team
		FROM users
		WHERE id = $1
	`

	var (
		id             int64
		emailUser      string
		passwordHash   string
		role           domain.Role
		teamId         *int64
		createdAt      sql.NullTime
		name           string
		bio            string
		teamRoleRaw    sql.NullString
		skills         []string
		lookingForTeam bool
	)

	err := r.db.QueryRowContext(ctx, q, userID).Scan(
		&id,
		&emailUser,
		&passwordHash,
		&role,
		&teamId,
		&createdAt,
		&name,
		&bio,
		&teamRoleRaw,
		pq.Array(&skills),
		&lookingForTeam,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	var teamRole *domain.TeamRole
	if teamRoleRaw.Valid {
		value := domain.TeamRole(teamRoleRaw.String)
		teamRole = &value
	}

	user, err := domain.RestoreUser(id, emailUser, passwordHash, role, teamId, createdAt.Time, domain.Profile{
		Name:           name,
		Bio:            bio,
		TeamRole:       teamRole,
		Skills:         skills,
		LookingForTeam: lookingForTeam,
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *RepositoryUser) UpdateUser(ctx context.Context, user *domain.User) error {
	const q = `
		UPDATE users
		SET email = $1, password_hash = $2, role = $3, team_id = $4, name = $5, bio = $6, team_role = $7, skills = $8, looking_for_team = $9
		WHERE id = $10
	`

	var teamRole *string
	if user.Profile().TeamRole != nil {
		value := string(*user.Profile().TeamRole)
		teamRole = &value
	}
	_, err := r.db.ExecContext(
		ctx,
		q,
		user.Email(),
		user.PasswordHash(),
		user.Role(),
		user.TeamID(),
		user.Profile().Name,
		user.Profile().Bio,
		teamRole,
		pq.Array(user.Profile().Skills),
		user.Profile().LookingForTeam,
		user.ID(),
	)
	return err
}
