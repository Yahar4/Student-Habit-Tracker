package user

import (
	"context"

	"github.com/SHT/internal/entities"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *entities.User) error
	// Utils
	UsernameExists(ctx context.Context, Username string) (bool, error)
	EmailExists(ctx context.Context, Email string) (bool, error)
}
