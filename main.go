package main

import (
	"fmt"
	"log"

	"golang-restsec/config"
	"golang-restsec/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Set Gin mode based on environment
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Setup routes
	router := routes.SetupRoutes()

	// Start server
	fmt.Printf("🚀 Server starting on port %s\n", cfg.Port)
	fmt.Printf("📍 Environment: %s\n", cfg.Env)
	fmt.Println("📋 Available endpoints:")
	fmt.Println("   GET    /health")
	fmt.Println("   GET    /api/v1/users")
	fmt.Println("   GET    /api/v1/users/:id")
	fmt.Println("   POST   /api/v1/users")
	fmt.Println("   PUT    /api/v1/users/:id")
	fmt.Println("   DELETE /api/v1/users/:id")

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}