package postgres_habits

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SHT/internal/entities"
	"github.com/SHT/internal/entities/custom_errors"
	"github.com/google/uuid"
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

func (r *HabitRepositryPostgres) GetUserHabitsByID(ctx context.Context, userID uuid.UUID) ([]*entities.Habit, error) {
	var habits []*entities.Habit

	query := `
        SELECT 
            id, user_id, title, start_date, active,
            current_streak, longest_streak, last_completed,
            created_at, updated_at, deleted_at
        FROM habits 
        WHERE user_id = $1 
            AND deleted_at IS NULL
        ORDER BY created_at DESC
    `

	err := r.db.SelectContext(ctx, &habits, query, userID)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		return nil, fmt.Errorf("postgres: %w", err)
	}

	return habits, nil
}

func (r *HabitRepositryPostgres) UpdateHabit(ctx context.Context, updateHabitData *entities.Habit) error {
	query := `
        UPDATE habits 
        SET title = $1, active = $2, updated_at = $3
        WHERE id = $4 AND deleted_at IS NULL
    `

	_, err := r.db.ExecContext(ctx, query, updateHabitData.Title, updateHabitData.Active, time.Now(), updateHabitData.ID)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("postgres: %w", err)
	}

	return nil
}

func (r *HabitRepositryPostgres) DeleteHabit(ctx context.Context, habitID uuid.UUID) error {
	query := `
        UPDATE habits 
        SET 
            deleted_at = $1,
            updated_at = $2,
            active = false
        WHERE id = $3 
            AND deleted_at IS NULL
    `

	result, err := r.db.ExecContext(
		ctx,
		query,
		time.Now(),
		time.Now(),
		habitID,
	)

	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("postgres: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("habit not found")
	}

	return nil
}

func (r *HabitRepositryPostgres) CreateHabitLog(ctx context.Context, habitID, userID uuid.UUID, date time.Time) error {
	query := `
		INSERT INTO habit_logs (habit_id, user_id, log_date, completed)
		VALUES ($1, $2, $3, true)
		ON CONFLICT (habit_id, log_date) 
		DO UPDATE SET 
			completed = EXCLUDED.completed,
			updated_at = NOW(),
			deleted_at = NULL
	`

	_, err := r.db.ExecContext(ctx, query, habitID, userID, date)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return fmt.Errorf("postgres: %w", err)
	}

	return nil
}

func (r *HabitRepositryPostgres) DeleteHabitLog(ctx context.Context, habitID uuid.UUID, date time.Time) error {
	query := `
		UPDATE habit_logs 
		SET deleted_at = NOW(), updated_at = NOW()
		WHERE habit_id = $1 
			AND log_date = $2 
			AND deleted_at IS NULL
	`

	res, err := r.db.ExecContext(ctx, query, habitID, date)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return fmt.Errorf("postgres: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return custom_errors.ErrHabitLogNotFound
	}

	return nil
}

func (r *HabitRepositryPostgres) GetFullHabitLog(ctx context.Context, userID uuid.UUID) ([]*entities.HabitLog, error) {
	var logs []*entities.HabitLog

	query := `
        SELECT * FROM habit_logs 
        WHERE user_id = $1 
        AND deleted_at IS NULL 
        AND log_date >= CURRENT_DATE - INTERVAL '1 year'
        ORDER BY log_date ASC
    `

	err := r.db.SelectContext(ctx, &logs, query, userID)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("postgres: failed to get habit logs for last year: %w", err)
	}

	return logs, nil
}

func (r *HabitRepositryPostgres) GetHabitLogByDate(ctx context.Context, habitID uuid.UUID, date time.Time) (*entities.HabitLog, error) {
	var log entities.HabitLog

	query := `
		SELECT * FROM habit_logs
		WHERE habit_id = $1
			AND log_date = $2
			AND deleted_at IS NULL
	`

	err := r.db.GetContext(ctx, &log, query, habitID, date)
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}

	return &log, nil
}

func (r *HabitRepositryPostgres) UpdateHabitStreak(ctx context.Context, habitID uuid.UUID) error {
	from := time.Now().UTC().AddDate(0, 0, -60)
	to := time.Now().UTC()

	logs, err := r.GetHabitLogsByPeriod(ctx, habitID, from, to)
	if err != nil {
		return fmt.Errorf("failed to get habit logs: %w", err)
	}

	currentStreak := calculateCurrentStreak(logs)
	longestStreak := calculateLongestStreak(logs, currentStreak)
	lastCompleted := getLastCompletedDate(logs)

	query := `
        UPDATE habits 
        SET 
            current_streak = $1, 
            longest_streak = $2, 
            last_completed = $3, 
            updated_at = $4
        WHERE id = $5
    `

	result, err := r.db.ExecContext(
		ctx,
		query,
		currentStreak,
		longestStreak,
		lastCompleted,
		time.Now(),
		habitID,
	)

	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("postgres: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("habit not found")
	}

	return nil
}

func (r *HabitRepositryPostgres) GetHabitLogsByPeriod(ctx context.Context, habitID uuid.UUID, from, to time.Time) ([]*entities.HabitLog, error) {
	var logs []*entities.HabitLog

	query := `
        SELECT id, habit_id, log_date, completed, created_at, updated_at
        FROM habit_logs 
        WHERE habit_id = $1 
            AND log_date BETWEEN $2 AND $3
            AND deleted_at IS NULL
        ORDER BY log_date DESC
    `

	err := r.db.SelectContext(ctx, &logs, query, habitID, from, to)
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}

	return logs, nil
}

func (r *HabitRepositryPostgres) GetHabitByID(ctx context.Context, habitID uuid.UUID) (*entities.Habit, error) {
	var habit entities.Habit

	query := `
		SELECT id, user_id, title, start_date, active, current_streak, longest_streak, last_completed, created_at, updated_at, deleted_at
		FROM habits
		WHERE id = $1 AND deleted_at IS NULL
	`

	err := r.db.QueryRowContext(ctx, query, habitID).Scan(
		&habit.ID,
		&habit.UserID,
		&habit.Title,
		&habit.StartDate,
		&habit.Active,
		&habit.CurrentStreak,
		&habit.LongestStreak,
		&habit.LastCompleted,
		&habit.CreatedAt,
		&habit.UpdatedAt,
		&habit.DeletedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, custom_errors.ErrHabitNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan habit: %w", err)
	}

	return &habit, err
}
