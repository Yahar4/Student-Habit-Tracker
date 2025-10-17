package entities

import (
	"time"

	"github.com/google/uuid"
)

type Habit struct {
	ID            uuid.UUID  `json:"id" validate:"required"`
	UserID        uuid.UUID  `json:"user_id" validate:"required"`
	Title         string     `json:"title" validate:"required,max=100,min=1"`
	StartDate     time.Time  `json:"start_date" validate:"required"`
	Active        bool       `json:"active"`
	CurrentStreak int        `json:"current_streak" validate:"min=0"`
	LongestStreak int        `json:"longest_streak" validate:"min=0"`
	LastCompleted *time.Time `json:"last_completed,omitempty" validate:"omitempty"`
	CreatedAt     time.Time  `json:"created_at" validate:"required"`
	UpdatedAt     time.Time  `json:"updated_at" validate:"required"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty" validate:"omitempty"`
}

