package api

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/activity"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/storage"
)

// V1Routes registers all API v1 routes
func V1Routes(router *gin.Engine,
	userService services.UserServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	tenantService services.TenantServiceInterface,
	authService services.AuthServiceInterface,
	notificationService services.NotificationServiceInterface,
	oauthService oauth.OAuthServiceInterface,
	activityLogService *activity.ActivityLogService,
	storageService storage.Storage,
	db *database.Database,
) {
	// OpenID Connect discovery endpoint (at root level)
	router.GET("/.well-known/openid_configuration", func(ctx *gin.Context) {
		oauthController := api.NewOAuthController(oauthService, userService)
		oauthController.GetOpenIDConfiguration(ctx)
	})

	// JWKS endpoint for OpenID Connect
	router.GET("/.well-known/jwks.json", func(ctx *gin.Context) {
		oauthController := api.NewOAuthController(oauthService, userService)
		oauthController.GetJWKS(ctx)
	})

	// OAuth scopes endpoint
	router.GET("/oauth/scopes", func(ctx *gin.Context) {
		oauthController := api.NewOAuthController(oauthService, userService)
		oauthController.GetScopes(ctx)
	})

	// OAuth authorize endpoint (GET for consent screen)
	router.GET("/oauth/authorize", func(ctx *gin.Context) {
		oauthController := api.NewOAuthController(oauthService, userService)
		oauthController.AuthorizeGET(ctx)
	})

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
	oauthController := api.NewOAuthController(
		oauthService,
		userService,
	)
	notificationController := api.NewNotificationController(
		notificationService,
		userService,
	)
	activityLogController := api.NewActivityLogController(
		activityLogService,
		userService,
	)
	dashboardController := api.NewDashboardController(
		userService,
		rolePermissionService,
		tenantService,
		notificationService,
		activityLogService,
	)
	settingsController := api.NewSettingsController(
		userService,
	)
	fileUploadController := api.NewFileUploadController(
		storageService,
		userService,
	)

	// Authentication routes (no authentication required)
	auth := v1.Group("/auth")
	auth.Use(middleware.RateLimitMiddleware(20, 60)) // Rate limit: 20 requests per minute for auth endpoints
	{
		// Registration and login
		auth.POST("/register", authController.Register)
		auth.POST("/login", authController.Login)
		auth.POST("/multi-tenant/register", authController.MultiTenantRegister)
		auth.POST("/multi-tenant/login", authController.MultiTenantLogin)

		// Password reset flow
		auth.POST("/forgot-password", authController.ForgotPassword)
		auth.POST("/reset-password", authController.ResetPassword)

		// Email verification
		auth.POST("/verify-email", authController.VerifyEmail)
		auth.POST("/resend-verification", authController.ResendVerification)

		// Token refresh
		auth.POST("/refresh", authController.RefreshToken)
	}

	// OAuth2 routes (mixed authentication)
	oauth := v1.Group("/oauth")
	{
		// Public OAuth2 endpoints
		oauth.POST("/token", oauthController.Token)
		oauth.POST("/refresh", oauthController.RefreshToken)
		oauth.POST("/revoke", oauthController.RevokeToken)

		// OpenID Connect endpoints
		oauth.GET("/userinfo", oauthController.GetUserInfo)

		// Brand verification routes
		RegisterBrandVerificationRoutes(oauth, oauthService, db)

		// Device authorization routes
		RegisterDeviceAuthorizationRoutes(oauth, oauthService, db)

		// OAuth admin routes
		RegisterOAuthAdminRoutes(v1, oauthService, db)

		// Protected OAuth2 endpoints
		oauthProtected := oauth.Group("/")
		oauthProtected.Use(middleware.AuthMiddleware(oauthService))
		{
			oauthProtected.POST("/authorize", oauthController.Authorize)
			oauthProtected.GET("/user", oauthController.GetUser)

			// Incremental authorization
			oauthProtected.POST("/incremental", oauthController.RequestIncrementalAuth)
			oauthProtected.POST("/grant-scopes", oauthController.GrantIncrementalScopes)
			oauthProtected.GET("/check-upgrade", oauthController.CheckScopeUpgrade)

			// Client management
			oauthProtected.GET("/clients", oauthController.GetClients)
			oauthProtected.POST("/clients", oauthController.CreateClient)
			oauthProtected.PUT("/clients/:id", oauthController.UpdateClient)
			oauthProtected.DELETE("/clients/:id", oauthController.DeleteClient)

			// Token management
			oauthProtected.GET("/tokens", oauthController.GetTokens)
		}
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

		// Additional Laravel-style auth endpoints
		authProtected.GET("/user", authController.Me) // Alias for /me
		// Session management endpoints
		authProtected.GET("/sessions", authController.GetSessions)          // Get user sessions
		authProtected.DELETE("/sessions/:id", authController.RevokeSession) // Revoke specific session
		// Avatar management endpoints
		authProtected.POST("/avatar", authController.UpdateAvatar)   // Update avatar
		authProtected.DELETE("/avatar", authController.RemoveAvatar) // Remove avatar
		// User preferences endpoints
		authProtected.GET("/preferences", authController.GetPreferences)    // Get user preferences
		authProtected.PUT("/preferences", authController.UpdatePreferences) // Update preferences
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

		// Additional Laravel-style endpoints
		users.GET("/search", userController.Search)              // Search users
		users.GET("/export", userController.Export)              // Export users
		users.POST("/import", userController.Import)             // Import users
		users.POST("/:id/activate", userController.Activate)     // Activate user
		users.POST("/:id/deactivate", userController.Deactivate) // Deactivate user
		users.POST("/:id/restore", userController.Restore)       // Restore deleted user
		users.DELETE("/:id/force", userController.ForceDelete)   // Force delete user
		users.GET("/:id/activity", userController.GetActivity)   // Get user activity logs
		users.POST("/:id/send-verification", userController.SendVerificationEmail)
		users.POST("/:id/send-reset", userController.SendPasswordReset) // Send password reset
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

		// Additional Laravel-style role endpoints
		roles.POST("/bulk", roleController.BulkActions)                     // Bulk operations
		roles.GET("/search", roleController.Search)                         // Search roles
		roles.POST("/:id/sync-permissions", roleController.SyncPermissions) // Sync permissions
		roles.GET("/:id/hierarchy", roleController.GetHierarchy)            // Get role hierarchy
		roles.POST("/:id/parent/:parent_id", roleController.SetParent)      // Set parent role
		roles.DELETE("/:id/parent", roleController.RemoveParent)            // Remove parent role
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

		// Additional Laravel-style permission endpoints
		permissions.GET("/search", permissionController.Search)    // Search permissions
		permissions.GET("/groups", permissionController.GetGroups) // Get permission groups
		permissions.POST("/sync", permissionController.SyncAll)    // Sync all permissions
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

		// Additional Laravel-style tenant endpoints
		tenants.POST("/bulk", tenantController.BulkActions) // Bulk operations
		tenants.GET("/search", tenantController.Search)     // Search tenants
		tenants.GET("/export", tenantController.Export)     // Export tenants
	}

	// Notification Management API Routes
	notifications := protected.Group("/notifications")
	{
		notifications.GET("", notificationController.GetUserNotifications)      // List notifications with pagination
		notifications.POST("", notificationController.CreateNotification)       // Create notification
		notifications.GET("/:id", notificationController.GetNotification)       // Get notification by ID
		notifications.PUT("/:id", notificationController.UpdateNotification)    // Update notification
		notifications.DELETE("/:id", notificationController.DeleteNotification) // Delete notification

		// Notification actions
		notifications.POST("/:id/read", notificationController.MarkAsRead)     // Mark as read
		notifications.POST("/:id/unread", notificationController.MarkAsUnread) // Mark as unread
		notifications.POST("/read-all", notificationController.MarkAllAsRead)  // Mark all as read
		notifications.DELETE("/delete-all", notificationController.DeleteAll)  // Delete all

		// Bulk operations
		notifications.POST("/bulk", notificationController.BulkCreate)          // Bulk create
		notifications.POST("/bulk-actions", notificationController.BulkActions) // Bulk actions

		// Statistics and metadata
		notifications.GET("/stats", notificationController.GetStats)              // Get statistics
		notifications.GET("/unread-count", notificationController.GetUnreadCount) // Get unread count
		notifications.GET("/types", notificationController.GetTypes)              // Get available types
	}

	// Activity Log API Routes
	activityLogs := protected.Group("/activity-logs")
	{
		activityLogs.GET("", activityLogController.Index)    // List activity logs with pagination
		activityLogs.POST("", activityLogController.Store)   // Create activity log
		activityLogs.GET("/:id", activityLogController.Show) // Get activity log by ID

		// Filtered views
		activityLogs.GET("/user/:user_id", activityLogController.GetUserActivities)                    // Get user activities
		activityLogs.GET("/model/:subject_type/:subject_id", activityLogController.GetModelActivities) // Get model activities

		// Statistics and metadata
		activityLogs.GET("/stats", activityLogController.GetStats)                // Get statistics
		activityLogs.GET("/log-names", activityLogController.GetLogNames)         // Get log names
		activityLogs.GET("/events", activityLogController.GetEvents)              // Get event types
		activityLogs.GET("/subject-types", activityLogController.GetSubjectTypes) // Get subject types

		// Export and cleanup
		activityLogs.GET("/export", activityLogController.Export)     // Export activity logs
		activityLogs.DELETE("/clean", activityLogController.CleanOld) // Clean old logs
	}

	// Dashboard API Routes
	dashboard := protected.Group("/dashboard")
	{
		dashboard.GET("/overview", dashboardController.Overview)                     // Dashboard overview
		dashboard.GET("/users/stats", dashboardController.GetUserStats)              // User statistics
		dashboard.GET("/activity/stats", dashboardController.GetActivityStats)       // Activity statistics
		dashboard.GET("/system/health", dashboardController.GetSystemHealth)         // System health
		dashboard.GET("/system/info", dashboardController.GetSystemInfo)             // System information
		dashboard.GET("/charts", dashboardController.GetChartData)                   // Chart data
		dashboard.GET("/recent-activities", dashboardController.GetRecentActivities) // Recent activities
		dashboard.GET("/top-users", dashboardController.GetTopUsers)                 // Top users
	}

	// Settings API Routes
	settings := protected.Group("/settings")
	{
		// System settings (Admin only)
		systemSettings := settings.Group("/system")
		systemSettings.Use(middleware.RoleMiddleware("admin"))
		{
			systemSettings.GET("", settingsController.GetSystemSettings)        // Get all system settings
			systemSettings.PUT("", settingsController.UpdateSystemSettings)     // Update multiple settings
			systemSettings.GET("/:key", settingsController.GetSystemSetting)    // Get specific setting
			systemSettings.PUT("/:key", settingsController.UpdateSystemSetting) // Update specific setting
		}

		// User preferences
		settings.GET("/preferences", settingsController.GetUserPreferences)          // Get user preferences
		settings.GET("/preferences/:key", settingsController.GetUserPreference)      // Get specific preference
		settings.PUT("/preferences/:key", settingsController.UpdateUserPreference)   // Update specific preference
		settings.POST("/preferences/reset", settingsController.ResetUserPreferences) // Reset preferences

		// Settings metadata
		settings.GET("/available", settingsController.GetAvailableSettings) // Get available settings
		settings.GET("/export", settingsController.ExportSettings)          // Export settings
		settings.POST("/import", settingsController.ImportSettings)         // Import settings
		settings.POST("/validate", settingsController.ValidateSettings)     // Validate settings

		// System operations
		settings.POST("/cache/clear", settingsController.ClearCache) // Clear cache
	}

	// File Upload API Routes
	files := protected.Group("/files")
	{
		files.POST("/upload", fileUploadController.UploadSingle)            // Upload single file
		files.POST("/upload-multiple", fileUploadController.UploadMultiple) // Upload multiple files
		files.GET("/info", fileUploadController.GetFileInfo)                // Get file info
		files.GET("/download", fileUploadController.DownloadFile)           // Download file
		files.DELETE("/delete", fileUploadController.DeleteFile)            // Delete file
		files.GET("/list", fileUploadController.ListFiles)                  // List files
		files.GET("/storage-info", fileUploadController.GetStorageInfo)     // Get storage info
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

		// Additional public endpoints
		public.GET("/version", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"version":     "1.0.0",
				"api_version": "v1",
				"framework":   "GoLaravel",
			})
		})

		public.GET("/config", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"registration_enabled": true,
				"email_verification":   true,
				"password_reset":       true,
				"multi_tenant":         true,
			})
		})
	}

	// System administration routes (Super Admin only)
	system := protected.Group("/system")
	system.Use(middleware.RoleMiddleware("super-admin"))
	{
		system.GET("/info", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "System information endpoint",
			})
		})

		system.GET("/metrics", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "System metrics endpoint",
			})
		})

		system.POST("/cache/clear", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "Cache cleared successfully",
			})
		})

		system.GET("/logs", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "System logs endpoint",
			})
		})
	}
}
