package service

import (
	"context"
	"time"

	"github.com/SHT/internal/entities"
	"github.com/SHT/internal/entities/requests"
	"github.com/SHT/internal/repository/user"
	"github.com/SHT/pkg/auth"
	"github.com/SHT/pkg/password"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UserService struct {
	repo   user.UserRepository
	logger *zap.SugaredLogger
	jwt    *auth.JWTGenerator
}

func NewUserService(repo user.UserRepository, logger *zap.SugaredLogger, jwt *auth.JWTGenerator) *UserService {
	return &UserService{
		repo:   repo,
		logger: logger,
		jwt:    jwt,
	}
}

func (s *UserService) CreateUser(ctx context.Context, req *requests.CreateUserRequest) (*requests.CreateUserResponse, error) {
	exists, err := s.repo.UsernameExists(ctx, req.Username)
	if exists {
		s.logger.Error("Trying to create user account with an existing username")
		return nil, err
	}
	if err != nil {
		s.logger.Errorf("Error appeared while checking username existance: %w", err)
		return nil, err
	}

	exists, err = s.repo.EmailExists(ctx, req.Email)
	if exists {
		s.logger.Error("Trying to create user account with an existing email username")
		return nil, err
	}
	if err != nil {
		s.logger.Errorf("Error appeared while checking user's email existance: %w", err)
		return nil, err
	}

	hashedPassword, err := password.HashPassword(req.Password)
	if err != nil {
		s.logger.Errorf("error hashing user password: %v", err)
		return nil, err
	}

	user := &entities.User{
		ID:        uuid.New(),
		Username:  req.Username,
		Email:     req.Email,
		Password:  hashedPassword,
		Firstname: req.Firstname,
		Lastname:  req.Lastname,
		CreatedAt: time.Now(),
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		s.logger.Errorf("Repository Create error: %v\n", err)
		return nil, err
	}

	accessToken, refreshToken, err := s.jwt.GenerateTokens(user.ID)
	if err != nil {
		s.logger.Error("error generating token: %v", err)
		return nil, err
	}

	return &requests.CreateUserResponse{
		ID:           user.ID.String(),
		Username:     user.Username,
		Email:        user.Email,
		CreatedAt:    user.CreatedAt,
		Token:        accessToken,
		RefreshToken: refreshToken,
	}, nil

}
