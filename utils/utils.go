package utils

import "task-tracker/internal/models"

func ValidStatus(status string) bool {
	for _, s := range models.AllowedStatuses {
		if status == s {
			return true
		}
	}
	return false
}

func ValidPriority(priority int) bool {
	for _, p := range models.AllowedPriorities {
		if priority == p {
			return true
		}
	}
	return false
}
