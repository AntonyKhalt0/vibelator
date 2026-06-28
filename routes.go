package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SetupRoutes — настройка HTTP маршрутов
func SetupRoutes(router *gin.Engine) {
	calc := NewCalculator()

	// Маршрут для сложения
	router.POST("/add", func(c *gin.Context) {
		var req OperationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		result := calc.Add(req.Operand1, req.Operand2)
		c.JSON(http.StatusOK, OperationResponse{
			Operand1:  req.Operand1,
			Operand2:  req.Operand2,
			Operator:  "+",
			Result:    result,
			Operation: "addition",
		})
	})

	// Маршрут для вычитания
	router.POST("/subtract", func(c *gin.Context) {
		var req OperationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		result := calc.Subtract(req.Operand1, req.Operand2)
		c.JSON(http.StatusOK, OperationResponse{
			Operand1:  req.Operand1,
			Operand2:  req.Operand2,
			Operator:  "-",
			Result:    result,
			Operation: "subtraction",
		})
	})

	// Маршрут для умножения
	router.POST("/multiply", func(c *gin.Context) {
		var req OperationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		result := calc.Multiply(req.Operand1, req.Operand2)
		c.JSON(http.StatusOK, OperationResponse{
			Operand1:  req.Operand1,
			Operand2:  req.Operand2,
			Operator:  "*",
			Result:    result,
			Operation: "multiplication",
		})
	})

	// Маршрут для деления
	router.POST("/divide", func(c *gin.Context) {
		var req OperationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		result, err := calc.Divide(req.Operand1, req.Operand2)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, OperationResponse{
			Operand1:  req.Operand1,
			Operand2:  req.Operand2,
			Operator:  "/",
			Result:    result,
			Operation: "division",
		})
	})

	// Маршрут для health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "calculator-api"})
	})
}
