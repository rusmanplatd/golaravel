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
		middleware.CSRFMiddleware(middleware.CSRFConfig{
			TokenLookup: "form:_token,header:X-CSRF-TOKEN",
			ContextKey:  "csrf_token",
			Skipper: func(c *gin.Context) bool {
				// Skip CSRF for GET requests to auth forms
				return c.Request.Method == "GET"
			},
		}),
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

	// Add convenience routes at root level (but not "/" since it's already registered)
	router.GET("/login", func(ctx *gin.Context) {
		ctx.Redirect(302, "/auth/login")
	})
	router.GET("/register", func(ctx *gin.Context) {
		ctx.Redirect(302, "/auth/register")
	})

	// Debug route to test template rendering
	router.GET("/test-template", func(ctx *gin.Context) {
		ctx.HTML(200, "auth.login", gin.H{
			"title":      "Test Template",
			"csrf_token": "test-token",
		})
	})

	// Simple HTML test without template
	router.GET("/test-simple", func(ctx *gin.Context) {
		ctx.Data(200, "text/html; charset=utf-8", []byte("<html><body><h1>Simple Test</h1></body></html>"))
	})
}
