package main

import (
	"log"
	"net/http"

	"todo-app/handlers"
	"todo-app/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Initialize service
	todoService := services.NewTodoService()

	// Initialize handler
	todoHandler := handlers.NewTodoHandler(todoService)
	todoHandler.RegisterRoutes(router)

	// Port & Socket methodology
	port := ":8080"

	server := &http.Server{
		Addr:    port,   // TCP socket :8080
		Handler: router, // Gin handles HTTP requests
	}

	log.Println("Server running on port 8080...")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
