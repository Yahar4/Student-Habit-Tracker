package postgres_user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/SHT/internal/entities"
	"github.com/SHT/internal/entities/custom_errors"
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

func (r *UserRepositoryPostgres) UpdateUserCredentials(ctx context.Context, updateUserData *entities.Profile) error {
	query := `
		UPDATE users
        SET username = $1, email = $2, first_name = $3, last_name = $4, updated_at = NOW()
        WHERE id = $5
        RETURNING username, email, updated_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		updateUserData.Username,
		updateUserData.Email,
		updateUserData.Firstname,
		updateUserData.Lastname,
		updateUserData.ID,
	).Scan(
		&updateUserData.Username,
		&updateUserData.Email,
		&updateUserData.CreatedAt,
	)

	return err

}

func (r *UserRepositoryPostgres) GetUserByID(ctx context.Context, userID uuid.UUID) (*entities.User, error) {
	query := `
        SELECT id, username, email, first_name, last_name, created_at, updated_at 
        FROM users
        WHERE id = $1 AND deleted_at IS NULL
    `

	var user entities.User
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Firstname,
		&user.Lastname,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, custom_errors.ErrUserNotExists
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan user: %w", err)
	}

	return &user, nil
}

func (r *UserRepositoryPostgres) GetUserByEmail(ctx context.Context, email string) (*entities.User, error) {
	query := `
		SELECT id, username, email, first_name, last_name, password_hash, created_at, updated_at
		FROM users
		WHERE email = $1 and deleted_at IS NULL
	`

	var user entities.User
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Firstname,
		&user.Lastname,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, custom_errors.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan user: %w", err)
	}

	return &user, nil

}

func (r *UserRepositoryPostgres) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET last_login_at = NOW() WHERE id = $1`,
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
