package web

import (
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/app/controllers/web"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// RegisterWebRoutes registers all web routes with proper controller dependencies
func RegisterWebRoutes(
	r *router.Router,
	tenantService services.TenantServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	authService services.AuthServiceInterface,
	oauthService oauth.OAuthServiceInterface,
) {
	// Create web controllers with dependencies
	webAuthController := web.NewAuthController(authService)

	// Public routes (no authentication required)
	RegisterPublicRoutes(r, webAuthController)

	// Protected routes (authentication required)
	RegisterProtectedRoutes(r, webAuthController, oauthService)

	// Admin routes (authentication + admin permissions required)
	RegisterAdminRoutes(
		r,
		tenantService,
		rolePermissionService,
		authService,
		oauthService,
	)

	// OAuth routes
	RegisterOAuthRoutes(r, oauthService)
}

// RegisterPublicRoutes registers public web routes (no authentication required)
func RegisterPublicRoutes(r *router.Router, authController *web.AuthController) {
	// Home page
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "welcome", gin.H{
			"title":           "Welcome to GoLaravel",
			"IsAuthenticated": false,
		})
	})

	// Authentication routes
	r.GET("/login", authController.ShowLoginForm)
	r.POST("/login", authController.Login)
	r.GET("/register", authController.ShowRegisterForm)
	r.POST("/register", authController.Register)
	r.GET("/forgot-password", authController.ShowForgotPasswordForm)
	r.POST("/forgot-password", authController.ForgotPassword)
	r.GET("/reset-password", authController.ShowResetPasswordForm)
	r.POST("/reset-password", authController.ResetPassword)
	r.GET("/verify-email", authController.VerifyEmail)

	// Static file serving
	r.Static("/storage", "./storage/app/public")
	r.Static("/assets", "./resources/assets")
}

// RegisterProtectedRoutes registers protected web routes (authentication required)
func RegisterProtectedRoutes(r *router.Router, authController *web.AuthController, oauthService oauth.OAuthServiceInterface) {
	// Protected routes group
	protected := r.Group("")
	protected.Use(middleware.AuthMiddleware(oauthService))

	{
		// Dashboard
		protected.GET("/dashboard", authController.ShowDashboard)

		// User profile
		protected.GET("/profile", authController.ShowProfile)
		protected.POST("/profile", authController.UpdateProfile)

		// Logout
		protected.POST("/logout", authController.Logout)
	}
}

// RegisterOAuthRoutes registers OAuth web routes
func RegisterOAuthRoutes(r *router.Router, oauthService oauth.OAuthServiceInterface) {
	// Create OAuth controller
	oauthController := api.NewOAuthController(oauthService)

	// Register OAuth web routes
	SetupOAuthWebRoutes(r.GetEngine(), oauthController, oauthService)
}
