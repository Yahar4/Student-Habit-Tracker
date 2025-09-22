package postgres_user

import (
	"context"
	"fmt"

	"github.com/SHT/internal/entities"
	"github.com/jmoiron/sqlx"
)

type UserRepositoryPostgres struct {
	db *sqlx.DB
}

func NewUserRepoPostgres(database *sqlx.DB) *UserRepositoryPostgres {
	return &UserRepositoryPostgres{
		db: database,
	}
}

func (r *UserRepositoryPostgres) CreateUser(ctx context.Context, user *entities.User) error {
	query := `
        INSERT INTO users (id, username, email, firstname, lastname, password_hash, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
    `

	_, err := r.db.ExecContext(
		ctx,
		query,
		user.ID,
		user.Username,
		user.Email,
		user.Firstname,
		user.Lastname,
		user.Password,
		user.CreatedAt,
	)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return fmt.Errorf("postgres: %w", err)
	}

	return err
}
