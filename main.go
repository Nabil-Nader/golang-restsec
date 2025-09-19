package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"golang-restsec/config"
	"golang-restsec/internal/controller"
	"golang-restsec/internal/database"
	"golang-restsec/internal/repository"
	"golang-restsec/internal/service"
	"golang-restsec/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Set Gin mode based on environment
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize database
	if err := database.InitDatabase(cfg); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Setup dependency injection
	db := database.GetDB()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	addressRepo := repository.NewAddressRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo)
	addressService := service.NewAddressService(addressRepo, userRepo)

	// Initialize controllers
	userController := controller.NewUserController(userService)
	addressController := controller.NewAddressController(addressService)

	// Setup routes with dependency injection
	router := routes.SetupRoutes(userController, addressController)

	// Graceful shutdown
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c

		fmt.Println("\n🛑 Shutting down server...")
		if err := database.CloseDatabase(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
		fmt.Println("✅ Server shutdown complete")
		os.Exit(0)
	}()

	// Start server
	fmt.Printf("🚀 Server starting on port %s\n", cfg.Server.Port)
	fmt.Printf("📍 Environment: %s\n", cfg.Server.Env)
	fmt.Printf("🗄️  Database: %s@%s:%s/%s\n", cfg.Database.User, cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)
	fmt.Println("📋 Available endpoints:")
	fmt.Println("   GET    /health")
	fmt.Println("   📊 User Management:")
	fmt.Println("   GET    /api/v1/users")
	fmt.Println("   GET    /api/v1/users/:id")
	fmt.Println("   POST   /api/v1/users")
	fmt.Println("   PUT    /api/v1/users/:id")
	fmt.Println("   DELETE /api/v1/users/:id")
	fmt.Println("   🏠 Address Management:")
	fmt.Println("   GET    /api/v1/addresses")
	fmt.Println("   GET    /api/v1/addresses/:id")
	fmt.Println("   POST   /api/v1/addresses")
	fmt.Println("   PUT    /api/v1/addresses/:id")
	fmt.Println("   DELETE /api/v1/addresses/:id")
	fmt.Println("   GET    /api/v1/users/:user_id/addresses")
	fmt.Println("   GET    /api/v1/users/:user_id/addresses/default")
	fmt.Println("   PUT    /api/v1/users/:user_id/addresses/:address_id/default")

	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}