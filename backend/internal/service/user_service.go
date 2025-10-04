package service

import (
	"context"
	"errors"
	"time"

	"github.com/SHT/internal/entities"
	"github.com/SHT/internal/entities/custom_errors"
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
		return nil, custom_errors.ErrUsernameTaken
	}
	if err != nil {
		s.logger.Errorf("Error appeared while checking username existance: %w", err)
		return nil, err
	}

	exists, err = s.repo.EmailExists(ctx, req.Email)
	if exists {
		s.logger.Error("Trying to create user account with an existing email")
		return nil, custom_errors.ErrEmailTaken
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

func (s *UserService) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	exists, err := s.repo.CheckIfUserExistsByID(ctx, userID)
	if err != nil {
		s.logger.Errorf("Error occured while checking user existance: %v", err)
		return err
	}
	if !exists {
		s.logger.Info("Trying to delete user that doesn't exists")
		return custom_errors.ErrUserNotExists
	}

	err = s.repo.DeleteUser(ctx, userID)
	if err != nil {
		s.logger.Errorf("Error occured while deleting user: %v", err)
		return err
	}

	return nil
}

func (s *UserService) UpdateUserData(ctx context.Context, req *requests.UpdateUserRequest, userID uuid.UUID) error {
	if req == nil {
		s.logger.Errorf("request can't be nil")
		return custom_errors.ErrEmptyRequest
	}

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		s.logger.Errorf("failed to get user details: %w", err)
		return err
	}

	updateUserData := *user

	if req.Username != nil {
		updateUserData.Username = *req.Username
	}
	if req.Email != nil {
		updateUserData.Email = *req.Email
	}
	if req.Firstname != nil {
		updateUserData.Firstname = *req.Firstname
	}
	if req.Lastname != nil {
		updateUserData.Lastname = *req.Lastname
	}

	err = s.repo.UpdateUserCredentials(ctx, &updateUserData)
	if err != nil {
		s.logger.Errorf("Error updating user: %v", err)
		return err
	}

	return nil
}

func (s *UserService) GetUser(ctx context.Context, userID uuid.UUID) (*entities.User, error) {
	exists, err := s.repo.CheckIfUserExistsByID(ctx, userID)
	if err != nil {
		s.logger.Errorf("error while checking user existance %v", err)
		return nil, err
	}
	if !exists {
		s.logger.Errorln("user doesn't 'exists")
		return nil, custom_errors.ErrUserNotExists
	}

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		s.logger.Errorf("error while getting user from database %v", err)
		return nil, err
	}

	s.logger.Infof("succesfully retrieving user by ID: %s", user.ID)

	return &entities.User{
		ID:        user.ID,
		Username:  user.Username,
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (s *UserService) Login(ctx context.Context, req *requests.LoginUserRequest) (*entities.User, string, string, error) {
	// get user
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, custom_errors.ErrUserNotFound) {
			s.logger.Info("login attempt for non-existent user", zap.String("email", req.Email))
			return nil, "", "", custom_errors.ErrUserNotFound
		}

		s.logger.Errorf("failed to get user details: %w", err)
		return nil, "", "", err
	}

	// get passes
	requestPassword := req.Password
	hashedPassword := user.Password

	// password match
	match := password.CheckPasswordHash(requestPassword, hashedPassword)
	if !match {
		s.logger.Info("wrong password")
		return nil, "", "", custom_errors.ErrInvalidCredentials
	}
	// JWT
	accessToken, refreshToken, err := s.jwt.GenerateTokens(user.ID)
	if err != nil {
		s.logger.Errorf("error generating token: %v", err)
		return nil, "", "", err
	}

	// update last login
	err = s.repo.UpdateLastLogin(ctx, user.ID)
	if err != nil {
		s.logger.Errorf("error appeared while trying to login user (service layer to a repo layer): %w", err)
		return nil, "", "", err
	}

	// return
	return user, accessToken, refreshToken, nil
}
