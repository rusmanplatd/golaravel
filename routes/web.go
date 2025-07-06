package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/controllers/web"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// RegisterWebRoutes registers all web routes
func RegisterWebRoutes(
	r *router.Router,
	tenantService services.TenantServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	authService services.AuthServiceInterface,
	oauthService oauth.OAuthServiceInterface,
) {
	// Register web middleware first
	RegisterWebMiddleware(r, oauthService)

	// Web routes
	r.GET("/", func(c *gin.Context) {
		// Use Blade template engine
		templateData := gin.H{
			"title":           "Welcome to GoLaravel",
			"IsAuthenticated": c.GetBool("is_authenticated"),
			"CSRFToken":       c.GetString("csrf_token"),
		}

		// Try to render with Blade engine first
		c.HTML(200, "welcome", templateData)
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"message": "GoLaravel is running",
		})
	})

	// Register authentication routes
	RegisterWebAuthRoutes(r, authService, oauthService)

	// Register admin routes
	RegisterAdminRoutes(r, tenantService, rolePermissionService, authService, oauthService)

	// Register admin API routes
	RegisterAdminAPIRoutes(r, tenantService, rolePermissionService, authService, oauthService)
}

// RegisterWebAuthRoutes registers web authentication routes
func RegisterWebAuthRoutes(
	r *router.Router,
	authService services.AuthServiceInterface,
	oauthService oauth.OAuthServiceInterface,
) {
	// Create web auth controller
	authController := web.NewAuthController(authService)

	// Guest routes (redirects to dashboard if already authenticated)
	guestGroup := r.Group("").Middleware("guest")
	{
		// Login routes
		guestGroup.GET("/login", authController.ShowLoginForm)
		guestGroup.POST("/login", authController.Login)

		// Registration routes
		guestGroup.GET("/register", authController.ShowRegisterForm)
		guestGroup.POST("/register", authController.Register)

		// Password reset routes
		guestGroup.GET("/forgot-password", authController.ShowForgotPasswordForm)
		guestGroup.POST("/forgot-password", authController.ForgotPassword)
		guestGroup.GET("/reset-password", authController.ShowResetPasswordForm)
		guestGroup.POST("/reset-password", authController.ResetPassword)

		// Email verification route (can be accessed by guests)
		guestGroup.GET("/verify-email", authController.VerifyEmail)
	}

	// Authenticated routes (requires authentication)
	authGroup := r.Group("").Middleware("auth")
	{
		// Dashboard
		authGroup.GET("/dashboard", authController.ShowDashboard)

		// Profile management
		authGroup.GET("/profile", authController.ShowProfile)
		authGroup.POST("/profile", authController.UpdateProfile)

		// Logout
		authGroup.POST("/logout", authController.Logout)
	}

	// Alternative route names for compatibility
	r.GET("/password/reset", authController.ShowForgotPasswordForm)
	r.POST("/password/email", authController.ForgotPassword)
	r.GET("/password/reset/:token", authController.ShowResetPasswordForm)
	r.POST("/password/reset", authController.ResetPassword)
}

// RegisterWebMiddleware registers web-specific middleware
func RegisterWebMiddleware(r *router.Router, oauthService oauth.OAuthServiceInterface) {
	// Flash message middleware for web forms
	r.Use(middleware.FlashForWebRoutes())

	// CSRF protection for web forms
	r.Use(middleware.CSRFMiddleware())

	// Authentication middleware for web (optional, sets user context)
	r.Use(middleware.OptionalAuthMiddleware(oauthService))

	// Register named middleware for routes
	r.RegisterRouteMiddleware("guest", middleware.RedirectIfAuthenticated())
	r.RegisterRouteMiddleware("auth", middleware.AuthMiddleware(oauthService))
	r.RegisterRouteMiddleware("flash", middleware.FlashMiddleware())
	r.RegisterRouteMiddleware("flash.web", middleware.FlashForWebRoutes())
}
