package service

import (
	"context"

	"github.com/SHT/internal/entities/custom_errors"
	"github.com/SHT/internal/repository/achievements"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AchievementService struct {
	repo   achievements.AchievementsRepository
	logger *zap.SugaredLogger
}

func NewAchievementService(repo achievements.AchievementsRepository, logger *zap.SugaredLogger) *AchievementService {
	return &AchievementService{
		repo:   repo,
		logger: logger,
	}
}

func (s *AchievementService) CheckAchievementRequirements(ctx context.Context, userID, achievemntID uuid.UUID) (bool, error) {
	achievement, err := s.repo.GetAchievementByID(ctx, achievemntID)
	if err != nil {
		s.logger.Errorf("unable to get achievement by id: %w", err)
		return false, custom_errors.ErrAchievementNotFound
	}

	switch achievement.Type {
	case "daily_streak":
		return false, nil
	default:
		s.logger.Warnf("unknown achievement type: %s", achievement.Type)
		return false, custom_errors.ErrInvalidAchievementType
	}

	return false, nil
}

// func (s *AchievementService) checkDailyStreak(ctx context.Context, userID, achievementID uuid.UUID) (bool, error) {
//
// }
