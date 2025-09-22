package entities

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID  `json:"id" validate:"required,uuid4"`
	Username  string     `json:"username" validate:"required,min=3,max=50"`
	Email     string     `json:"email" validate:"required,email"`
	Firstname string     `json:"first_name" validate:"omitempty,max=100"`
	Lastname  string     `json:"last_name" validate:"omitempty,max=100"`
	Password  string     `json:"password" validate:"required,min=8,max=72"`
	CreatedAt time.Time  `json:"created_at" validate:"required"`
	UpdatedAt *time.Time `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}
