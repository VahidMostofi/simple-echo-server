package main

import (
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Create Echo instance
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Routes
	e.GET("/", getHome)
	e.GET("/health", getHealth)
	e.GET("/users/:id", getUserByID)
	e.POST("/users", createUser)
	e.GET("/calculate/:operation/:a/:b", calculate)

	// Start server
	log.Println("Starting server on :8080")
	e.Logger.Fatal(e.Start(":8080"))
}
