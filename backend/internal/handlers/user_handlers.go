package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/SHT/internal/entities"
	"github.com/SHT/internal/entities/requests"
	"github.com/SHT/internal/service"
	"github.com/go-playground/validator"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type UserHandler struct {
	userService *service.UserService
	logger      *zap.SugaredLogger
	validator   *validator.Validate
}

func NewUserHandler(service *service.UserService, logger *zap.SugaredLogger) *UserHandler {
	return &UserHandler{
		userService: service,
		logger:      logger,
		validator:   validator.New(),
	}
}

// RegisterUserHandler godoc
// @Summary Register a new user
// @Description Create a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param request body requests.CreateUserRequest true "User registration data"
// @Success 201 {object} map[string]interface{} "User created successfully"
// @Failure 400 {object} map[string]string "Invalid request body"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /auth/register [post]
func (h *UserHandler) RegisterUserHandler(c echo.Context) error {
	// 5 секундный таймаут
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	var req requests.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
	}

	if err := h.validator.Struct(req); err != nil {
		var validationErrors validator.ValidationErrors
		errors.As(err, &validationErrors)

		h.logger.Errorf("validation failed %s", validationErrors)

		c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})

		return validationErrors
	}

	res, err := h.userService.CreateUser(ctx, &req)
	if err != nil {
		h.logger.Errorf("CREATE USER ERROR: %+v\n", err)
		return err
	}

	setRefreshTokenCookie(c, res.RefreshToken)
	setAccessTokenCookie(c, res.Token)

	return c.JSON(http.StatusCreated, res)
}

// LoginUserHandler godoc
// @Summary User login
// @Description Authenticate user and return tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param request body requests.LoginUserRequest true "Login credentials"
// @Success 200 {object} map[string]interface{} "Login successful"
// @Failure 400 {object} map[string]string "Invalid credentials"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /auth/login [post]
func (h *UserHandler) LoginUserHandler(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	var req requests.LoginUserRequest
	if err := c.Bind(&req); err != nil {
		h.logger.Errorf("Error parsing the data to a req var: %v", err)

		c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error",
		})

		return err
	}

	if err := h.validator.Struct(req); err != nil {
		var validationError validator.ValidationErrors
		errors.As(err, &validationError)

		h.logger.Errorf("validation failed %s", validationError)

		c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})

		return validationError
	}

	user, accessToken, refreshToken, err := h.userService.Login(ctx, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, map[string]string{
			"message": "password or email is incorrect",
		})

		return err
	}

	setRefreshTokenCookie(c, refreshToken)
	setAccessTokenCookie(c, accessToken)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"user": map[string]interface{}{
			"id":         user.ID,
			"email":      user.Email,
			"username":   user.Username,
			"first_name": user.Firstname,
			"last_name":  user.Lastname,
			"created_at": user.CreatedAt.Format(time.RFC3339),
		},
		"token":         accessToken,
		"refresh_token": refreshToken,
	})

}

// DeleteUserHandler godoc
// @Summary Delete user account
// @Description Delete user account by ID (requires authentication)
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Security ApiKeyAuth
// @Success 200 {object} map[string]string "User deleted successfully"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /user/{id} [delete]
func (h *UserHandler) DeleteUserHandler(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	userIDStr := c.Param("id")
	userID, _ := uuid.Parse(userIDStr)

	err := h.userService.DeleteUser(ctx, userID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Your account was successfully deleted",
	})
}

// GetUserProfileHandler godoc
// @Summary Get user profile
// @Description Get current user profile information (requires authentication)
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} entities.Profile "User profile data"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "User not found"
// @Router /profile [get]
func (h *UserHandler) GetUserProfileHandler(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "User unathorized",
		})
	}

	user, err := h.userService.GetUser(ctx, userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "user not exists",
		})
	}

	resp := entities.Profile{
		ID:        user.ID,
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	return c.JSON(http.StatusOK, resp)
}

// UpdateUserHandler godoc
// @Summary Update user profile
// @Description Update current user profile information
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]string "User credentials were successfully updated"
// @Failure 400 {object} map[string]string "Invalid user ID format"
// @Failure 400 {object} map[string]string "Invalid data"
// @Failure 400 {object} map[string]string "Invalid request body"
// @Router /user/:id [put]
func (h *UserHandler) UpdateUserHandler(c echo.Context) error {
	idStr := c.Param("id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "Invalid user ID format",
		})
	}

	var req requests.UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "Invalid data",
		})
	}

	if err := h.validator.Struct(req); err != nil {
		var validationError validator.ValidationErrors
		errors.As(err, &validationError)

		h.logger.Errorf("validation failed %s", validationError)

		c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})

		return validationError
	}

	err = h.userService.UpdateUserData(c.Request().Context(), &req, userID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "User credentials were successfully updated",
	})
}

// LogoutUserHandler godoc
// @Summary Logout user
// @Description Logout current user using cookies
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]string "logout successful"
// @Router /auth/logout [post]
func (h *UserHandler) LogoutUserHandler(c echo.Context) error {
	if _, ok := c.Get("sessionID").(string); ok {
		deleteCookie(c, "access_token")
		deleteCookie(c, "refresh_token")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "logout successful",
	})
}
