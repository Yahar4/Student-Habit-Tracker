package postgres_habits

import (
	"sort"
	"time"

	"github.com/SHT/internal/entities"
)

func calculateCurrentStreak(logs []*entities.HabitLog) int {
	if len(logs) == 0 {
		return 0
	}

	sort.Slice(logs, func(i, j int) bool {
		return logs[i].LogDate.After(logs[j].LogDate)
	})

	today := time.Now().UTC().Truncate(24 * time.Hour)
	currentStreak := 0

	for i := 0; i < len(logs); i++ {
		expectedDate := today.AddDate(0, 0, -currentStreak)

		if logs[i].LogDate.Equal(expectedDate) {
			currentStreak++
		} else {
			break
		}
	}

	return currentStreak
}

func calculateLongestStreak(logs []*entities.HabitLog, currentStreak int) int {
	if len(logs) == 0 {
		return 0
	}

	sort.Slice(logs, func(i, j int) bool {
		return logs[i].LogDate.Before(logs[j].LogDate)
	})

	longestStreak := 0
	currentRun := 1

	for i := 1; i < len(logs); i++ {
		daysBetween := int(logs[i].LogDate.Sub(logs[i-1].LogDate).Hours() / 24)

		if daysBetween == 1 {
			currentRun++
		} else if daysBetween > 1 {
			if currentRun > longestStreak {
				longestStreak = currentRun
			}
			currentRun = 1
		}
	}

	if currentRun > longestStreak {
		longestStreak = currentRun
	}

	if currentStreak > longestStreak {
		return currentStreak
	}

	return longestStreak
}

func getLastCompletedDate(logs []*entities.HabitLog) *time.Time {
	if len(logs) == 0 {
		return nil
	}

	var lastDate time.Time
	for _, log := range logs {
		if log.LogDate.After(lastDate) {
			lastDate = log.LogDate
		}
	}

	return &lastDate
}
