package service

import (
	"context"
	"time"

	"github.com/SHT/internal/entities"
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
