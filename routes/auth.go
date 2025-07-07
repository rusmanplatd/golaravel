package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
)

// SetupAuthRoutes sets up authentication routes
func SetupAuthRoutes(router *gin.Engine, authController *api.AuthController, oauthService oauth.OAuthServiceInterface) {
	// Create auth route group
	authGroup := router.Group("/api/auth")

	// Apply rate limiting middleware to auth routes
	authGroup.Use(middleware.RateLimitMiddleware(100, 60)) // 100 requests per minute

	// Public routes (no authentication required)
	authGroup.POST("/register", authController.Register)
	authGroup.POST("/login", authController.Login)
	authGroup.POST("/forgot-password", authController.ForgotPassword)
	authGroup.POST("/reset-password", authController.ResetPassword)
	authGroup.POST("/verify-email", authController.VerifyEmail)
	authGroup.POST("/resend-verification", authController.ResendVerification)
	authGroup.POST("/refresh", authController.RefreshToken)

	// Protected routes (authentication required)
	protectedGroup := authGroup.Group("")
	protectedGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		protectedGroup.GET("/profile", authController.GetProfile)
		protectedGroup.PUT("/profile", authController.UpdateProfile)
		protectedGroup.POST("/change-password", authController.ChangePassword)
		protectedGroup.POST("/logout", authController.Logout)
	}

	// Admin routes (require admin role)
	adminGroup := authGroup.Group("/admin")
	adminGroup.Use(middleware.AuthMiddleware(oauthService))
	adminGroup.Use(middleware.RoleMiddleware("admin"))
	{
		// Admin-only auth endpoints can be added here
		// adminGroup.GET("/users", authController.GetAllUsers)
		// adminGroup.POST("/users/:id/activate", authController.ActivateUser)
		// adminGroup.POST("/users/:id/deactivate", authController.DeactivateUser)
	}
}
