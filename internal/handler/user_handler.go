package handler

import (
	"net/http"
	"strconv"
	"task-tracker/internal/models"
	"task-tracker/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(service service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	users, err := h.service.GetAllUsers()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Не удалось получить пользователей"})
		return
	}

	c.JSON(http.StatusOK, users)
}

func (h *UserHandler) GetUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error(), "message": "Неверный ID"})
		return
	}

	user, err := h.service.GetUserById(uint(id))

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error(), "message": "Пользователь не найден"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "message": "Ошибка записи данных"})
		return
	}

	if err := h.service.CreateNewUser(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Не удалось создать пользователя"})
		return
	}

	c.JSON(http.StatusOK, user)

}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	var data models.User
	idParam := c.Param("id")

	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error(), "message": "Неверный ID"})
		return
	}

	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "message": "Ошибка записи данных"})
		return
	}

	updateUser, err := h.service.Update(uint(id), &data)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Не удалось сохранить данные"})
		return
	}

	c.JSON(http.StatusOK, updateUser)

}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	idParam := c.Param("id")

	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error(), "message": "Неверный ID"})
		return
	}

	if err := h.service.DeleteUserById(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Не удалось удалить пользователя"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Пользователь удален"})

}
