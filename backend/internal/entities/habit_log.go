package entities

import (
	"time"

	"github.com/google/uuid"
)

type HabitLog struct {
	ID        uuid.UUID  `db:"id" json:"id"`
	HabitID   uuid.UUID  `db:"habit_id" json:"habit_id"`
	LogDate   time.Time  `db:"log_date" json:"log_date"`
	Completed bool       `db:"completed" json:"completed"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at" json:"deleted_at,omitempty"`
}
