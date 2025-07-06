package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
)

// RegisterUserRoutes registers all user management API routes
func RegisterUserRoutes(
	router *gin.Engine,
	userController *api.UserController,
	oauthService oauth.OAuthServiceInterface,
) {
	// API routes group
	apiGroup := router.Group("/api")
	{
		// Apply rate limiting
		apiGroup.Use(middleware.RateLimitMiddleware(100, 60)) // 100 requests per minute

		// Protected user management routes (authentication required)
		userGroup := apiGroup.Group("/users")
		userGroup.Use(middleware.AuthMiddleware(oauthService))
		{
			// Basic CRUD operations (require appropriate permissions)
			userGroup.GET("", middleware.PermissionMiddleware("users.view"), userController.Index)            // List users with pagination
			userGroup.GET("/:id", middleware.PermissionMiddleware("users.view"), userController.Show)         // Get specific user
			userGroup.POST("", middleware.PermissionMiddleware("users.create"), userController.Store)         // Create new user
			userGroup.PUT("/:id", middleware.PermissionMiddleware("users.edit"), userController.Update)       // Update user
			userGroup.DELETE("/:id", middleware.PermissionMiddleware("users.delete"), userController.Destroy) // Deactivate user

			// User activation/deactivation (requires users.edit permission)
			activationGroup := userGroup.Group("")
			activationGroup.Use(middleware.PermissionMiddleware("users.edit"))
			{
				activationGroup.POST("/:id/activate", userController.Activate)
				activationGroup.POST("/:id/deactivate", userController.Destroy) // Same as DELETE but with POST
			}

			// Password management (requires users.edit permission)
			passwordGroup := userGroup.Group("")
			passwordGroup.Use(middleware.PermissionMiddleware("users.edit"))
			{
				passwordGroup.POST("/:id/change-password", userController.ChangePassword)
				passwordGroup.POST("/:id/reset-password", userController.ResetPassword)
			}

			// Role management for users (requires users.edit permission)
			roleGroup := userGroup.Group("/:id/roles")
			roleGroup.Use(middleware.PermissionMiddleware("users.edit"))
			{
				roleGroup.GET("", userController.GetUserRoles)          // Get user's roles
				roleGroup.POST("", userController.AssignRole)           // Assign role to user
				roleGroup.POST("/sync", userController.SyncUserRoles)   // Sync user roles (replace all)
				roleGroup.DELETE("/:roleId", userController.RemoveRole) // Remove role from user
			}

			// Permission management for users (requires users.edit permission)
			permissionGroup := userGroup.Group("/:id/permissions")
			permissionGroup.Use(middleware.PermissionMiddleware("users.edit"))
			{
				permissionGroup.GET("", userController.GetUserPermissions)                   // Get user's permissions
				permissionGroup.GET("/direct", userController.GetUserDirectPermissions)      // Get user's direct permissions
				permissionGroup.GET("/via-roles", userController.GetUserPermissionsViaRoles) // Get permissions via roles
				permissionGroup.POST("", userController.AssignPermission)                    // Assign permission to user
				permissionGroup.POST("/sync", userController.SyncUserPermissions)            // Sync user permissions
				permissionGroup.DELETE("/:permissionId", userController.RemovePermission)    // Remove permission from user
			}

			// User profile management (any authenticated user can view, edit requires permission)
			profileGroup := userGroup.Group("/:id/profile")
			{
				profileGroup.GET("", userController.GetProfile)                                                          // Get user profile
				profileGroup.PUT("", middleware.PermissionMiddleware("users.edit"), userController.UpdateProfile)        // Update user profile
				profileGroup.POST("/avatar", middleware.PermissionMiddleware("users.edit"), userController.UpdateAvatar) // Update avatar
			}

			// User statistics and reports (requires users.view permission)
			statsGroup := userGroup.Group("")
			statsGroup.Use(middleware.PermissionMiddleware("users.view"))
			{
				statsGroup.GET("/stats", userController.GetUserStats) // Get user statistics
				statsGroup.GET("/search", userController.SearchUsers) // Search users
				statsGroup.GET("/export", userController.ExportUsers) // Export users
			}

			// Bulk operations (requires users.edit permission)
			bulkGroup := userGroup.Group("/bulk")
			bulkGroup.Use(middleware.PermissionMiddleware("users.edit"))
			{
				bulkGroup.POST("/activate", userController.BulkActivateUsers)             // Bulk activate users
				bulkGroup.POST("/deactivate", userController.BulkDeactivateUsers)         // Bulk deactivate users
				bulkGroup.POST("/assign-role", userController.BulkAssignRole)             // Bulk assign role
				bulkGroup.POST("/remove-role", userController.BulkRemoveRole)             // Bulk remove role
				bulkGroup.POST("/assign-permission", userController.BulkAssignPermission) // Bulk assign permission
				bulkGroup.POST("/remove-permission", userController.BulkRemovePermission) // Bulk remove permission
				bulkGroup.DELETE("", userController.BulkDeleteUsers)                      // Bulk delete users
			}

			// User activity and audit logs (requires users.view permission)
			activityGroup := userGroup.Group("/:id/activity")
			activityGroup.Use(middleware.PermissionMiddleware("users.view"))
			{
				activityGroup.GET("", userController.GetUserActivity)               // Get user activity logs
				activityGroup.GET("/login-history", userController.GetLoginHistory) // Get login history
				activityGroup.GET("/sessions", userController.GetUserSessions)      // Get active sessions
			}

			// User tenant relationships (requires users.view permission)
			tenantGroup := userGroup.Group("/:id/tenants")
			tenantGroup.Use(middleware.PermissionMiddleware("users.view"))
			{
				tenantGroup.GET("", userController.GetUserTenants)                   // Get user's tenants
				tenantGroup.GET("/:tenantId/role", userController.GetUserTenantRole) // Get user's role in specific tenant
			}
		}

		// Current user routes (self-management, no special permissions required)
		meGroup := apiGroup.Group("/me")
		meGroup.Use(middleware.AuthMiddleware(oauthService))
		{
			meGroup.GET("", userController.GetCurrentUser)                             // Get current user info
			meGroup.PUT("", userController.UpdateCurrentUser)                          // Update current user
			meGroup.POST("/change-password", userController.ChangeCurrentUserPassword) // Change own password
			meGroup.POST("/avatar", userController.UpdateCurrentUserAvatar)            // Update own avatar
			meGroup.GET("/roles", userController.GetCurrentUserRoles)                  // Get own roles
			meGroup.GET("/permissions", userController.GetCurrentUserPermissions)      // Get own permissions
			meGroup.GET("/tenants", userController.GetCurrentUserTenants)              // Get own tenants
			meGroup.GET("/activity", userController.GetCurrentUserActivity)            // Get own activity
			meGroup.GET("/sessions", userController.GetCurrentUserSessions)            // Get own sessions
			meGroup.DELETE("/sessions/:sessionId", userController.RevokeSession)       // Revoke specific session
			meGroup.DELETE("/sessions", userController.RevokeAllSessions)              // Revoke all sessions
		}

		// User lookup and discovery routes (requires users.view permission)
		lookupGroup := apiGroup.Group("/users-lookup")
		lookupGroup.Use(middleware.AuthMiddleware(oauthService))
		lookupGroup.Use(middleware.PermissionMiddleware("users.view"))
		{
			lookupGroup.GET("/by-email/:email", userController.GetUserByEmail)                   // Find user by email
			lookupGroup.GET("/by-role/:roleId", userController.GetUsersByRole)                   // Get users with specific role
			lookupGroup.GET("/by-permission/:permissionId", userController.GetUsersByPermission) // Get users with permission
			lookupGroup.GET("/active", userController.GetActiveUsers)                            // Get active users only
			lookupGroup.GET("/inactive", userController.GetInactiveUsers)                        // Get inactive users only
			lookupGroup.GET("/recent", userController.GetRecentUsers)                            // Get recently created users
		}

		// User import/export routes (requires users.create permission)
		importExportGroup := apiGroup.Group("/users-import-export")
		importExportGroup.Use(middleware.AuthMiddleware(oauthService))
		importExportGroup.Use(middleware.PermissionMiddleware("users.create"))
		{
			importExportGroup.POST("/import", userController.ImportUsers)               // Import users from file
			importExportGroup.GET("/export-template", userController.GetImportTemplate) // Get import template
			importExportGroup.GET("/export/:format", userController.ExportUsersFormat)  // Export in specific format
		}
	}

	// Admin-specific user routes (higher-level admin operations)
	adminUserGroup := apiGroup.Group("/admin/users")
	adminUserGroup.Use(middleware.AuthMiddleware(oauthService))
	adminUserGroup.Use(middleware.PermissionMiddleware("dashboard.admin"))
	{
		adminUserGroup.GET("/dashboard", userController.GetUserDashboard)            // User management dashboard data
		adminUserGroup.GET("/analytics", userController.GetUserAnalytics)            // User analytics
		adminUserGroup.GET("/reports", userController.GetUserReports)                // User reports
		adminUserGroup.POST("/impersonate/:id", userController.ImpersonateUser)      // Impersonate user
		adminUserGroup.POST("/stop-impersonation", userController.StopImpersonation) // Stop impersonation
		adminUserGroup.POST("/force-logout/:id", userController.ForceLogoutUser)     // Force logout user
		adminUserGroup.POST("/reset-2fa/:id", userController.Reset2FA)               // Reset 2FA for user
		adminUserGroup.GET("/audit/:id", userController.GetUserAuditLog)             // Get detailed audit log
	}
}

// RegisterUserWebRoutes registers web routes for user management (if needed)
func RegisterUserWebRoutes(
	router *gin.Engine,
	userController *api.UserController,
	oauthService oauth.OAuthServiceInterface,
) {
	// Web routes for user management (redirect to API or render pages)
	webGroup := router.Group("/web/users")
	webGroup.Use(middleware.AuthMiddleware(oauthService))
	webGroup.Use(middleware.PermissionMiddleware("users.view"))
	{
		// These would render HTML pages for user management
		webGroup.GET("", func(c *gin.Context) {
			// Redirect to API or render user list page
			c.Redirect(302, "/api/users")
		})

		webGroup.GET("/:id", func(c *gin.Context) {
			// Redirect to API or render user details page
			userID := c.Param("id")
			c.Redirect(302, "/api/users/"+userID)
		})

		webGroup.GET("/:id/edit", func(c *gin.Context) {
			// Render user edit page
			userID := c.Param("id")
			c.Redirect(302, "/admin/users/"+userID+"/edit")
		})
	}
}
