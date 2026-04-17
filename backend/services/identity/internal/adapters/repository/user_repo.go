package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"
	"github.com/mikail-tommard/team-manager/services/identity/internal/domain"
	"github.com/mikail-tommard/team-manager/services/identity/internal/usecase"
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

func (r *RepositoryUser) ListParticipants(ctx context.Context, filter usecase.ListParticipantsFilter) ([]*domain.User, error) {
	query := `
		SELECT id, email, password_hash, role, team_id, created_at, name, bio, team_role, skills, looking_for_team
		FROM users
		WHERE role <> 'organizer'
	`

	args := make([]any, 0, 3)
	index := 1

	if filter.TeamRole != nil {
		query += fmt.Sprintf(" AND team_role = $%d", index)
		args = append(args, *filter.TeamRole)
		index++
	}

	if strings.TrimSpace(filter.Skill) != "" {
		query += fmt.Sprintf(" AND EXISTS (SELECT 1 FROM unnest(skills) skill WHERE lower(skill) = lower($%d))", index)
		args = append(args, strings.TrimSpace(filter.Skill))
		index++
	}

	if filter.LookingForTeam != nil {
		query += fmt.Sprintf(" AND looking_for_team = $%d", index)
		args = append(args, *filter.LookingForTeam)
	}

	query += " ORDER BY created_at DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]*domain.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

type userScanner interface {
	Scan(dest ...any) error
}

func scanUser(scanner userScanner) (*domain.User, error) {
	var (
		id             int64
		emailUser      string
		passwordHash   string
		role           domain.Role
		teamID         *int64
		createdAt      sql.NullTime
		name           string
		bio            string
		teamRoleRaw    sql.NullString
		skills         []string
		lookingForTeam bool
	)

	if err := scanner.Scan(
		&id,
		&emailUser,
		&passwordHash,
		&role,
		&teamID,
		&createdAt,
		&name,
		&bio,
		&teamRoleRaw,
		pq.Array(&skills),
		&lookingForTeam,
	); err != nil {
		return nil, err
	}

	var teamRole *domain.TeamRole
	if teamRoleRaw.Valid {
		value := domain.TeamRole(teamRoleRaw.String)
		teamRole = &value
	}

	return domain.RestoreUser(id, emailUser, passwordHash, role, teamID, createdAt.Time, domain.Profile{
		Name:           name,
		Bio:            bio,
		TeamRole:       teamRole,
		Skills:         skills,
		LookingForTeam: lookingForTeam,
	})
}
