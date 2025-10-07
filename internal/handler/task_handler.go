package handler

import (
	"net/http"
	"strconv"
	"task-tracker/internal/models"
	"task-tracker/internal/repository"
	"task-tracker/internal/service"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	service service.TaskService
}

func NewTaskHandler(service service.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

func (h *TaskHandler) GetTasks(c *gin.Context) {
	var query repository.QueryParam

	query.Title = c.Query("title")
	query.Status = c.Query("status")

	if priorityStr := c.Query("priority"); priorityStr != "" {
		if priority, err := strconv.Atoi(priorityStr); err == nil {
			query.Priority = priority
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат приоритета"})
			return
		}
	}

	if assignedStr := c.Query("assigned_to"); assignedStr != "" {
		if assigned_to, err := strconv.ParseUint(assignedStr, 10, 64); err == nil {
			query.AssignedTo = uint(assigned_to)
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid assigned_to"})
			return
		}
	}

	tasks, err := h.service.GetAllTasks(query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func (h *TaskHandler) GetTask(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error(), "message": "Неверный ID"})
		return
	}

	c.JSON(http.StatusOK, id)
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	var task models.Task

	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "message": "Ошибка записи данных"})
		return
	}

	if err := h.service.CreateNewTask(&task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Не удалось создать задачу"})
		return
	}

	c.JSON(http.StatusOK, task)

}

func (h *TaskHandler) UpdateTask(c *gin.Context) {
	var data models.Task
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

	updateTask, err := h.service.Update(uint(id), &data)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Не удалось сохранить данные"})
		return
	}

	c.JSON(http.StatusOK, updateTask)
}

func (h *TaskHandler) DeleteTask(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error(), "message": "Задача не найдена"})
		return
	}

	if err := h.service.DeleteTaskById(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Не удалось удалить задачу"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Задача удалена"})

}
