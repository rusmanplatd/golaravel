package api

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
)

// RegisterBrandVerificationRoutes registers brand verification routes
func RegisterBrandVerificationRoutes(
	router *gin.RouterGroup,
	oauthService oauth.OAuthServiceInterface,
	db *database.Database,
) {
	// Create brand verification service
	brandVerificationService := oauth.NewBrandVerificationService(db)

	// Public brand verification endpoints
	router.GET("/clients/:client_id/verification/status", func(ctx *gin.Context) {
		brandVerificationController := api.NewBrandVerificationController(
			brandVerificationService,
			oauthService,
		)
		brandVerificationController.CheckVerificationStatus(ctx)
	})

	router.GET("/verification/requirements", func(ctx *gin.Context) {
		brandVerificationController := api.NewBrandVerificationController(
			brandVerificationService,
			oauthService,
		)
		brandVerificationController.GetVerificationRequirements(ctx)
	})

	// Protected brand verification endpoints
	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleware(oauthService))
	{
		// Client verification management
		protected.POST("/clients/:client_id/verification", func(ctx *gin.Context) {
			brandVerificationController := api.NewBrandVerificationController(
				brandVerificationService,
				oauthService,
			)
			brandVerificationController.SubmitVerification(ctx)
		})

		protected.GET("/clients/:client_id/verification", func(ctx *gin.Context) {
			brandVerificationController := api.NewBrandVerificationController(
				brandVerificationService,
				oauthService,
			)
			brandVerificationController.GetVerificationStatus(ctx)
		})

		protected.POST("/clients/:client_id/verification/verify-domain", func(ctx *gin.Context) {
			brandVerificationController := api.NewBrandVerificationController(
				brandVerificationService,
				oauthService,
			)
			brandVerificationController.VerifyDomain(ctx)
		})
	}

	// Admin brand verification endpoints
	admin := router.Group("/admin")
	admin.Use(middleware.AuthMiddleware(oauthService))
	admin.Use(middleware.RoleMiddleware("admin"))
	{
		admin.GET("/oauth/verifications", func(ctx *gin.Context) {
			brandVerificationController := api.NewBrandVerificationController(
				brandVerificationService,
				oauthService,
			)
			brandVerificationController.ListPendingVerifications(ctx)
		})

		admin.POST("/oauth/verifications/:verification_id/review", func(ctx *gin.Context) {
			brandVerificationController := api.NewBrandVerificationController(
				brandVerificationService,
				oauthService,
			)
			brandVerificationController.ReviewVerification(ctx)
		})
	}
}

// RegisterDeviceAuthorizationRoutes registers device authorization routes
func RegisterDeviceAuthorizationRoutes(
	router *gin.RouterGroup,
	oauthService oauth.OAuthServiceInterface,
	db *database.Database,
) {
	// Create device authorization service
	deviceAuthService := oauth.NewDeviceAuthorizationService(db, oauthService)

	// Public device authorization endpoints
	router.POST("/device/authorize", func(ctx *gin.Context) {
		deviceAuthController := api.NewDeviceAuthorizationController(
			deviceAuthService,
			oauthService,
		)
		deviceAuthController.InitiateDeviceAuthorization(ctx)
	})

	router.POST("/device/token", func(ctx *gin.Context) {
		deviceAuthController := api.NewDeviceAuthorizationController(
			deviceAuthService,
			oauthService,
		)
		deviceAuthController.PollDeviceToken(ctx)
	})

	// Protected device authorization endpoints
	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleware(oauthService))
	{
		// User device authorization endpoints
		protected.GET("/device/info", func(ctx *gin.Context) {
			deviceAuthController := api.NewDeviceAuthorizationController(
				deviceAuthService,
				oauthService,
			)
			deviceAuthController.GetDeviceAuthorizationInfo(ctx)
		})

		protected.PUT("/device/authorize", func(ctx *gin.Context) {
			deviceAuthController := api.NewDeviceAuthorizationController(
				deviceAuthService,
				oauthService,
			)
			deviceAuthController.AuthorizeDevice(ctx)
		})
	}

	// Admin device authorization endpoints
	admin := router.Group("/admin")
	admin.Use(middleware.AuthMiddleware(oauthService))
	admin.Use(middleware.RoleMiddleware("admin"))
	{
		admin.GET("/oauth/device/stats", func(ctx *gin.Context) {
			deviceAuthController := api.NewDeviceAuthorizationController(
				deviceAuthService,
				oauthService,
			)
			deviceAuthController.GetDeviceCodeStats(ctx)
		})

		admin.POST("/oauth/device/cleanup", func(ctx *gin.Context) {
			deviceAuthController := api.NewDeviceAuthorizationController(
				deviceAuthService,
				oauthService,
			)
			deviceAuthController.CleanupExpiredDeviceCodes(ctx)
		})
	}
}

// RegisterOAuthAdminRoutes registers OAuth admin routes
func RegisterOAuthAdminRoutes(
	router *gin.RouterGroup,
	oauthService oauth.OAuthServiceInterface,
	db *database.Database,
) {
	// Create services
	securityService := oauth.NewSecurityService(db)
	brandVerificationService := oauth.NewBrandVerificationService(db)
	deviceAuthService := oauth.NewDeviceAuthorizationService(db, oauthService)

	// Admin OAuth endpoints
	admin := router.Group("/admin/oauth")
	admin.Use(middleware.AuthMiddleware(oauthService))
	admin.Use(middleware.RoleMiddleware("admin"))
	{
		oauthAdminController := api.NewOAuthAdminController(
			oauthService,
			securityService,
			brandVerificationService,
			deviceAuthService,
		)

		// Dashboard and overview
		admin.GET("/dashboard", oauthAdminController.GetDashboard)

		// Client management
		admin.GET("/clients", oauthAdminController.ListClients)
		admin.GET("/clients/:client_id", oauthAdminController.GetClientDetails)
		admin.PUT("/clients/:client_id/status", oauthAdminController.UpdateClientStatus)

		// Token management
		admin.GET("/tokens", oauthAdminController.GetTokens)
		admin.POST("/tokens/:token_id/revoke", oauthAdminController.RevokeToken)

		// System policies
		admin.GET("/policies", oauthAdminController.GetSystemPolicies)
		admin.PUT("/policies", oauthAdminController.UpdateSystemPolicies)

		// Audit logs
		admin.GET("/audit-logs", oauthAdminController.GetAuditLogs)
	}
}
