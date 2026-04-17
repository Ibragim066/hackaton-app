package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/mikail-tommard/team-manager/services/idea/internal/usecase"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) ByID(ctx context.Context, id int64) (*usecase.User, error) {
	query := `
		SELECT id, name, role
		FROM users
		WHERE id = $1
	`

	user := usecase.User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.Name, &user.Role)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return &user, nil
}

var _ usecase.UserRepository = (*UserRepository)(nil)
