package database

import (
	"fmt"
	"log/slog"
	"os"
	"task-tracker/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func Connect() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, name, port)

	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("Не удалось подключиться к базе данных",
			slog.String("error", err.Error()))
		os.Exit(1)
	}
	slog.Info("Успешное подключение к БД")

}

func Migrate() {
	if err := db.AutoMigrate(&models.Task{}, &models.User{}); err != nil {
		slog.Error("Ошибка миграции", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func GetDB() *gorm.DB {
	if db == nil {
		slog.Error("Попытка обращения к базе до инициализации!")
		os.Exit(1)
	}
	return db
}
