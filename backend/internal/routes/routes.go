package routes

import (
	"net/http"

	"github.com/SHT/internal/handlers"
	"github.com/labstack/echo/v4"
)

func RegisterRoutes(api *echo.Group, uh *handlers.UserHandler) {
	api.GET("/hello", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Hello World from Student Habit Tracker API!",
			"status":  "success",
		})
	})

	// --- Эндпоинты связанные с аутентификацией ---
	auth := api.Group("/auth")
	auth.POST("/register", uh.RegisterUserHandler)
}
