package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/SHT/internal/entities"
	"github.com/SHT/internal/entities/requests"
	"github.com/SHT/internal/service"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type UserHandler struct {
	userService *service.UserService
	logger      *zap.SugaredLogger
}

func NewUserHandler(service *service.UserService, logger *zap.SugaredLogger) *UserHandler {
	return &UserHandler{
		userService: service,
		logger:      logger,
	}
}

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

	res, err := h.userService.CreateUser(ctx, &req)
	if err != nil {
		h.logger.Errorf("CREATE USER ERROR: %+v\n", err)
		return err
	}

	setRefreshTokenCookie(c, res.RefreshToken)
	setAccessTokenCookie(c, res.Token)

	return c.JSON(http.StatusCreated, res)
}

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
