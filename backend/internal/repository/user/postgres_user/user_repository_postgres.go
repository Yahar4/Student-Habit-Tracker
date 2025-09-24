package postgres_user

import (
	"context"
	"fmt"

	"github.com/SHT/internal/entities"
	"github.com/google/uuid"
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
        INSERT INTO users (id, username, email, first_name, last_name, password_hash, created_at)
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

func (r *UserRepositoryPostgres) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	query := `
        UPDATE users
        SET deleted_at = NOW()
        WHERE id = $1
    `

	_, err := r.db.ExecContext(
		ctx,
		query,
		userID,
	)

	return err
}

func (r *UserRepositoryPostgres) UsernameExists(ctx context.Context, Username string) (bool, error) {
	query := `
        SELECT EXISTS(SELECT 1 FROM users WHERE username = $1 AND deleted_at IS NULL)
    `

	var exists bool
	err := r.db.QueryRowContext(ctx, query, Username).Scan(&exists)

	return exists, err
}

func (r *UserRepositoryPostgres) CheckIfUserExistsByID(ctx context.Context, userID uuid.UUID) (bool, error) {
	query := `
		SELECT EXISTS(SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL)
	`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&exists)

	return exists, err
}

func (r *UserRepositoryPostgres) EmailExists(ctx context.Context, Email string) (bool, error) {
	query := `
        SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL)
    `

	var exists bool
	err := r.db.QueryRowContext(ctx, query, Email).Scan(&exists)

	return exists, err
}
