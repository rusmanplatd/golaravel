package api

import (
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// RegisterAPIRoutes registers all API routes with proper controller dependencies
func RegisterAPIRoutes(
	r *router.Router,
	authService services.AuthServiceInterface,
	userService services.UserServiceInterface,
	tenantService services.TenantServiceInterface,
	notificationService services.NotificationServiceInterface,
	oauthService oauth.OAuthServiceInterface,
	broadcaster broadcasting.Broadcaster,
	wsHandler *broadcasting.WebSocketHandler,
	logger logger.Logger,
) {
	// Create controllers with dependencies
	authController := api.NewAuthController(authService)
	userController := api.NewUserController(userService)
	tenantController := api.NewTenantController(tenantService)
	notificationController := api.NewNotificationController(notificationService)
	oauthController := api.NewOAuthController(oauthService)
	webSocketController := api.NewWebSocketController(broadcaster, wsHandler, logger)
	fileController := api.NewFileController()

	// API v1 routes
	apiV1 := r.Group("/api/v1")

	// Apply rate limiting to all API routes
	apiV1.Use(middleware.RateLimitMiddleware(1000, 60)) // 1000 requests per minute

	// Basic health check for API
	apiV1.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"version": "v1",
			"message": "GoLaravel API is running",
		})
	})

	// Authentication routes (public)
	authGroup := apiV1.Group("/auth")
	{
		authGroup.POST("/register", authController.Register)
		authGroup.POST("/login", authController.Login)
		authGroup.POST("/forgot-password", authController.ForgotPassword)
		authGroup.POST("/reset-password", authController.ResetPassword)
		authGroup.POST("/verify-email", authController.VerifyEmail)
		authGroup.POST("/resend-verification", authController.ResendVerification)
		authGroup.POST("/refresh", authController.RefreshToken)

		// Protected auth routes
		protectedAuth := authGroup.Group("")
		protectedAuth.Use(middleware.AuthMiddleware(oauthService))
		{
			protectedAuth.GET("/profile", authController.GetProfile)
			protectedAuth.PUT("/profile", authController.UpdateProfile)
			protectedAuth.POST("/change-password", authController.ChangePassword)
			protectedAuth.POST("/logout", authController.Logout)
		}
	}

	// User routes (protected)
	userGroup := apiV1.Group("/users")
	userGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		// Basic user operations
		userGroup.GET("/", userController.Index)
		userGroup.POST("/", userController.Store)
		userGroup.GET("/:id", userController.Show)
		userGroup.PUT("/:id", userController.Update)
		userGroup.DELETE("/:id", userController.Destroy)

		// User actions
		userGroup.POST("/:id/activate", userController.Activate)
		userGroup.POST("/:id/change-password", userController.ChangePassword)
		userGroup.POST("/:id/reset-password", userController.ResetPassword)

		// User roles and permissions
		userGroup.GET("/:id/roles", userController.GetUserRoles)
		userGroup.POST("/:id/roles", userController.AssignRole)
		userGroup.DELETE("/:id/roles/:roleId", userController.RemoveRole)
		userGroup.PUT("/:id/roles", userController.SyncUserRoles)

		userGroup.GET("/:id/permissions", userController.GetUserPermissions)
		userGroup.GET("/:id/permissions/direct", userController.GetUserDirectPermissions)
		userGroup.GET("/:id/permissions/via-roles", userController.GetUserPermissionsViaRoles)
		userGroup.POST("/:id/permissions", userController.AssignPermission)
		userGroup.DELETE("/:id/permissions/:permissionId", userController.RemovePermission)
		userGroup.PUT("/:id/permissions", userController.SyncUserPermissions)

		// User profile and stats
		userGroup.GET("/:id/stats", userController.GetUserStats)
		userGroup.GET("/:id/activity", userController.GetUserActivity)
		userGroup.GET("/:id/login-history", userController.GetLoginHistory)
		userGroup.GET("/:id/sessions", userController.GetUserSessions)
		userGroup.GET("/:id/tenants", userController.GetUserTenants)
		userGroup.GET("/:id/tenants/:tenantId/role", userController.GetUserTenantRole)

		// Bulk operations (admin only)
		adminUserGroup := userGroup.Group("")
		adminUserGroup.Use(middleware.PermissionMiddleware("users.admin"))
		{
			adminUserGroup.POST("/bulk/activate", userController.BulkActivateUsers)
			adminUserGroup.POST("/bulk/deactivate", userController.BulkDeactivateUsers)
			adminUserGroup.POST("/bulk/assign-role", userController.BulkAssignRole)
			adminUserGroup.POST("/bulk/remove-role", userController.BulkRemoveRole)
			adminUserGroup.POST("/bulk/assign-permission", userController.BulkAssignPermission)
			adminUserGroup.POST("/bulk/remove-permission", userController.BulkRemovePermission)
			adminUserGroup.DELETE("/bulk/delete", userController.BulkDeleteUsers)
		}

		// Search and export
		userGroup.GET("/search", userController.SearchUsers)
		userGroup.GET("/export", userController.ExportUsers)
		userGroup.POST("/import", userController.ImportUsers)
		userGroup.GET("/import/template", userController.GetImportTemplate)
		userGroup.GET("/export/:format", userController.ExportUsersFormat)

		// Utility routes
		userGroup.GET("/by-email/:email", userController.GetUserByEmail)
		userGroup.GET("/by-role/:role", userController.GetUsersByRole)
		userGroup.GET("/by-permission/:permission", userController.GetUsersByPermission)
		userGroup.GET("/active", userController.GetActiveUsers)
		userGroup.GET("/inactive", userController.GetInactiveUsers)
		userGroup.GET("/recent", userController.GetRecentUsers)

		// Admin features
		adminGroup := userGroup.Group("")
		adminGroup.Use(middleware.PermissionMiddleware("users.admin"))
		{
			adminGroup.GET("/dashboard", userController.GetUserDashboard)
			adminGroup.GET("/analytics", userController.GetUserAnalytics)
			adminGroup.GET("/reports", userController.GetUserReports)
			adminGroup.POST("/:id/impersonate", userController.ImpersonateUser)
			adminGroup.POST("/stop-impersonation", userController.StopImpersonation)
			adminGroup.POST("/:id/force-logout", userController.ForceLogoutUser)
			adminGroup.POST("/:id/reset-2fa", userController.Reset2FA)
			adminGroup.GET("/:id/audit-log", userController.GetUserAuditLog)
		}
	}

	// Current user routes (me)
	meGroup := apiV1.Group("/me")
	meGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		meGroup.GET("/", userController.GetCurrentUser)
		meGroup.PUT("/", userController.UpdateCurrentUser)
		meGroup.POST("/change-password", userController.ChangeCurrentUserPassword)
		meGroup.POST("/avatar", userController.UpdateCurrentUserAvatar)
		meGroup.GET("/roles", userController.GetCurrentUserRoles)
		meGroup.GET("/permissions", userController.GetCurrentUserPermissions)
		meGroup.GET("/tenants", userController.GetCurrentUserTenants)
		meGroup.GET("/activity", userController.GetCurrentUserActivity)
		meGroup.GET("/sessions", userController.GetCurrentUserSessions)
		meGroup.DELETE("/sessions/:id", userController.RevokeSession)
		meGroup.DELETE("/sessions", userController.RevokeAllSessions)
	}

	// Tenant routes (protected)
	tenantGroup := apiV1.Group("/tenants")
	tenantGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		tenantGroup.GET("/", tenantController.GetTenants)
		tenantGroup.POST("/", tenantController.CreateTenant)
		tenantGroup.GET("/:id", tenantController.GetTenant)
		tenantGroup.PUT("/:id", tenantController.UpdateTenant)
		tenantGroup.DELETE("/:id", tenantController.DeleteTenant)

		// Tenant user management
		tenantGroup.GET("/:id/users", tenantController.GetTenantUsers)
		tenantGroup.POST("/:id/users", tenantController.AddUserToTenant)
		tenantGroup.DELETE("/:id/users/:userId", tenantController.RemoveUserFromTenant)
		tenantGroup.PUT("/:id/users/:userId/role", tenantController.UpdateUserRole)
		tenantGroup.GET("/:id/users/:userId/role", tenantController.GetUserRole)

		// Current tenant operations
		tenantGroup.GET("/current", tenantController.GetCurrentTenant)
		tenantGroup.GET("/current/users", tenantController.GetCurrentTenantUsers)
		tenantGroup.POST("/switch/:id", tenantController.SwitchTenant)
	}

	// User tenant routes
	userTenantGroup := apiV1.Group("/user-tenants")
	userTenantGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		userTenantGroup.GET("/", tenantController.GetUserTenants)
	}

	// Notification routes (protected)
	notificationGroup := apiV1.Group("/notifications")
	notificationGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		notificationGroup.GET("/", notificationController.GetNotifications)
		notificationGroup.GET("/channel/:channel", notificationController.GetNotificationsByChannel)
		notificationGroup.GET("/unread-count", notificationController.GetUnreadCount)
		notificationGroup.PUT("/:id/read", notificationController.MarkAsRead)
		notificationGroup.PUT("/:id/archive", notificationController.MarkAsArchived)
		notificationGroup.PUT("/mark-all-read", notificationController.MarkAllAsRead)
		notificationGroup.DELETE("/:id", notificationController.Delete)

		// Notification sending (admin only)
		adminNotificationGroup := notificationGroup.Group("")
		adminNotificationGroup.Use(middleware.PermissionMiddleware("notifications.send"))
		{
			adminNotificationGroup.POST("/send", notificationController.SendNotification)
			adminNotificationGroup.POST("/send-bulk", notificationController.SendBulkNotification)
			adminNotificationGroup.POST("/send-template", notificationController.SendFromTemplate)
			adminNotificationGroup.POST("/broadcast/:channel", notificationController.BroadcastToChannel)
			adminNotificationGroup.POST("/test-channel", notificationController.TestNotificationChannel)
		}

		// User preferences
		notificationGroup.GET("/preferences", notificationController.GetUserPreferences)
		notificationGroup.PUT("/preferences", notificationController.UpdateUserPreference)
		notificationGroup.GET("/delivery-status/:id", notificationController.GetDeliveryStatus)
		notificationGroup.GET("/channels", notificationController.GetAvailableChannels)
	}

	// File management routes (protected)
	fileGroup := apiV1.Group("/files")
	fileGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		fileGroup.POST("/upload", fileController.Upload)
		fileGroup.GET("/download", fileController.Download)
		fileGroup.GET("/info", fileController.GetFileInfo)
		fileGroup.GET("/list", fileController.ListFiles)
		fileGroup.DELETE("/delete", fileController.DeleteFile)
		fileGroup.POST("/directory", fileController.CreateDirectory)
		fileGroup.POST("/copy", fileController.CopyFile)
		fileGroup.POST("/move", fileController.MoveFile)
	}

	// OAuth routes (protected)
	oauthGroup := r.Group("/oauth")
	oauthGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		// OAuth clients
		oauthGroup.GET("/clients", oauthController.GetClients)
		oauthGroup.POST("/clients", oauthController.CreateClient)
		oauthGroup.GET("/clients/:id", oauthController.GetClient)
		oauthGroup.PUT("/clients/:id", oauthController.UpdateClient)
		oauthGroup.DELETE("/clients/:id", oauthController.DeleteClient)

		// Personal access tokens
		oauthGroup.GET("/personal-access-tokens", oauthController.GetPersonalAccessTokens)
		oauthGroup.POST("/personal-access-tokens", oauthController.CreatePersonalAccessToken)
		oauthGroup.DELETE("/personal-access-tokens/:id", oauthController.RevokePersonalAccessToken)

		// OAuth scopes
		oauthGroup.GET("/scopes", oauthController.GetScopes)
	}

	// OAuth public routes (no authentication required)
	oauthPublicGroup := r.Group("/oauth")
	{
		oauthPublicGroup.GET("/authorize", oauthController.Authorize)
		oauthPublicGroup.POST("/token", oauthController.Token)
		oauthPublicGroup.POST("/introspect", oauthController.Introspect)
		oauthPublicGroup.POST("/revoke", oauthController.Revoke)
	}

	// WebSocket and Broadcasting routes
	RegisterWebSocketRoutes(r, webSocketController)
	RegisterBroadcastingRoutes(r, webSocketController)
}

// RegisterWebSocketRoutes registers WebSocket routes for real-time communication
func RegisterWebSocketRoutes(r *router.Router, wsController *api.WebSocketController) {
	// WebSocket connection endpoint
	r.GET("/ws", wsController.HandleWebSocket)

	// Echo server compatible endpoints
	echo := r.Group("/app")
	{
		// WebSocket connection with app key
		echo.GET("/:key", wsController.HandleEchoWebSocket)
	}

	// Server-sent events endpoint for browsers that don't support WebSockets
	r.GET("/events", wsController.HandleServerSentEvents)
}

// RegisterBroadcastingRoutes registers broadcasting routes
func RegisterBroadcastingRoutes(r *router.Router, wsController *api.WebSocketController) {
	// Broadcasting endpoints
	broadcast := r.Group("/broadcasting")
	{
		// Channel authentication endpoint
		broadcast.POST("/auth", wsController.HandleChannelAuth)

		// WebSocket connection endpoint with app key
		broadcast.GET("/ws/:app_key", wsController.HandleEchoWebSocket)

		// Presence channel user info endpoint
		broadcast.GET("/channel/:channel/users", wsController.HandleChannelUsers)

		// Channel info endpoint
		broadcast.GET("/channel/:channel", wsController.HandleChannelInfo)

		// Trigger event endpoint (for server-side broadcasting)
		broadcast.POST("/events", wsController.HandleTriggerEvent)

		// Batch event endpoint
		broadcast.POST("/batch_events", wsController.HandleBatchEvents)
	}

	// Real-time API endpoints
	realtime := r.Group("/api/v1/realtime")
	{
		// Get connection info
		realtime.GET("/info", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"websocket_url": "/ws",
				"auth_endpoint": "/broadcasting/auth",
				"app_key":       "app-key", // This should come from config
				"cluster":       "mt1",     // This should come from config
			})
		})

		// Channel subscription endpoint (alternative to WebSocket)
		realtime.POST("/subscribe", wsController.HandleSubscribe)

		// Channel unsubscribe endpoint
		realtime.POST("/unsubscribe", wsController.HandleUnsubscribe)

		// Send message to channel
		realtime.POST("/channels/:channel/events", wsController.HandleSendMessage)
	}
}
