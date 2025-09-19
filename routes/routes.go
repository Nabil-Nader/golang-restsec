package routes

import (
	"golang-restsec/controllers"
	"golang-restsec/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all application routes
func SetupRoutes() *gin.Engine {
	// Create Gin router with default middleware (logger and recovery)
	router := gin.Default()

	// Add custom middleware
	router.Use(middleware.CORSMiddleware())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"message": "Server is running",
		})
	})

	// API v1 routes group
	api := router.Group("/api/v1")
	{
		// User routes
		users := api.Group("/users")
		{
			users.GET("", controllers.GetUsers)       // GET /api/v1/users
			users.GET("/:id", controllers.GetUser)    // GET /api/v1/users/:id
			users.POST("", controllers.CreateUser)    // POST /api/v1/users
			users.PUT("/:id", controllers.UpdateUser) // PUT /api/v1/users/:id
			users.DELETE("/:id", controllers.DeleteUser) // DELETE /api/v1/users/:id
		}
	}

	return router
}