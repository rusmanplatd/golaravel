package web

import (
	"github.com/rusman-plat-d/golaravel/app/controllers/web"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// RegisterAdminRoutes registers all admin web routes
func RegisterAdminRoutes(
	r *router.Router,
	tenantService services.TenantServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	authService services.AuthServiceInterface,
	oauthService oauth.OAuthServiceInterface,
) {
	// Create admin controller
	adminController := web.NewAdminController(tenantService, rolePermissionService, authService)

	// Admin routes group - requires authentication and admin permissions
	adminGroup := r.Group("/admin")
	adminGroup.Use(middleware.AuthMiddleware(oauthService))
	adminGroup.Use(middleware.PermissionMiddleware("dashboard.admin"))

	// Dashboard
	adminGroup.GET("/", adminController.ShowDashboard)
	adminGroup.GET("/dashboard", adminController.ShowDashboard)

	// Tenant Management Routes
	tenantGroup := adminGroup.Group("/tenants")
	tenantGroup.Use(middleware.PermissionMiddleware("tenants.view"))
	{
		// List and view tenants
		tenantGroup.GET("/", adminController.ShowTenants)
		tenantGroup.GET("/:id", adminController.ShowTenant)

		// Create tenant (requires create permission)
		createTenantGroup := tenantGroup.Group("")
		createTenantGroup.Use(middleware.PermissionMiddleware("tenants.create"))
		{
			createTenantGroup.GET("/create", adminController.ShowCreateTenant)
			createTenantGroup.POST("/", adminController.CreateTenant)
		}

		// Edit tenant (requires edit permission)
		editTenantGroup := tenantGroup.Group("")
		editTenantGroup.Use(middleware.PermissionMiddleware("tenants.edit"))
		{
			editTenantGroup.GET("/:id/edit", adminController.ShowEditTenant)
			editTenantGroup.PUT("/:id", adminController.UpdateTenant)
			editTenantGroup.PATCH("/:id", adminController.UpdateTenant)
		}

		// Delete tenant (requires delete permission)
		deleteTenantGroup := tenantGroup.Group("")
		deleteTenantGroup.Use(middleware.PermissionMiddleware("tenants.delete"))
		{
			deleteTenantGroup.DELETE("/:id", adminController.DeleteTenant)
		}

		// Tenant user management
		tenantUserGroup := tenantGroup.Group("/:id/users")
		tenantUserGroup.Use(middleware.PermissionMiddleware("tenants.edit"))
		{
			tenantUserGroup.GET("/", adminController.ShowTenantUsers)
			tenantUserGroup.POST("/", adminController.AddUserToTenant)
			tenantUserGroup.PUT("/:userId/role", adminController.UpdateUserTenantRole)
			tenantUserGroup.PATCH("/:userId/role", adminController.UpdateUserTenantRole)
			tenantUserGroup.DELETE("/:userId", adminController.RemoveUserFromTenant)
		}
	}

	// Role Management Routes
	roleGroup := adminGroup.Group("/roles")
	roleGroup.Use(middleware.PermissionMiddleware("roles.view"))
	{
		// List and view roles
		roleGroup.GET("/", adminController.ShowRoles)
		roleGroup.GET("/:id", adminController.ShowRole)

		// Create role (requires create permission)
		createRoleGroup := roleGroup.Group("")
		createRoleGroup.Use(middleware.PermissionMiddleware("roles.create"))
		{
			createRoleGroup.GET("/create", adminController.ShowCreateRole)
			createRoleGroup.POST("/", adminController.CreateRole)
		}

		// Edit role (requires edit permission)
		editRoleGroup := roleGroup.Group("")
		editRoleGroup.Use(middleware.PermissionMiddleware("roles.edit"))
		{
			editRoleGroup.GET("/:id/edit", adminController.ShowEditRole)
			editRoleGroup.PUT("/:id", adminController.UpdateRole)
			editRoleGroup.PATCH("/:id", adminController.UpdateRole)
		}

		// Delete role (requires delete permission)
		deleteRoleGroup := roleGroup.Group("")
		deleteRoleGroup.Use(middleware.PermissionMiddleware("roles.delete"))
		{
			deleteRoleGroup.DELETE("/:id", adminController.DeleteRole)
		}

		// Role export/import (requires create permission)
		exportRoleGroup := roleGroup.Group("")
		exportRoleGroup.Use(middleware.PermissionMiddleware("roles.create"))
		{
			exportRoleGroup.GET("/export", adminController.ExportRoles)
			exportRoleGroup.POST("/import", adminController.ImportRoles)
		}
	}

	// Permission Management Routes
	permissionGroup := adminGroup.Group("/permissions")
	permissionGroup.Use(middleware.PermissionMiddleware("permissions.view"))
	{
		// List and view permissions
		permissionGroup.GET("/", adminController.ShowPermissions)
		permissionGroup.GET("/:id", adminController.ShowPermission)

		// Create permission (requires create permission)
		createPermissionGroup := permissionGroup.Group("")
		createPermissionGroup.Use(middleware.PermissionMiddleware("permissions.create"))
		{
			createPermissionGroup.GET("/create", adminController.ShowCreatePermission)
			createPermissionGroup.POST("/", adminController.CreatePermission)
		}

		// Edit permission (requires edit permission)
		editPermissionGroup := permissionGroup.Group("")
		editPermissionGroup.Use(middleware.PermissionMiddleware("permissions.edit"))
		{
			editPermissionGroup.GET("/:id/edit", adminController.ShowEditPermission)
			editPermissionGroup.PUT("/:id", adminController.UpdatePermission)
			editPermissionGroup.PATCH("/:id", adminController.UpdatePermission)
		}

		// Delete permission (requires delete permission)
		deletePermissionGroup := permissionGroup.Group("")
		deletePermissionGroup.Use(middleware.PermissionMiddleware("permissions.delete"))
		{
			deletePermissionGroup.DELETE("/:id", adminController.DeletePermission)
		}
	}

	// User Management Routes (if not already defined elsewhere)
	userGroup := adminGroup.Group("/users")
	userGroup.Use(middleware.PermissionMiddleware("users.view"))
	{
		// List users
		userGroup.GET("/", adminController.ShowUsers)

		// Create user (requires create permission) - must come before /:id routes
		createUserGroup := userGroup.Group("")
		createUserGroup.Use(middleware.PermissionMiddleware("users.create"))
		{
			createUserGroup.GET("/create", adminController.ShowCreateUser)
			createUserGroup.POST("/", adminController.CreateUser)
		}

		// View single user
		userGroup.GET("/:id", adminController.ShowUser)

		// Edit user (requires edit permission)
		editUserGroup := userGroup.Group("")
		editUserGroup.Use(middleware.PermissionMiddleware("users.edit"))
		{
			editUserGroup.GET("/:id/edit", adminController.ShowEditUser)
			editUserGroup.PUT("/:id", adminController.UpdateUser)
			editUserGroup.PATCH("/:id", adminController.UpdateUser)
		}

		// Delete user (requires delete permission)
		deleteUserGroup := userGroup.Group("")
		deleteUserGroup.Use(middleware.PermissionMiddleware("users.delete"))
		{
			deleteUserGroup.DELETE("/:id", adminController.DeleteUser)
		}
	}

	// User Role Management Routes (separate group to avoid route conflicts)
	userRoleGroup := adminGroup.Group("/user-roles")
	userRoleGroup.Use(middleware.PermissionMiddleware("users.view"))
	userRoleGroup.Use(middleware.PermissionMiddleware("users.edit"))
	{
		userRoleGroup.GET("/:userId", adminController.ShowUserRoles)
		userRoleGroup.POST("/:userId", adminController.AssignUserRole)
		userRoleGroup.DELETE("/:userId/:roleId", adminController.RemoveUserRole)
	}

	// User Permission Management Routes (separate group to avoid route conflicts)
	userPermissionGroup := adminGroup.Group("/user-permissions")
	userPermissionGroup.Use(middleware.PermissionMiddleware("users.view"))
	userPermissionGroup.Use(middleware.PermissionMiddleware("users.edit"))
	{
		userPermissionGroup.GET("/:userId", adminController.ShowUserPermissions)
		userPermissionGroup.POST("/:userId", adminController.AssignUserPermission)
		userPermissionGroup.DELETE("/:userId/:permissionId", adminController.RemoveUserPermission)
	}

	// Activity Log Routes
	activityGroup := adminGroup.Group("/activity")
	activityGroup.Use(middleware.PermissionMiddleware("activity.view"))
	{
		activityGroup.GET("/", adminController.ShowActivityLog)
		activityGroup.GET("/:id", adminController.ShowActivityLogEntry)

		// Delete activity log (requires delete permission)
		deleteActivityGroup := activityGroup.Group("")
		deleteActivityGroup.Use(middleware.PermissionMiddleware("activity.delete"))
		{
			deleteActivityGroup.DELETE("/:id", adminController.DeleteActivityLogEntry)
			deleteActivityGroup.POST("/cleanup", adminController.CleanupActivityLog)
		}

		// Export activity log
		exportActivityGroup := activityGroup.Group("")
		exportActivityGroup.Use(middleware.PermissionMiddleware("audit.export"))
		{
			exportActivityGroup.GET("/export", adminController.ExportActivityLog)
		}
	}

	// System Settings Routes
	settingsGroup := adminGroup.Group("/settings")
	settingsGroup.Use(middleware.PermissionMiddleware("settings.view"))
	{
		settingsGroup.GET("/", adminController.ShowSettings)

		// Edit settings (requires edit permission)
		editSettingsGroup := settingsGroup.Group("")
		editSettingsGroup.Use(middleware.PermissionMiddleware("settings.edit"))
		{
			editSettingsGroup.PUT("/", adminController.UpdateSettings)
			editSettingsGroup.PATCH("/", adminController.UpdateSettings)
		}

		// Specific setting categories
		settingsGroup.GET("/cache", adminController.ShowCacheSettings)
		settingsGroup.GET("/mail", adminController.ShowMailSettings)
		settingsGroup.GET("/security", adminController.ShowSecuritySettings)
		settingsGroup.GET("/oauth", adminController.ShowOAuthSettings)
	}

	// Reports Routes
	reportsGroup := adminGroup.Group("/reports")
	reportsGroup.Use(middleware.PermissionMiddleware("reports.view"))
	{
		reportsGroup.GET("/", adminController.ShowReports)
		reportsGroup.GET("/users", adminController.ShowUserReport)
		reportsGroup.GET("/tenants", adminController.ShowTenantReport)
		reportsGroup.GET("/roles", adminController.ShowRoleReport)
		reportsGroup.GET("/permissions", adminController.ShowPermissionReport)
		reportsGroup.GET("/activity", adminController.ShowActivityReport)

		// Export reports (requires export permission)
		exportReportsGroup := reportsGroup.Group("")
		exportReportsGroup.Use(middleware.PermissionMiddleware("reports.export"))
		{
			exportReportsGroup.GET("/users/export", adminController.ExportUserReport)
			exportReportsGroup.GET("/tenants/export", adminController.ExportTenantReport)
			exportReportsGroup.GET("/roles/export", adminController.ExportRoleReport)
			exportReportsGroup.GET("/permissions/export", adminController.ExportPermissionReport)
			exportReportsGroup.GET("/activity/export", adminController.ExportActivityReport)
		}
	}

	// API Management Routes (for OAuth clients, tokens, etc.)
	apiManagementGroup := adminGroup.Group("/api")
	apiManagementGroup.Use(middleware.PermissionMiddleware("api.access"))
	{
		// OAuth Clients
		clientsGroup := apiManagementGroup.Group("/clients")
		{
			clientsGroup.GET("/", adminController.ShowOAuthClients)
			clientsGroup.GET("/:id", adminController.ShowOAuthClient)
			clientsGroup.GET("/create", adminController.ShowCreateOAuthClient)
			clientsGroup.POST("/", adminController.CreateOAuthClient)
			clientsGroup.GET("/:id/edit", adminController.ShowEditOAuthClient)
			clientsGroup.PUT("/:id", adminController.UpdateOAuthClient)
			clientsGroup.DELETE("/:id", adminController.DeleteOAuthClient)
		}

		// Access Tokens
		tokensGroup := apiManagementGroup.Group("/tokens")
		{
			tokensGroup.GET("/", adminController.ShowAccessTokens)
			tokensGroup.GET("/:id", adminController.ShowAccessToken)
			tokensGroup.DELETE("/:id", adminController.RevokeAccessToken)
			tokensGroup.POST("/revoke-all", adminController.RevokeAllTokens)
		}

		// API Statistics
		apiManagementGroup.GET("/stats", adminController.ShowAPIStats)
		apiManagementGroup.GET("/logs", adminController.ShowAPILogs)
	}

	// Maintenance Routes
	maintenanceGroup := adminGroup.Group("/maintenance")
	maintenanceGroup.Use(middleware.PermissionMiddleware("settings.edit"))
	{
		maintenanceGroup.GET("/", adminController.ShowMaintenance)
		maintenanceGroup.POST("/cache/clear", adminController.ClearCache)
		maintenanceGroup.POST("/logs/clear", adminController.ClearLogs)
		maintenanceGroup.POST("/sessions/clear", adminController.ClearSessions)
		maintenanceGroup.POST("/optimize", adminController.OptimizeSystem)
		maintenanceGroup.GET("/backup", adminController.ShowBackup)
		maintenanceGroup.POST("/backup/create", adminController.CreateBackup)
		maintenanceGroup.POST("/backup/restore", adminController.RestoreBackup)
	}
}

// RegisterAdminAPIRoutes registers admin API routes for AJAX calls
func RegisterAdminAPIRoutes(
	r *router.Router,
	tenantService services.TenantServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	authService services.AuthServiceInterface,
	oauthService oauth.OAuthServiceInterface,
) {
	// Create admin controller
	adminController := web.NewAdminController(tenantService, rolePermissionService, authService)

	// Admin API routes group
	adminAPIGroup := r.Group("/admin/api")
	adminAPIGroup.Use(middleware.AuthMiddleware(oauthService))
	adminAPIGroup.Use(middleware.PermissionMiddleware("dashboard.admin"))

	// Tenant API endpoints
	tenantAPIGroup := adminAPIGroup.Group("/tenants")
	{
		tenantAPIGroup.GET("/search", adminController.SearchTenants)
		tenantAPIGroup.POST("/:id/toggle-status", adminController.ToggleTenantStatus)
		tenantAPIGroup.POST("/bulk-action", adminController.BulkTenantAction)
		tenantAPIGroup.GET("/:id/stats", adminController.GetTenantStats)
	}

	// Role API endpoints
	roleAPIGroup := adminAPIGroup.Group("/roles")
	{
		roleAPIGroup.GET("/search", adminController.SearchRoles)
		roleAPIGroup.POST("/:id/duplicate", adminController.DuplicateRole)
		roleAPIGroup.GET("/:id/permissions", adminController.GetRolePermissions)
		roleAPIGroup.POST("/:id/permissions", adminController.SyncRolePermissions)
	}

	// Permission API endpoints
	permissionAPIGroup := adminAPIGroup.Group("/permissions")
	{
		permissionAPIGroup.GET("/search", adminController.SearchPermissions)
		permissionAPIGroup.GET("/groups", adminController.GetPermissionGroups)
		permissionAPIGroup.POST("/bulk-assign", adminController.BulkAssignPermissions)
	}

	// User API endpoints
	userAPIGroup := adminAPIGroup.Group("/users")
	{
		userAPIGroup.GET("/search", adminController.SearchUsers)
		userAPIGroup.POST("/:id/toggle-status", adminController.ToggleUserStatus)
		userAPIGroup.GET("/:id/roles", adminController.GetUserRoles)
		userAPIGroup.GET("/:id/permissions", adminController.GetUserPermissions)
	}

	// Dashboard API endpoints
	dashboardAPIGroup := adminAPIGroup.Group("/dashboard")
	{
		dashboardAPIGroup.GET("/stats", adminController.GetDashboardStats)
		dashboardAPIGroup.GET("/activity", adminController.GetRecentActivity)
		dashboardAPIGroup.GET("/charts/users", adminController.GetUserChartData)
		dashboardAPIGroup.GET("/charts/tenants", adminController.GetTenantChartData)
	}

	// System API endpoints
	systemAPIGroup := adminAPIGroup.Group("/system")
	{
		systemAPIGroup.GET("/status", adminController.GetSystemStatus)
		systemAPIGroup.GET("/health", adminController.GetSystemHealth)
		systemAPIGroup.POST("/cache/clear", adminController.ClearCacheAPI)
		systemAPIGroup.POST("/optimize", adminController.OptimizeSystemAPI)
	}
}
