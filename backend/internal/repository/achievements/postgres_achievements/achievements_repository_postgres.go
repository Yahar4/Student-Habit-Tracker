package postgresachievements

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type AchievementRepositoryPostgres struct {
	db *sqlx.DB
}

func NewAchievementRepoPostgres(database *sqlx.DB) *AchievementRepositoryPostgres {
	return &AchievementRepositoryPostgres{
		db: database,
	}
}

// это часть пока что заброшена
func (r *AchievementRepositoryPostgres) CheckAchievementStatus(ctx context.Context, achievementStreak int) error {
	return nil
}
