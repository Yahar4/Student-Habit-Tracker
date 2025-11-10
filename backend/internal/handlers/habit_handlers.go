package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/SHT/internal/entities/custom_errors"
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

func (h *HabitHandler) UpdateHabitHandler(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "User unathorized",
		})
	}

	habitIDStr := c.Param("id")
	habitID, err := uuid.Parse(habitIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid habit ID",
		})
	}

	var req requests.UpdateHabitRequest
	if err := c.Bind(&err); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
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

	err = h.habitService.UpdateHabitData(ctx, habitID, userID, &req)
	if err != nil {
		h.logger.Errorf("error updating user: %w", err)

		switch {
		case errors.Is(err, custom_errors.ErrHabitNotFound):
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "Habit not found",
			})
		case errors.Is(err, custom_errors.ErrAccessDenied):
			return c.JSON(http.StatusUnauthorized, map[string]string{
				"error": "You cannot change that habit",
			})
		default:
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "Internal server error",
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Habit data was successfully updated",
	})
}

func (h *HabitHandler) DeleteHabitHandler(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "User unathorized",
		})
	}

	habitIDStr := c.Param("id")
	habitID, err := uuid.Parse(habitIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid habit ID",
		})
	}

	err = h.habitService.DeleteHabit(ctx, habitID, userID)
	if err != nil {
		h.logger.Errorf("error deleting habit: %w", err)

		switch {
		case errors.Is(err, custom_errors.ErrAccessDenied):
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "You cannot change that habit",
			})
		default:
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "Internal server error",
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Habit was deleted successfully",
	})
}

func (h *HabitHandler) GetUserHabitDashboardHandler(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "User unathorized",
		})
	}

	res, err := h.habitService.GetUserDashboardData(ctx, userID)
	if err != nil {
		h.logger.Errorf("error getting user dasboard data: %w", err)

		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error",
		})
	}

	return c.JSON(http.StatusOK, res)
}

func (h *HabitHandler) ToggleHabitCompletionHandler(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "User unathorized",
		})
	}

	habitIDStr := c.Param("id")
	habitID, err := uuid.Parse(habitIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid habit ID",
		})
	}

	err = h.habitService.ToggleHabitCompletion(ctx, userID, habitID)
	if err != nil {
		h.logger.Errorf("error toggling habit as compl: %w", err)

		switch {
		case errors.Is(err, custom_errors.ErrAccessDenied):
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "You cannot change that habit",
			})
		case errors.Is(err, custom_errors.ErrHabitCreation):
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "Unable to toggle habit",
			})
		case errors.Is(err, custom_errors.ErrHabitLogNotFound):
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "Such habit seems to not exist",
			})
		default:
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "Internal server error",
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Habit completed! Congrats!",
	})
}
