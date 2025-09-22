package user

import (
	"context"

	"github.com/SHT/internal/entities"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *entities.User) error
}
