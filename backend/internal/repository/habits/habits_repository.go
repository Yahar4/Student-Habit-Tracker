package habits

import (
	"context"

	"github.com/SHT/internal/entities"
)

type HabitRepository interface {
	CreateHabit(ctx context.Context, habit *entities.Habit) error
}
