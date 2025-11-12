package achievements

import (
	"context"

	"github.com/SHT/internal/entities"
	"github.com/google/uuid"
)

type AchievementsRepository interface {
	GetAchievementByID(ctx context.Context, achievementID uuid.UUID) (*entities.Achievement, error)
}
