package achievements

import (
	"context"
)

type AchievementsRepository interface {
	CheckAchievementStatus(ctx context.Context, achievementStreak int) error
}
