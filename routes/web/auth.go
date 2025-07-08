package web

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers/web"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
)

// AuthRoutes registers all web authentication routes
func AuthRoutes(router *gin.Engine,
	authService services.AuthServiceInterface,
	userService services.UserServiceInterface,
	oauthService oauth.OAuthServiceInterface,
) {
	// Initialize controller
	authController := web.NewAuthController(authService, userService)

	// Public authentication routes (no authentication required)
	auth := router.Group("/auth")
	{
		// Login routes
		auth.GET("/login", authController.ShowLoginForm)
		auth.POST("/login", authController.Login)

		// Registration routes
		auth.GET("/register", authController.ShowRegisterForm)
		auth.POST("/register", authController.Register)

		// Password reset routes
		auth.GET("/forgot-password", authController.ShowForgotPasswordForm)
		auth.POST("/forgot-password", authController.ForgotPassword)
		auth.GET("/reset-password", authController.ShowResetPasswordForm)
		auth.POST("/reset-password", authController.ResetPassword)

		// Email verification routes
		auth.GET("/verify-email", authController.VerifyEmail)
		auth.POST("/resend-verification", authController.ResendVerification)
	}

	// Protected authentication routes (authentication required)
	authProtected := router.Group("/auth")
	authProtected.Use(middleware.AuthMiddleware(oauthService))
	{
		// Profile routes
		authProtected.GET("/profile", authController.ShowProfile)
		authProtected.POST("/profile", authController.UpdateProfile)

		// Password change routes
		authProtected.GET("/change-password", authController.ShowChangePasswordForm)
		authProtected.POST("/change-password", authController.ChangePassword)

		// Logout route
		authProtected.POST("/logout", authController.Logout)
	}

	// Dashboard route (authentication required)
	dashboard := router.Group("/")
	dashboard.Use(middleware.AuthMiddleware(oauthService))
	{
		dashboard.GET("/dashboard", authController.Dashboard)
	}
}
