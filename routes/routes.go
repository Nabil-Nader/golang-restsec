package routes

import (
	"golang-restsec/internal/controller"
	"golang-restsec/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all application routes with dependency injection
func SetupRoutes(userController *controller.UserController, addressController *controller.AddressController) *gin.Engine {
	// Create Gin router with default middleware (logger and recovery)
	router := gin.Default()

	// Add custom middleware
	router.Use(middleware.CORSMiddleware())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Server is running",
			"version": "2.0.0",
		})
	})

	// API v1 routes group
	api := router.Group("/api/v1")
	{
		// User routes
		users := api.Group("/users")
		{
			users.GET("", userController.GetUsers)                                    // GET /api/v1/users
			users.GET("/:id", userController.GetUser)                                 // GET /api/v1/users/:id
			users.POST("", userController.CreateUser)                                 // POST /api/v1/users
			users.PUT("/:id", userController.UpdateUser)                              // PUT /api/v1/users/:id
			users.DELETE("/:id", userController.DeleteUser)                           // DELETE /api/v1/users/:id
			
			// User address routes
			users.GET("/:user_id/addresses", addressController.GetUserAddresses)      // GET /api/v1/users/:user_id/addresses
			users.GET("/:user_id/addresses/default", addressController.GetDefaultAddress) // GET /api/v1/users/:user_id/addresses/default
			users.PUT("/:user_id/addresses/:address_id/default", addressController.SetDefaultAddress) // PUT /api/v1/users/:user_id/addresses/:address_id/default
		}

		// Address routes
		addresses := api.Group("/addresses")
		{
			addresses.GET("", addressController.GetAddresses)       // GET /api/v1/addresses
			addresses.GET("/:id", addressController.GetAddress)     // GET /api/v1/addresses/:id
			addresses.POST("", addressController.CreateAddress)     // POST /api/v1/addresses
			addresses.PUT("/:id", addressController.UpdateAddress)  // PUT /api/v1/addresses/:id
			addresses.DELETE("/:id", addressController.DeleteAddress) // DELETE /api/v1/addresses/:id
		}
	}

	return router
}