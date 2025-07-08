package web

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers/web"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
)

// AdminRoutes registers all admin routes
func AdminRoutes(router *gin.Engine,
	userService services.UserServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	tenantService services.TenantServiceInterface,
	oauthService oauth.OAuthServiceInterface,
) {
	// Configure web session middleware
	sessionConfig := &middleware.WebSessionConfig{
		Name:      "golaravel_web_session",
		MaxAge:    86400 * 30, // 30 days
		Path:      "/",
		HTTPOnly:  true,
		SecretKey: "your-secret-key-here", // Should come from environment
	}

	// Apply web middleware group to all admin routes
	webMiddleware := []gin.HandlerFunc{
		middleware.WebSessionMiddleware(sessionConfig),
		middleware.WebFlashMiddleware(),
		middleware.WebOldInputMiddleware(),
		middleware.WebValidationErrorsMiddleware(),
		middleware.CSRFMiddleware(middleware.CSRFConfig{
			TokenLookup: "form:_token,header:X-CSRF-TOKEN",
			ContextKey:  "csrf_token",
			Skipper: func(c *gin.Context) bool {
				// Skip CSRF for GET requests
				return c.Request.Method == "GET"
			},
		}),
	}

	// Admin routes group with authentication and admin middleware
	admin := router.Group("/admin")
	admin.Use(webMiddleware...)
	admin.Use(middleware.WebAuthenticationMiddleware()) // Use web auth instead of OAuth
	admin.Use(middleware.RoleMiddleware("admin"))

	// Initialize controllers
	userController := web.NewUserController(
		userService,
		rolePermissionService,
		tenantService,
	)
	roleController := web.NewRoleController(
		rolePermissionService,
		userService,
	)
	permissionController := web.NewPermissionController(
		rolePermissionService,
	)
	tenantController := web.NewTenantController(
		tenantService,
		userService,
	)

	// Dashboard
	admin.GET("/", func(c *gin.Context) {
		c.HTML(200, "admin/dashboard", gin.H{
			"title": "Admin Dashboard",
		})
	})
	admin.GET("/dashboard", func(c *gin.Context) {
		c.HTML(200, "admin/dashboard", gin.H{
			"title": "Admin Dashboard",
		})
	})

	// User Management Routes
	users := admin.Group("/users")
	{
		users.GET("", userController.Index)
		users.GET("/create", userController.Create)
		users.POST("/", userController.Store)
		users.GET("/:id", userController.Show)
		users.GET("/:id/edit", userController.Edit)
		users.PUT("/:id", userController.Update)
		users.DELETE("/:id", userController.Destroy)
		users.POST("/:id/roles", userController.AssignRole)
		users.DELETE("/:id/roles/:role_id", userController.RevokeRole)
		users.POST("/bulk", userController.BulkActions)
		users.POST("/:id/password", userController.ResetPassword)
		users.GET("/export", userController.Export)
	}

	// Role Management Routes
	roles := admin.Group("/roles")
	{
		roles.GET("", roleController.Index)
		roles.GET("/create", roleController.Create)
		roles.POST("/", roleController.Store)
		roles.GET("/:id", roleController.Show)
		roles.GET("/:id/edit", roleController.Edit)
		roles.PUT("/:id", roleController.Update)
		roles.DELETE("/:id", roleController.Destroy)
		roles.POST("/:id/permissions", roleController.AssignPermission)
		roles.DELETE("/:id/permissions/:permission_id", roleController.RevokePermission)
		roles.POST("/:id/clone", roleController.Clone)
	}

	// Permission Management Routes
	permissions := admin.Group("/permissions")
	{
		permissions.GET("", permissionController.Index)
		permissions.GET("/create", permissionController.Create)
		permissions.POST("/", permissionController.Store)
		permissions.GET("/:id", permissionController.Show)
		permissions.GET("/:id/edit", permissionController.Edit)
		permissions.PUT("/:id", permissionController.Update)
		permissions.DELETE("/:id", permissionController.Destroy)
	}

	// Tenant Management Routes
	tenants := admin.Group("/tenants")
	{
		tenants.GET("", tenantController.Index)
		tenants.GET("/create", tenantController.Create)
		tenants.POST("/", tenantController.Store)
		tenants.GET("/:id", tenantController.Show)
		tenants.GET("/:id/edit", tenantController.Edit)
		tenants.PUT("/:id", tenantController.Update)
		tenants.DELETE("/:id", tenantController.Destroy)
		tenants.GET("/:id/users", tenantController.GetTenantUsers)
		tenants.GET("/:id/users/add", tenantController.AddUser)
		tenants.POST("/:id/users", tenantController.StoreUser)
		tenants.DELETE("/:id/users/:user_id", tenantController.RemoveUser)
		tenants.PUT("/:id/users/:user_id/role", tenantController.UpdateUserRole)
		tenants.GET("/:id/settings", tenantController.Settings)
	}

	// Activity Logs
	admin.GET("/activity", func(c *gin.Context) {
		c.HTML(200, "admin/activity", gin.H{
			"title": "Activity Logs",
		})
	})

	// Settings
	admin.GET("/settings", func(c *gin.Context) {
		c.HTML(200, "admin/settings", gin.H{
			"title": "System Settings",
		})
	})
}
