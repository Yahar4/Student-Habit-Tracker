package routes

import (
	"github.com/SHT/internal/entities/envs"
	"github.com/SHT/internal/handlers"
	"github.com/SHT/pkg/middleware"
	"github.com/labstack/echo/v4"
)

func RegisterRoutes(api *echo.Group, uh *handlers.UserHandler, habith *handlers.HabitHandler) {
	// --- Апи группы для удобной структуры ---
	auth := api.Group("/auth")
	private := api.Group("")

	// --- Эндпоинты связанные с аутентификацией ---
	auth.POST("/register", uh.RegisterUserHandler)
	auth.POST("/login", uh.LoginUserHandler)
	auth.POST("/logout", uh.LogoutUserHandler)

	// --- Проверка того что юзер вошел в аккаунт ---
	// Обычный middleware
	private.Use(middleware.RequireToken([]byte(envs.JWTSecret)))

	// --- Приватные эндпоинты ---
	// CRUD операции
	private.DELETE("/user/:id", uh.DeleteUserHandler)
	private.PUT("/user/:id", uh.UpdateUserHandler)

	// --- Профиль ---
	private.GET("/profile", uh.GetUserProfileHandler)

	// --- Привычки ---
	// CRUD операции
	private.POST("/habits", habith.CreateHabitHandler)
	private.GET("/habits", habith.GetUserHabitsHandler)
	private.GET("/habits/dashboard/:id", habith.GetUserHabitDashboardHandler)
	private.PUT("/habits/:id", habith.UpdateHabitHandler)
	private.DELETE("/habits/:id", habith.DeleteHabitHandler)

	// Выполнение/Отмена выполнения привычки
	private.POST("/habits/:id/toggle", habith.ToggleHabitCompletionHandler)
}
