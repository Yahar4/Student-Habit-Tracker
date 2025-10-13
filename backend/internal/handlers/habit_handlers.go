package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/SHT/internal/entities/requests"
	"github.com/SHT/internal/service"
	"github.com/go-playground/validator"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type HabitHandler struct {
	habitService *service.HabitService
	logger       *zap.SugaredLogger
	validator    *validator.Validate
}

func NewHabitHandler(service *service.HabitService, logger *zap.SugaredLogger) *HabitHandler {
	return &HabitHandler{
		habitService: service,
		logger:       logger,
		validator:    validator.New(),
	}
}

func (h *HabitHandler) CreateHabitHandler(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	var req requests.CreateHabitRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
	}

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "User unathorized",
		})
	}

	req.UserID = userID

	if err := h.validator.Struct(req); err != nil {
		var validationErrors validator.ValidationErrors
		errors.As(err, &validationErrors)

		h.logger.Errorf("validation failed %s", validationErrors)

		c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})

		return validationErrors
	}

	res, err := h.habitService.CreateHabit(ctx, &req)
	if err != nil {
		h.logger.Error("error creating habit: %w", err)
		return err
	}

	return c.JSON(http.StatusCreated, res)
}

func (h *HabitHandler) GetUserHabitsHandler(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "User unathorized",
		})
	}

	res, err := h.habitService.GetUserSpecificHabits(ctx, userID)
	if err != nil {
		h.logger.Errorf("error getting user's habits: %w", err)
		return err
	}

	return c.JSON(http.StatusOK, res)
}
