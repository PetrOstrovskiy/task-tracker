package service

import (
	"errors"
	"strings"
	"task-tracker/internal/models"
	"task-tracker/internal/repository"
)

type UserService interface {
	GetAllUsers() ([]models.User, error)
	GetUserById(id uint) (*models.User, error)
	CreateNewUser(user *models.User) error
	Update(id uint, data *models.User) (*models.User, error)
	DeleteUserById(id uint) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetAllUsers() ([]models.User, error) {
	return s.repo.GetAllUsers()
}

func (s *userService) GetUserById(id uint) (*models.User, error) {
	return s.repo.GetUserById(id)
}

func (s *userService) CreateNewUser(user *models.User) error {

	if strings.TrimSpace(user.Name) == "" {
		return errors.New("Не заполнено имя пользователя")
	}

	if strings.TrimSpace(user.Email) == "" {
		return errors.New("Не заполнен Email пользователя")
	}

	return s.repo.CreateNewUser(user)
}

func (s *userService) Update(id uint, data *models.User) (*models.User, error) {
	user, err := s.repo.GetUserById(id)

	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(data.Name) != "" {
		user.Name = data.Name
	}

	if strings.TrimSpace(data.Email) != "" {
		user.Email = data.Email
	}

	return user, s.repo.Update(user)
}

func (s *userService) DeleteUserById(id uint) error {
	_, err := s.repo.GetUserById(id)

	if err != nil {
		return err
	}

	return s.repo.DeleteUserById(id)
}
