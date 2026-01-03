package routes

import (
	"base-api-golang/controllers"
	"base-api-golang/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, authController *controllers.AuthController, userController *controllers.UserController) {
	// Global Middleware
	r.Use(middleware.CORS())

	// Root API Group
	api := r.Group("/api")
	{
		// --- Public Routes ---
		auth := api.Group("/auth")
		{
			auth.POST("/register", authController.Register)
			auth.POST("/login", authController.Login)
		}

		// --- Protected Routes (Perlu Login) ---
		v1 := api.Group("/v1")
		v1.Use(middleware.AuthMiddleware()) // Gunakan JWT Middleware di sini
		{
			// User Management
			userRoutes := v1.Group("/users")
			{
				userRoutes.GET("/", userController.GetUsers) // Endpoint untuk Datatable (Pagination)
				userRoutes.GET("/profile", userController.GetProfile)
			}
		}
	}
}
