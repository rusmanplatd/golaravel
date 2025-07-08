package api

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
)

// V1Routes registers all API v1 routes
func V1Routes(router *gin.Engine,
	userService services.UserServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	tenantService services.TenantServiceInterface,
	authService services.AuthServiceInterface,
	oauthService oauth.OAuthServiceInterface,
) {
	// API v1 routes group
	v1 := router.Group("/api/v1")

	// Initialize controllers
	authController := api.NewAuthController(
		authService,
		userService,
	)
	userController := api.NewUserController(
		userService,
		rolePermissionService,
		tenantService,
	)
	roleController := api.NewRoleController(
		rolePermissionService,
		userService,
	)
	permissionController := api.NewPermissionController(
		rolePermissionService,
	)
	tenantController := api.NewTenantController(
		tenantService,
		userService,
	)

	// Public authentication routes (no authentication required)
	auth := v1.Group("/auth")
	{
		// Registration and login
		auth.POST("/register", authController.Register)
		auth.POST("/login", authController.Login)

		// Password reset
		auth.POST("/forgot-password", authController.ForgotPassword)
		auth.POST("/reset-password", authController.ResetPassword)

		// Email verification
		auth.POST("/verify-email", authController.VerifyEmail)
		auth.POST("/resend-verification", authController.ResendVerification)

		// Token refresh
		auth.POST("/refresh", authController.RefreshToken)

		// Multi-tenant authentication
		auth.POST("/register/tenant", authController.MultiTenantRegister)
		auth.POST("/login/tenant", authController.MultiTenantLogin)
	}

	// Protected authentication routes (authentication required)
	authProtected := v1.Group("/auth")
	authProtected.Use(middleware.AuthMiddleware(oauthService))
	{
		// Profile management
		authProtected.GET("/profile", authController.GetProfile)
		authProtected.PUT("/profile", authController.UpdateProfile)

		// Password management
		authProtected.POST("/change-password", authController.ChangePassword)

		// Session management
		authProtected.POST("/logout", authController.Logout)
		authProtected.POST("/revoke-all", authController.RevokeAllTokens)

		// User info
		authProtected.GET("/me", authController.Me)
		authProtected.GET("/check", authController.CheckAuth)
	}

	// Protected API routes (authentication required)
	protected := v1.Group("/")
	protected.Use(middleware.AuthMiddleware(oauthService))

	// User Management API Routes
	users := protected.Group("/users")
	{
		users.GET("", userController.Index)          // List users with pagination
		users.POST("", userController.Store)         // Create user
		users.GET("/:id", userController.Show)       // Get user by ID
		users.PUT("/:id", userController.Update)     // Update user
		users.DELETE("/:id", userController.Destroy) // Delete user

		// User roles
		users.GET("/:id/roles", userController.GetRoles)               // Get user roles
		users.POST("/:id/roles", userController.AssignRole)            // Assign role to user
		users.DELETE("/:id/roles/:role_id", userController.RevokeRole) // Revoke role from user

		// User permissions
		users.GET("/:id/permissions", userController.GetPermissions) // Get user permissions

		// User tenants
		users.GET("/:id/tenants", userController.GetTenants) // Get user tenants

		// Bulk operations
		users.POST("/bulk", userController.BulkActions) // Bulk operations

		// Password management
		users.PUT("/:id/password", userController.ChangePassword) // Change password

		// Statistics
		users.GET("/stats", userController.GetStats) // Get user statistics
	}

	// Role Management API Routes (Admin only)
	roles := protected.Group("/roles")
	roles.Use(middleware.RoleMiddleware("admin"))
	{
		roles.GET("", roleController.Index)          // List roles with pagination
		roles.POST("", roleController.Store)         // Create role
		roles.GET("/:id", roleController.Show)       // Get role by ID
		roles.PUT("/:id", roleController.Update)     // Update role
		roles.DELETE("/:id", roleController.Destroy) // Delete role

		// Role permissions
		roles.GET("/:id/permissions", roleController.GetPermissions)                     // Get role permissions
		roles.POST("/:id/permissions", roleController.AssignPermission)                  // Assign permission to role
		roles.DELETE("/:id/permissions/:permission_id", roleController.RevokePermission) // Revoke permission from role

		// Role users
		roles.GET("/:id/users", roleController.GetUsers) // Get users with role

		// Role operations
		roles.POST("/:id/clone", roleController.Clone) // Clone role
	}

	// Permission Management API Routes (Admin only)
	permissions := protected.Group("/permissions")
	permissions.Use(middleware.RoleMiddleware("admin"))
	{
		permissions.GET("", permissionController.Index)          // List permissions with pagination
		permissions.POST("", permissionController.Store)         // Create permission
		permissions.GET("/:id", permissionController.Show)       // Get permission by ID
		permissions.PUT("/:id", permissionController.Update)     // Update permission
		permissions.DELETE("/:id", permissionController.Destroy) // Delete permission

		// Permission relationships
		permissions.GET("/:id/roles", permissionController.GetRoles) // Get roles with permission
		permissions.GET("/:id/users", permissionController.GetUsers) // Get users with permission

		// Bulk operations
		permissions.POST("/bulk", permissionController.BulkCreate) // Bulk create permissions
	}

	// Tenant Management API Routes (Admin only)
	tenants := protected.Group("/tenants")
	tenants.Use(middleware.RoleMiddleware("admin"))
	{
		tenants.GET("", tenantController.Index)          // List tenants with pagination
		tenants.POST("", tenantController.Store)         // Create tenant
		tenants.GET("/:id", tenantController.Show)       // Get tenant by ID
		tenants.PUT("/:id", tenantController.Update)     // Update tenant
		tenants.DELETE("/:id", tenantController.Destroy) // Delete tenant

		// Tenant users
		tenants.GET("/:id/users", tenantController.GetUsers)                     // Get tenant users
		tenants.POST("/:id/users", tenantController.AddUser)                     // Add user to tenant
		tenants.DELETE("/:id/users/:user_id", tenantController.RemoveUser)       // Remove user from tenant
		tenants.PUT("/:id/users/:user_id/role", tenantController.UpdateUserRole) // Update user role in tenant

		// Tenant settings and stats
		tenants.GET("/:id/settings", tenantController.GetSettings)    // Get tenant settings
		tenants.PUT("/:id/settings", tenantController.UpdateSettings) // Update tenant settings
		tenants.GET("/:id/stats", tenantController.GetStats)          // Get tenant statistics
	}

	// Public routes (no authentication required)
	public := v1.Group("/public")
	{
		public.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "ok",
				"message": "API is healthy",
			})
		})
	}
}
