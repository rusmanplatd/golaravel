package api

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/activity"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/storage"
)

// V1Routes registers all API v1 routes
func V1Routes(router *gin.Engine,
	app *framework.Application,
	userService services.UserServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	tenantService services.TenantServiceInterface,
	authService services.AuthServiceInterface,
	notificationService services.NotificationServiceInterface,
	oauthService oauth.OAuthServiceInterface,
	activityLogService *activity.ActivityLogService,
	storageService storage.Storage,
	meetingService services.MeetingServiceInterface,
	calendarService services.CalendarServiceInterface,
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
	fileUploadController := api.NewFileUploadController(
		storageService,
		userService,
	)
	meetingController := api.NewMeetingController(
		meetingService,
	)
	calendarController := api.NewCalendarController(
		calendarService,
	)
	calendarEventController := api.NewCalendarEventController(
		calendarService,
		app,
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
		roles.GET("/:id/permissions", roleController.GetPermissions)                          // Get role permissions
		roles.POST("/:id/permissions", roleController.AssignPermission)                       // Assign permission to role
		roles.DELETE("/:id/permissions/:permission_id", roleController.RevokePermission)      // Revoke permission from role
		roles.PUT("/:id/permissions", roleController.SyncPermissions)                         // Sync role permissions
		roles.POST("/:id/permissions/sync", roleController.SyncPermissions)                   // Alias for sync
		roles.POST("/:id/permissions/:permission_id/revoke", roleController.RevokePermission) // Alias for revoke

		// Role users
		roles.GET("/:id/users", roleController.GetUsers) // Get users with role

		// Additional Laravel-style endpoints
		roles.GET("/search", roleController.Search) // Search roles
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

		// Permission roles
		permissions.GET("/:id/roles", permissionController.GetRoles) // Get roles with permission

		// Permission users
		permissions.GET("/:id/users", permissionController.GetUsers) // Get users with permission

		// Additional Laravel-style endpoints
		permissions.GET("/search", permissionController.Search) // Search permissions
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
		tenants.PUT("/:id/users/:user_id", tenantController.UpdateUserRole)      // Update user role in tenant
		tenants.PUT("/:id/users/:user_id/role", tenantController.UpdateUserRole) // Alias for update role

		// Additional Laravel-style endpoints
		tenants.GET("/search", tenantController.Search) // Search tenants
		tenants.GET("/export", tenantController.Export) // Export tenants
	}

	// Notification API Routes
	notifications := protected.Group("/notifications")
	{
		notifications.GET("", notificationController.GetUserNotifications)   // List notifications with pagination
		notifications.PUT("/:id/read", notificationController.MarkAsRead)    // Mark notification as read
		notifications.PUT("/read-all", notificationController.MarkAllAsRead) // Mark all notifications as read

		// Additional Laravel-style endpoints
		notifications.POST("/:id/read", notificationController.MarkAsRead)    // Alias for mark as read
		notifications.POST("/read-all", notificationController.MarkAllAsRead) // Alias for mark all as read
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

	// Meeting API Routes
	meetings := protected.Group("/meetings")
	{
		meetings.GET("", meetingController.Index)          // List meetings with pagination
		meetings.POST("", meetingController.Store)         // Create meeting
		meetings.GET("/:id", meetingController.Show)       // Get meeting by ID
		meetings.PUT("/:id", meetingController.Update)     // Update meeting
		meetings.DELETE("/:id", meetingController.Destroy) // Delete meeting

		// Meeting participants
		meetings.GET("/:id/participants", meetingController.GetParticipants)                                // Get meeting participants
		meetings.POST("/:id/participants", meetingController.AddParticipant)                                // Add participant to meeting
		meetings.DELETE("/:id/participants/:participant_id", meetingController.RemoveParticipant)           // Remove participant from meeting
		meetings.PUT("/:id/participants/:participant_id/status", meetingController.UpdateParticipantStatus) // Update participant status

		// Meeting actions
		meetings.POST("/:id/start", meetingController.StartMeeting)   // Start meeting
		meetings.POST("/:id/end", meetingController.EndMeeting)       // End meeting
		meetings.POST("/:id/cancel", meetingController.CancelMeeting) // Cancel meeting

		// Meeting filters
		meetings.GET("/upcoming", meetingController.GetUpcomingMeetings)      // Get upcoming meetings
		meetings.GET("/past", meetingController.GetPastMeetings)              // Get past meetings
		meetings.GET("/date-range", meetingController.GetMeetingsByDateRange) // Get meetings by date range
		meetings.GET("/search", meetingController.SearchMeetings)             // Search meetings

		// LiveKit integration
		meetings.POST("/:id/livekit/enable", meetingController.EnableLiveKit)                                         // Enable LiveKit for meeting
		meetings.POST("/:id/livekit/disable", meetingController.DisableLiveKit)                                       // Disable LiveKit for meeting
		meetings.POST("/:id/recording/enable", meetingController.EnableRecording)                                     // Enable recording for meeting
		meetings.POST("/:id/recording/disable", meetingController.DisableRecording)                                   // Disable recording for meeting
		meetings.PUT("/:id/participants/:participant_id/permissions", meetingController.UpdateParticipantPermissions) // Update participant permissions

		// Calendar integration
		meetings.POST("/:id/calendar-event", meetingController.CreateCalendarEvent) // Create calendar event from meeting

		// Meeting resources
		meetings.GET("/:id/resources", meetingController.GetResources)                   // Get meeting resources
		meetings.POST("/:id/resources", meetingController.AddResource)                   // Add resource to meeting
		meetings.PUT("/:id/resources/:resource_id", meetingController.UpdateResource)    // Update resource
		meetings.DELETE("/:id/resources/:resource_id", meetingController.RemoveResource) // Remove resource from meeting

		// Breakout rooms
		meetings.GET("/:id/breakout-rooms", meetingController.GetBreakoutRooms)                     // Get breakout rooms
		meetings.POST("/:id/breakout-rooms/enable", meetingController.EnableBreakoutRooms)          // Enable breakout rooms
		meetings.POST("/:id/breakout-rooms/disable", meetingController.DisableBreakoutRooms)        // Disable breakout rooms
		meetings.POST("/:id/breakout-rooms/assign", meetingController.AssignUserToBreakoutRoom)     // Assign user to breakout room
		meetings.POST("/:id/breakout-rooms/auto-assign", meetingController.AutoAssignBreakoutRooms) // Auto-assign users to breakout rooms
	}

	// Meeting Template API Routes
	// Initialize Meeting Template controller
	meetingTemplateController := api.NewMeetingTemplateController(app)
	templates := protected.Group("/meeting-templates")
	{
		templates.GET("", meetingTemplateController.Index)          // List templates with pagination
		templates.POST("", meetingTemplateController.Store)         // Create template
		templates.GET("/:id", meetingTemplateController.Show)       // Get template by ID
		templates.PUT("/:id", meetingTemplateController.Update)     // Update template
		templates.DELETE("/:id", meetingTemplateController.Destroy) // Delete template

		// Template participants
		templates.GET("/:id/participants", meetingTemplateController.GetParticipants)                      // Get template participants
		templates.POST("/:id/participants", meetingTemplateController.AddParticipant)                      // Add participant to template
		templates.DELETE("/:id/participants/:participant_id", meetingTemplateController.RemoveParticipant) // Remove participant from template

		// Template resources
		templates.GET("/:id/resources", meetingTemplateController.GetResources)                   // Get template resources
		templates.POST("/:id/resources", meetingTemplateController.AddResource)                   // Add resource to template
		templates.PUT("/:id/resources/:resource_id", meetingTemplateController.UpdateResource)    // Update resource
		templates.DELETE("/:id/resources/:resource_id", meetingTemplateController.RemoveResource) // Remove resource from template

		// Template operations
		templates.POST("/:id/clone", meetingTemplateController.CloneTemplate)          // Clone template
		templates.POST("/:id/create-meeting", meetingTemplateController.CreateMeeting) // Create meeting from template

		// Template filters
		templates.GET("/user", meetingTemplateController.GetUserTemplates)                 // Get user templates
		templates.GET("/category", meetingTemplateController.GetTemplatesByCategory)       // Get templates by category
		templates.GET("/default", meetingTemplateController.GetDefaultTemplates)           // Get default templates
		templates.GET("/organization", meetingTemplateController.GetOrganizationTemplates) // Get organization-wide templates
		templates.GET("/search", meetingTemplateController.SearchTemplates)                // Search templates
	}

	// LiveKit API Routes
	// Initialize LiveKit controller
	livekitController := api.NewLiveKitController(app)
	livekit := protected.Group("/livekit")
	{
		livekit.GET("/rooms", livekitController.GetRooms)                                          // List all rooms
		livekit.POST("/rooms", livekitController.CreateRoom)                                       // Create a new room
		livekit.DELETE("/rooms/:name", livekitController.DeleteRoom)                               // Delete a room
		livekit.GET("/rooms/:name", livekitController.GetRoom)                                     // Get room details
		livekit.GET("/rooms/:name/participants", livekitController.ListParticipants)               // List participants in a room
		livekit.DELETE("/rooms/:name/participants/:identity", livekitController.RemoveParticipant) // Remove participant from room
		livekit.POST("/token", livekitController.CreateToken)                                      // Create access token

		// Integration with meetings
		livekit.POST("/meetings/:id/room", livekitController.CreateRoomForMeeting)   // Create a LiveKit room for a meeting
		livekit.POST("/meetings/:id/token", livekitController.CreateTokenForMeeting) // Create a token for a meeting participant
	}

	// Recording API Routes
	// Initialize Recording controller
	recordingController := api.NewRecordingController(app)
	recordings := protected.Group("/recordings")
	{
		recordings.POST("", recordingController.StartRecording)                    // Start recording a room
		recordings.POST("/stop", recordingController.StopRecording)                // Stop recording a room
		recordings.GET("/:id", recordingController.GetRecording)                   // Get recording by ID
		recordings.GET("", recordingController.ListRecordings)                     // List recordings for a room
		recordings.DELETE("/:id", recordingController.DeleteRecording)             // Delete a recording
		recordings.POST("/:id/transcript", recordingController.GenerateTranscript) // Generate transcript for a recording
		recordings.GET("/:id/stats", recordingController.GetRecordingStats)        // Get recording statistics

		// Integration with meetings
		recordings.POST("/meetings/:id/start", recordingController.StartMeetingRecording) // Start recording a meeting
		recordings.POST("/meetings/:id/stop", recordingController.StopMeetingRecording)   // Stop recording a meeting
	}

	// Calendar API Routes
	calendars := protected.Group("/calendars")
	{
		calendars.GET("", calendarController.Index)          // List calendars with pagination
		calendars.POST("", calendarController.Store)         // Create calendar
		calendars.GET("/:id", calendarController.Show)       // Get calendar by ID
		calendars.PUT("/:id", calendarController.Update)     // Update calendar
		calendars.DELETE("/:id", calendarController.Destroy) // Delete calendar

		// Calendar events
		calendars.GET("/:id/events", calendarController.GetEvents) // Get calendar events

		// Calendar sharing
		calendars.POST("/:id/share", calendarController.ShareCalendar)          // Share calendar with user
		calendars.DELETE("/:id/share/:user_id", calendarController.RemoveShare) // Remove calendar share
		calendars.PUT("/:id/share/:user_id", calendarController.UpdateShare)    // Update calendar share permission
		calendars.GET("/:id/shares", calendarController.GetShares)              // Get calendar shares

		// User calendars
		calendars.GET("/user", calendarController.GetUserCalendars)     // Get user calendars
		calendars.GET("/shared", calendarController.GetSharedCalendars) // Get calendars shared with user
	}

	// Calendar Event API Routes
	events := protected.Group("/calendar-events")
	{
		events.GET("", calendarEventController.Index)          // List events with pagination
		events.POST("", calendarEventController.Store)         // Create event
		events.GET("/:id", calendarEventController.Show)       // Get event by ID
		events.PUT("/:id", calendarEventController.Update)     // Update event
		events.DELETE("/:id", calendarEventController.Destroy) // Delete event

		// Event attendees
		events.GET("/:id/attendees", calendarEventController.GetAttendees)                             // Get event attendees
		events.POST("/:id/attendees", calendarEventController.AddAttendee)                             // Add attendee to event
		events.DELETE("/:id/attendees/:attendee_id", calendarEventController.RemoveAttendee)           // Remove attendee from event
		events.PUT("/:id/attendees/:attendee_id/status", calendarEventController.UpdateAttendeeStatus) // Update attendee status

		// Event filters
		events.GET("/date-range", calendarEventController.GetEventsByDateRange) // Get events by date range
		events.GET("/upcoming", calendarEventController.GetUpcomingEvents)      // Get upcoming events
		events.GET("/search", calendarEventController.SearchEvents)             // Search events

		// LiveKit integration
		events.POST("/:id/livekit/enable", calendarEventController.EnableLiveKit)                                // Enable LiveKit for event
		events.POST("/:id/livekit/disable", calendarEventController.DisableLiveKit)                              // Disable LiveKit for event
		events.POST("/:id/livekit/token", calendarEventController.CreateLiveKitToken)                            // Create LiveKit token for event
		events.PUT("/:id/attendees/:attendee_id/permissions", calendarEventController.UpdateAttendeePermissions) // Update attendee permissions

		// Meeting integration
		events.POST("/from-meeting", calendarEventController.CreateFromMeeting)   // Create event from meeting
		events.POST("/:id/sync-meeting", calendarEventController.SyncWithMeeting) // Sync event with meeting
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
