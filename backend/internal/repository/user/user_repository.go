package user

import (
	"context"

	"github.com/SHT/internal/entities"
	"github.com/google/uuid"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *entities.User) error
	DeleteUser(ctx context.Context, userID uuid.UUID) error
	UpdateUserCredentials(ctx context.Context, updateUserData *entities.User) error

	GetUserByID(ctx context.Context, userID uuid.UUID) (*entities.User, error)
	GetUserByEmail(ctx context.Context, email string) (*entities.User, error)

	UpdateLastLogin(ctx context.Context, userID uuid.UUID) error

	// Validation
	CheckIfUserExistsByID(ctx context.Context, userID uuid.UUID) (bool, error)

	// Utils
	UsernameExists(ctx context.Context, Username string) (bool, error)
	EmailExists(ctx context.Context, Email string) (bool, error)
}
