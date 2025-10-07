package service

import (
	"errors"
	"strings"
	"task-tracker/internal/models"
	"task-tracker/internal/repository"
	"task-tracker/utils"
)

type TaskService interface {
	GetAllTasks(query repository.QueryParam) ([]models.Task, error)
	GetTasksById(id uint) (*models.Task, error)
	CreateNewTask(task *models.Task) error
	Update(id uint, data *models.Task) (*models.Task, error)
	DeleteTaskById(id uint) error
}

type taskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) GetAllTasks(query repository.QueryParam) ([]models.Task, error) {
	if query.Status != "" && !utils.ValidStatus(query.Status) {
		return nil, errors.New("Недопустимый статус")
	}

	if query.Priority != 0 && !utils.ValidPriority(query.Priority) {
		return nil, errors.New("Недопустимый приоритет")
	}
	return s.repo.GetAllTasks(query)
}

func (s *taskService) GetTasksById(id uint) (*models.Task, error) {
	return s.repo.GetTasksById(id)
}

func (s *taskService) CreateNewTask(task *models.Task) error {
	if strings.TrimSpace(task.Status) == "" {
		task.Status = "todo"
	} else if !utils.ValidStatus(task.Status) {
		return errors.New("Неверный статус")
	}

	if !utils.ValidPriority(task.Priority) {
		return errors.New("Неверный приоритет")
	}

	if strings.TrimSpace(task.Title) == "" {
		return errors.New("Не заполнено название")
	}

	return s.repo.CreateNewTask(task)
}

func (s *taskService) Update(id uint, data *models.Task) (*models.Task, error) {
	task, err := s.repo.GetTasksById(id)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(data.Title) != "" {
		task.Title = data.Title
	}

	if strings.TrimSpace(data.Status) != "" {
		if !utils.ValidStatus(data.Status) {
			return nil, errors.New("Недопустимый статус")
		}
		task.Status = data.Status
	}

	if data.Priority != 0 {
		if !utils.ValidPriority(data.Priority) {
			return nil, errors.New("Недопустимый приоритет")
		}
		task.Priority = data.Priority
	}

	if data.AssignedTo != 0 {
		task.AssignedTo = data.AssignedTo
	}
	return task, s.repo.Update(task)
}

func (s *taskService) DeleteTaskById(id uint) error {
	_, err := s.repo.GetTasksById(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteTaskById(id)

}
