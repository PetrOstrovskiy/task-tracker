package models

type Task struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority int    `json:"priority"`

	AssignedTo uint `json:"assigned_to"`
	User       User `gorm:"foreignKey:AssignedTo" json:"-"`
}

var AllowedStatuses = []string{"todo", "in_progress", "done"}
var AllowedPriorities = []int{1, 2, 3, 4, 5}
