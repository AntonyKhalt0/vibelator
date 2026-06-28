package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SetupRoutes — настройка HTTP маршрутов
func SetupRoutes(router *gin.Engine) {
	calc := NewCalculator()

	// Общая ручка для вычисления выражений
	router.POST("/calculate", func(c *gin.Context) {
		var req CalculateRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		result, err := calc.Calculate(req.Expression)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, CalculateResponse{
			Expression: req.Expression,
			Result:     result,
		})
	})

	// Маршрут для health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "calculator-api"})
	})
}
