package routes

import (
	"github.com/SHT/internal/entities/envs"
	"github.com/SHT/internal/handlers"
	"github.com/SHT/pkg/middleware"
	"github.com/labstack/echo/v4"
)

func RegisterRoutes(api *echo.Group, uh *handlers.UserHandler) {
	// --- Эндпоинты связанные с аутентификацией ---
	auth := api.Group("/auth")
	auth.POST("/register", uh.RegisterUserHandler)
	auth.POST("/login", uh.LoginUserHandler)
	auth.POST("/logout", uh.LogoutUserHandler)

	// --- Проверка того что юзер вошел в аккаунт ---
	private := api.Group("")
	private.Use(middleware.RequireToken([]byte(envs.JWTSecret)))

	// --- Приватные эндпоинты ---
	private.DELETE("/user/:id", uh.DeleteUserHandler)
	private.PUT("/user/:id", uh.UpdateUserHandler)
	private.GET("/profile", uh.GetUserProfileHandler)
}
