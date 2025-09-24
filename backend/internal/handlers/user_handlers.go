package handlers

import (
	"context"
	"net/http"
	"time"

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
