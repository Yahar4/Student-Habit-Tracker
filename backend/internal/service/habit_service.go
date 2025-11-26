package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/SHT/internal/entities"
	"github.com/SHT/internal/entities/custom_errors"
	"github.com/SHT/internal/entities/requests"
	"github.com/SHT/internal/repository/habits"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type HabitService struct {
	repo   habits.HabitRepository
	logger *zap.SugaredLogger
}

func NewHabitService(repo habits.HabitRepository, logger *zap.SugaredLogger) *HabitService {
	return &HabitService{
		repo:   repo,
		logger: logger,
	}
}

func (s *HabitService) CreateHabit(ctx context.Context, req *requests.CreateHabitRequest) (*requests.CreateHabitResponse, error) {
	active := req.Active
	if !req.Active && req.StartDate.IsZero() {
		active = true
	}

	habitID := uuid.New()

	habit := &entities.Habit{
		ID:        habitID,
		UserID:    req.UserID,
		Title:     req.Title,
		StartDate: time.Now(),
		Active:    active,

		CurrentStreak: 0,
		LongestStreak: 0,
		LastCompleted: nil,

		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		DeletedAt: nil,
	}

	err := s.repo.CreateHabit(ctx, habit)
	if err != nil {
		s.logger.Error("error appeared while creating a habit: %w", err)
		return nil, err
	}

	return &requests.CreateHabitResponse{
		ID:      habitID,
		Message: "Habit created successfully",
	}, nil
}

// TODO: скорее всего придется переименовать некоторые функции в угоду читаемости
// IDEA: думаю что этот функционал будет привязан уже к пользовательскому дэшборду
func (s *HabitService) GetUserSpecificHabits(ctx context.Context, userID uuid.UUID) (*requests.GetUserHabitsResponse, error) {
	habits, err := s.repo.GetUserHabitsByID(ctx, userID)
	if err != nil {
		s.logger.Errorf("error while getting specific user's habits: %w", err)
		return nil, err
	}

	return &requests.GetUserHabitsResponse{
		HabitsList: habits,
	}, nil
}

func (s *HabitService) UpdateHabitData(ctx context.Context, habitID uuid.UUID, userID uuid.UUID, req *requests.UpdateHabitRequest) error {
	habit, err := s.repo.GetHabitByID(ctx, habitID)
	if err != nil {
		s.logger.Errorf("error while getting habit: %w", err)
		return err
	}

	if habit.UserID != userID {
		s.logger.Info("user trying to update not his habit")
		return custom_errors.ErrAccessDenied
	}

	updateHabitData := *habit

	if req.Title != nil {
		updateHabitData.Title = *req.Title
	}
	if req.Active != nil {
		updateHabitData.Active = *req.Active
	}

	err = s.repo.UpdateHabit(ctx, &updateHabitData)
	if err != nil {
		s.logger.Errorf("error updating ORDER BY created_at DESC habit: %w", err)
		return err
	}

	return nil
}

func (s *HabitService) DeleteHabit(ctx context.Context, habitID uuid.UUID, userID uuid.UUID) error {
	habit, err := s.repo.GetHabitByID(ctx, habitID)
	if err != nil {
		s.logger.Errorf("error while getting habit: %w", err)
		return err
	}

	if habit.UserID != userID {
		s.logger.Info("user trying to update not his habit")
		return custom_errors.ErrAccessDenied
	}

	return s.repo.DeleteHabit(ctx, habitID)
}

func (s *HabitService) GetUserDashboardData(ctx context.Context, userID uuid.UUID) (*requests.GetUserDashboardResponse, error) {
	logs, err := s.repo.GetFullHabitLog(ctx, userID)
	if err != nil {
		s.logger.Errorf("error while extracting user data: %v", err)
		return nil, err
	}

	heatmapData := make(map[string]int)
	uniqueDays := make(map[string]bool)

	// Фильтруем только completed привычки и формируем heatmap
	for _, log := range logs {
		if log.Completed {
			dateKey := log.LogDate.Format("2006-01-02")
			heatmapData[dateKey]++
			uniqueDays[dateKey] = true
		}
	}

	stats := s.calculateDashboardStats(heatmapData, uniqueDays, len(logs))

	return &requests.GetUserDashboardResponse{
		Heatmap: heatmapData,
		Stats:   stats,
		Year:    time.Now().Year(),
	}, nil
}

func (s *HabitService) ToggleHabitCompletion(ctx context.Context, userID uuid.UUID, habitID uuid.UUID) error {
	habit, err := s.repo.GetHabitByID(ctx, habitID)
	if err != nil {
		s.logger.Errorf("error while getting habit: %w", err)
		return err
	}

	if habit.UserID != userID {
		s.logger.Info("user trying to update not his habit")
		return custom_errors.ErrAccessDenied
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)

	existingLog, err := s.repo.GetHabitLogByDate(ctx, userID, today)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = s.repo.CreateHabitLog(ctx, habitID, userID, today)
			if err != nil {
				s.logger.Errorf("error creating habit log: %v", err)
				return custom_errors.ErrHabitCreation
			}
		} else {
			s.logger.Errorf("error retrieving habit log: %v", err)
			return custom_errors.ErrHabitLogNotFound
		}
	} else {
		err = s.repo.DeleteHabitLog(ctx, habitID, today)
		if err != nil {
			s.logger.Errorf("error deleting habit log: %v", err)
			return err
		}
	}

	if existingLog != nil {
		err = s.repo.DeleteHabitLog(ctx, habitID, today)
		if err != nil {
			s.logger.Errorf("error deleting habit log: %w", err)
			return err
		}
	} else {
		err = s.repo.CreateHabitLog(ctx, habitID, userID, today)
		if err != nil {
			s.logger.Errorf("error creating habit log: %w", err)
			return err
		}
	}

	return s.repo.UpdateHabitStreak(ctx, habitID)
}

func (s *HabitService) calculateDashboardStats(heatmapData map[string]int, uniqueDays map[string]bool, totalLogs int) requests.DashboardStats {
	stats := requests.DashboardStats{
		TotalCompletions: totalLogs,
		TotalDays:        len(uniqueDays),
		CurrentStreak:    s.calculateCurrentStreak(uniqueDays),
	}

	return stats
}

func (s *HabitService) calculateCurrentStreak(uniqueDays map[string]bool) int {
	currentStreak := 0
	currentDate := time.Now()

	for {
		dateKey := currentDate.Format("2006-01-02")
		if uniqueDays[dateKey] {
			currentStreak++
			currentDate = currentDate.AddDate(0, 0, -1)
		} else {
			break
		}

		if currentStreak > 365 {
			break
		}
	}

	return currentStreak
}
