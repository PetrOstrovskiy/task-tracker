package repository

import (
	"task-tracker/internal/models"

	"gorm.io/gorm"
)

type QueryParam struct {
	Title      string
	Status     string
	Priority   int
	AssignedTo uint
}

type TaskRepository interface {
	GetAllTasks(filter QueryParam) ([]models.Task, error)
	GetTasksById(id uint) (*models.Task, error)
	CreateNewTask(task *models.Task) error
	Update(task *models.Task) error
	DeleteTaskById(id uint) error
}

type taskRepo struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepo{db: db}
}

func (r *taskRepo) GetAllTasks(filter QueryParam) ([]models.Task, error) {
	var tasks []models.Task
	query := r.db

	if filter.Title != "" {
		query = query.Where("title ILIKE ?", "%"+filter.Title+"%")
	}

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if filter.Priority != 0 {
		query = query.Where("priority = ?", filter.Priority)
	}

	if filter.AssignedTo != 0 {
		query = query.Where("assigned_to = ?", filter.AssignedTo)
	}

	if err := r.db.Find(&tasks).Error; err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *taskRepo) GetTasksById(id uint) (*models.Task, error) {
	var task models.Task

	if err := r.db.First(&task, id).Error; err != nil {
		return nil, err
	}

	return &task, nil
}

func (r *taskRepo) CreateNewTask(task *models.Task) error {
	return r.db.Create(task).Error
}

func (r *taskRepo) Update(task *models.Task) error {
	return r.db.Save(task).Error
}

func (r *taskRepo) DeleteTaskById(id uint) error {
	var task models.Task

	return r.db.Delete(&task, id).Error
}
