package routes

import (
	"github.com/labstack/echo/v4"
	"net/http"
)

func RegisterRoutes(api *echo.Group) {
	// Базовый маршрут для проверки работы API
	api.GET("/hello", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Hello World from Student Habit Tracker API!",
			"status":  "success",
		})
	})
}
