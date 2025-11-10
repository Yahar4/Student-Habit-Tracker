package entities

import (
	"time"

	"github.com/google/uuid"
)

type AchievementLog struct {
	ID            uuid.UUID `json:"id"`
	AchievementID uuid.UUID `json:"achievement_id"`
	UserID        uuid.UUID `json:"user_id"`
	LogDate       time.Time `json:"log_date"`
	Completed     bool      `json:"completed"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	DeletedAt     time.Time `json:"deleted_at"`
}
