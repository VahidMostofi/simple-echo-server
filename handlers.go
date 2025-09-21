package main

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
)

// User represents a user in our system
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// CreateUserRequest represents the request body for creating a user
type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

// CalculationResponse represents the calculation result
type CalculationResponse struct {
	Operation string  `json:"operation"`
	A         float64 `json:"a"`
	B         float64 `json:"b"`
	Result    float64 `json:"result"`
}

// In-memory storage for demonstration
var users = map[int]User{
	1: {ID: 1, Name: "John Doe", Email: "john@example.com"},
	2: {ID: 2, Name: "Jane Smith", Email: "jane@example.com"},
}
var nextUserID = 3

// getHome returns a welcome message
func getHome(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Welcome to the Simple Echo Server!",
		"version": "1.0.0",
	})
}

// getHealth returns the health status of the service
func getHealth(c echo.Context) error {
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
	}
	return c.JSON(http.StatusOK, response)
}

// getUserByID retrieves a user by their ID
func getUserByID(c echo.Context) error {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid user ID",
		})
	}

	user, exists := users[id]
	if !exists {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "User not found",
		})
	}

	return c.JSON(http.StatusOK, user)
}

// createUser creates a new user
func createUser(c echo.Context) error {
	var req CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	if req.Name == "" || req.Email == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Name and email are required",
		})
	}

	user := User{
		ID:    nextUserID,
		Name:  req.Name,
		Email: req.Email,
	}
	users[nextUserID] = user
	nextUserID++

	return c.JSON(http.StatusCreated, user)
}

// calculate performs basic arithmetic operations
func calculate(c echo.Context) error {
	operation := c.Param("operation")
	aParam := c.Param("a")
	bParam := c.Param("b")

	a, err := strconv.ParseFloat(aParam, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid number for parameter 'a'",
		})
	}

	b, err := strconv.ParseFloat(bParam, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid number for parameter 'b'",
		})
	}

	var result float64
	switch operation {
	case "add":
		result = a + b
	case "subtract":
		result = a - b
	case "multiply":
		result = a * b
	case "divide":
		if b == 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Division by zero is not allowed",
			})
		}
		result = a / b
	default:
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("Unsupported operation: %s. Supported operations: add, subtract, multiply, divide", operation),
		})
	}

	response := CalculationResponse{
		Operation: operation,
		A:         a,
		B:         b,
		Result:    result,
	}

	return c.JSON(http.StatusOK, response)
}
