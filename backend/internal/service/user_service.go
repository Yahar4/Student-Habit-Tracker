package service

import (
	"context"

	"github.com/SHT/internal/entities/requests"
	"github.com/SHT/internal/repository/user"
)

type UserService struct {
	repo user.UserRepository
}

func NewUserService(repo user.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) CreateUser(ctx context.Context, req *requests.CreateUserRequest) (*requests.CreateUserResponse, error) {
	return nil, nil
}
