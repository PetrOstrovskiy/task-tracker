package main

import (
	"log/slog"
	"os"
	"task-tracker/internal/database"
	"task-tracker/internal/handler"
	"task-tracker/internal/repository"
	"task-tracker/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	database.Connect()
	database.Migrate()

	db := database.GetDB()

	// Инициализация зависимостей
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	taskRepo := repository.NewTaskRepository(db)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskService)

	router := gin.Default()

	router.GET("/users", userHandler.GetUsers)         // Получить всех юзеров
	router.GET("/user/:id", userHandler.GetUser)       // Получить конкретного юзера по айди
	router.POST("/user", userHandler.CreateUser)       // Создать юзера
	router.PUT("/user/:id", userHandler.UpdateUser)    // Обновить данные юзера по айди
	router.DELETE("/user/:id", userHandler.DeleteUser) // Удалить юзера

	router.GET("/tasks", taskHandler.GetTasks)         // Получить все задачи
	router.GET("/task/:id", taskHandler.GetTask)       // Получить конкретную задачу по айди
	router.POST("/task", taskHandler.CreateTask)       // Создать задачу
	router.PUT("/task/:id", taskHandler.UpdateTask)    // Обновить задачу по айди
	router.DELETE("/task/:id", taskHandler.DeleteTask) // Удалить задачу

	slog.Info("Сервер запущен на http://localhost:8080")

	router.Run(":8080")

}
