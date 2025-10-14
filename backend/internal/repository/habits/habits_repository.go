package habits

import (
	"context"

	"github.com/SHT/internal/entities"
	"github.com/google/uuid"
)

type HabitRepository interface {
	CreateHabit(ctx context.Context, habit *entities.Habit) error
	GetUserHabitsByID(ctx context.Context, userID uuid.UUID) ([]*entities.Habit, error)
	UpdateHabit(ctx context.Context, updateHabitData *entities.Habit) error
	DeleteHabit(ctx context.Context, habitID, userID uuid.UUID) error

	GetHabitByID(ctx context.Context, habitID uuid.UUID) (*entities.Habit, error)
}
