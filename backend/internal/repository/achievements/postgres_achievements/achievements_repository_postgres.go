package postgresachievements

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/SHT/internal/entities"
	"github.com/google/uuid"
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

func (r *AchievementRepositoryPostgres) GetAchievementByID(ctx context.Context, achievementID uuid.UUID) (*entities.Achievement, error) {
	query := `
		SELECT * FROM achievements
		WHERE id = $1	
		AND deleted_at IS NULL
	`

	var achv entities.Achievement
	err := r.db.QueryRowContext(ctx, query, achievementID).Scan(
		&achv.ID,
		&achv.Title,
		&achv.Description,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("achievement not found: %w", err)
		}

		return nil, fmt.Errorf("failed to get achievement: %w", err)
	}

	return &achv, nil
}
