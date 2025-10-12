package postgres_habits

import (
	"context"
	"fmt"

	"github.com/SHT/internal/entities"
	"github.com/jmoiron/sqlx"
)

type HabitRepositryPostgres struct {
	db *sqlx.DB
}

func NewHabitRepoPostgres(database *sqlx.DB) *HabitRepositryPostgres {
	return &HabitRepositryPostgres{
		db: database,
	}
}

func (r *HabitRepositryPostgres) CreateHabit(ctx context.Context, habit *entities.Habit) error {
	query := `
		INSERT INTO habits (id, user_id, title, start_date, active, current_streak, longest_streak, last_completed, created_at, updated_at, deleted_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		habit.ID,
		habit.UserID,
		habit.Title,
		habit.StartDate,
		habit.Active,
		habit.CurrentStreak,
		habit.LongestStreak,
		habit.LastCompleted,
		habit.CreatedAt,
		habit.UpdatedAt,
		habit.DeletedAt,
	)

	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return fmt.Errorf("postgres: %w", err)
	}

	return err
}
