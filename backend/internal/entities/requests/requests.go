package requests

import (
	"time"

	"github.com/SHT/internal/entities"
	"github.com/google/uuid"
)

type CreateUserRequest struct {
	Username  string `json:"username" validate:"required,min=3,max=50"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	Firstname string `json:"first_name" validate:"omitempty,max=100"`
	Lastname  string `json:"last_name" validate:"omitempty,max=100"`
}

type CreateUserResponse struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	CreatedAt    time.Time `json:"created_at"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
}

type LoginUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UpdateUserRequest struct {
	Username  *string `json:"username,omitempty" validate:"omitempty,min=3,max=50"`
	Email     *string `json:"email,omitempty" validate:"omitempty,email"`
	Firstname *string `json:"firstname,omitempty" validate:"omitempty,max=100"`
	Lastname  *string `json:"lastname,omitempty" validate:"omitempty,max=100"`
	AvatarURL *string `json:"avatar_url" validate:"omitempty"`
	Bio       *string `json:"bio" validate:"omitempty"`
}

type CreateHabitRequest struct {
	UserID    uuid.UUID `json:"user_id"`
	Title     string    `json:"title"`
	StartDate time.Time `json:"start_date"`
	Active    bool      `json:"active"`
}

type CreateHabitResponse struct {
	ID      uuid.UUID `json:"id"`
	Message string    `json:"message"`
}

type GetUserHabitsResponse struct {
	HabitsList []*entities.Habit `json:"habits_list"`
}

type GetUserHabitLogResponse struct {
	HabitLogsList []*entities.HabitLog `json:"habits_log_list"`
}

type GetUserDashboardResponse struct {
	Heatmap map[string]int `json:"heatmap"`
	Stats   DashboardStats `json:"stats"`
	Year    int            `json:"year"`
}

type DashboardStats struct {
	TotalCompletions int `json:"total_completions"`
	TotalDays        int `json:"total_days"`
	CurrentStreak    int `json:"current_streak"`
}

type UpdateHabitRequest struct {
	Title  *string `json:"title,omitempty" validate:"omitempty,min=1,max=100"`
	Active *bool   `json:"active,omitempty"`
}
