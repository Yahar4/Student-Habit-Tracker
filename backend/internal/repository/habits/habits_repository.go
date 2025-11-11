package habits

import (
	"context"
	"time"

	"github.com/SHT/internal/entities"
	"github.com/google/uuid"
)

type HabitRepository interface {
	// CRUD
	CreateHabit(ctx context.Context, habit *entities.Habit) error
	GetUserHabitsByID(ctx context.Context, userID uuid.UUID) ([]*entities.Habit, error)
	UpdateHabit(ctx context.Context, updateHabitData *entities.Habit) error
	DeleteHabit(ctx context.Context, habitID uuid.UUID) error

	// Main Logic
	CreateHabitLog(ctx context.Context, habitID, userID uuid.UUID, date time.Time) error
	DeleteHabitLog(ctx context.Context, habitID uuid.UUID, date time.Time) error
	GetFullHabitLog(ctx context.Context, userID uuid.UUID) ([]*entities.HabitLog, error)
	GetHabitLogByDate(ctx context.Context, habitID uuid.UUID, date time.Time) (*entities.HabitLog, error)
	UpdateHabitStreak(ctx context.Context, habitID uuid.UUID) error
	GetHabitLogsByPeriod(ctx context.Context, habitID uuid.UUID, from, to time.Time) ([]*entities.HabitLog, error)

	// Utils
	GetHabitByID(ctx context.Context, habitID uuid.UUID) (*entities.Habit, error)
}
