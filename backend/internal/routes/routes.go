package routes

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(api *echo.Group) {
	api.GET("/hello", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Hello World from Student Habit Tracker API!",
			"status":  "success",
		})
	})
}
