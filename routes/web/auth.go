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

	// DEBUG: Add simple test route without middleware
	router.GET("/debug-auth", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"message": "Auth route without middleware works"})
	})

	// DEBUG: Add simple auth login route without middleware
	router.GET("/debug-auth-login", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"message": "Auth controller method works", "route": "debug-auth-login"})
	})

	// DEBUG: Test actual controller method without template rendering
	router.GET("/debug-auth-controller", func(ctx *gin.Context) {
		// Test if we can call the controller method
		ctx.JSON(200, gin.H{"message": "Testing controller access", "auth": authController != nil})
	})

	// Configure web session middleware
	sessionConfig := &middleware.WebSessionConfig{
		Name:      "golaravel_web_session",
		MaxAge:    86400 * 30, // 30 days
		Path:      "/",
		HTTPOnly:  true,
		SecretKey: "your-secret-key-here", // Should come from environment
	}

	// Apply web middleware group to all web routes
	webMiddleware := []gin.HandlerFunc{
		middleware.WebSessionMiddleware(sessionConfig),
		middleware.WebFlashMiddleware(),
		middleware.WebOldInputMiddleware(),
		middleware.WebValidationErrorsMiddleware(),
		middleware.CreateCSRFMiddleware(middleware.CSRFProtectionBasic),
	}

	// Public authentication routes (no authentication required, but use guest middleware)
	auth := router.Group("/auth")
	auth.Use(webMiddleware...)
	auth.Use(middleware.WebGuestMiddleware()) // Redirect authenticated users away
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

		// Email verification routes (don't redirect authenticated users)
		auth.GET("/verify-email", authController.VerifyEmail)
		auth.POST("/resend-verification", authController.ResendVerification)
	}

	// Protected authentication routes (authentication required)
	authProtected := router.Group("/auth")
	authProtected.Use(webMiddleware...)
	authProtected.Use(middleware.WebAuthenticationMiddleware()) // Use web auth instead of OAuth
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
	dashboard.Use(webMiddleware...)
	dashboard.Use(middleware.WebAuthenticationMiddleware()) // Use web auth instead of OAuth
	{
		dashboard.GET("/dashboard", authController.Dashboard)
	}

	// OAuth Management routes (user account)
	account := router.Group("/account")
	account.Use(webMiddleware...)
	account.Use(middleware.WebAuthenticationMiddleware())
	{
		oauthMgmt := web.NewOAuthManagementController(oauthService, userService)

		// OAuth app management
		apps := account.Group("/apps")
		{
			apps.GET("/", oauthMgmt.Index)
			apps.GET("/:client_id", oauthMgmt.Show)
			apps.POST("/:client_id/revoke", oauthMgmt.Revoke)
			apps.POST("/:client_id/permissions", oauthMgmt.UpdatePermissions)
			apps.GET("/stats", oauthMgmt.GetStats)
		}

		// Token management
		tokens := account.Group("/tokens")
		{
			tokens.POST("/:token_id/revoke", oauthMgmt.RevokeToken)
		}
	}

	// Device authorization route (authentication required)
	device := router.Group("/device")
	device.Use(webMiddleware...)
	device.Use(middleware.WebAuthenticationMiddleware())
	{
		device.GET("/", func(ctx *gin.Context) {
			ctx.HTML(200, "oauth/device.html", gin.H{
				"title": "Device Authorization",
			})
		})
	}

	// Add convenience routes at root level (but not "/" since it's already registered)
	router.GET("/login", func(ctx *gin.Context) {
		ctx.Redirect(302, "/auth/login")
	})
	router.GET("/register", func(ctx *gin.Context) {
		ctx.Redirect(302, "/auth/register")
	})

	// Debug route to test template rendering
	router.GET("/test-template", func(ctx *gin.Context) {
		ctx.HTML(200, "simple-test", gin.H{
			"title":       "Template Inheritance Test",
			"appName":     "GoLaravel",
			"currentTime": "2025-07-09 21:04:00",
		})
	})

	// Simple HTML test without template
	router.GET("/test-simple", func(ctx *gin.Context) {
		ctx.Data(200, "text/html; charset=utf-8", []byte("<html><body><h1>Simple Test</h1></body></html>"))
	})
}
