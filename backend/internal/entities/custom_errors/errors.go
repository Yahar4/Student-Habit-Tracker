package custom_errors

import "errors"

var (
	ErrUserNotExists          = errors.New("User doesn't exist'")
	ErrUsernameTaken          = errors.New("Username is taken")
	ErrEmailTaken             = errors.New("Email is taken")
	ErrUserNotFound           = errors.New("User not found")
	ErrInvalidCredentials     = errors.New("Invalid user credentials")
	ErrEmptyRequest           = errors.New("Empty request")
	ErrHabitNotFound          = errors.New("Habit not found")
	ErrAccessDenied           = errors.New("Access denied: you can only update your own habits")
	ErrHabitLogNotFound       = errors.New("Habit log not found")
	ErrHabitCreation          = errors.New("Unable to create habit log")
	ErrAchievementNotFound    = errors.New("Achievemnt not found")
	ErrInvalidAchievementType = errors.New("Invalid achievemnt type")
)
