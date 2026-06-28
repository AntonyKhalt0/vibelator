package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	// Инициализация Gin роутера
	router := gin.Default()

	// Настройка маршрутов
	SetupRoutes(router)

	// Запуск сервера на порту 8080
	router.Run(":8080")
}
