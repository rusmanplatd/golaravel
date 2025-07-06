package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
)

// RegisterTenantRoutes registers all tenant-related routes
func RegisterTenantRoutes(
	router *gin.Engine,
	tenantController *api.TenantController,
	tenantService services.TenantServiceInterface,
	oauthService oauth.OAuthServiceInterface,
	logger logger.Logger,
) {
	// Create tenant middleware
	tenantMiddleware := middleware.NewTenantMiddleware(tenantService, logger)

	// API routes group
	apiGroup := router.Group("/api")
	{
		// Apply rate limiting
		apiGroup.Use(middleware.RateLimitMiddleware(100, 60)) // 100 requests per minute

		// Public tenant routes (no authentication required)
		// These routes might be used for tenant discovery or public information
		// For now, we'll keep them minimal

		// Protected tenant management routes (authentication required)
		protectedTenantGroup := apiGroup.Group("/tenants")
		protectedTenantGroup.Use(middleware.AuthMiddleware(oauthService))
		{
			// Tenant CRUD operations
			protectedTenantGroup.POST("", tenantController.CreateTenant)       // Create tenant
			protectedTenantGroup.GET("", tenantController.GetTenants)          // List all tenants
			protectedTenantGroup.GET("/:id", tenantController.GetTenant)       // Get tenant by ID
			protectedTenantGroup.PUT("/:id", tenantController.UpdateTenant)    // Update tenant (owner only)
			protectedTenantGroup.DELETE("/:id", tenantController.DeleteTenant) // Delete tenant (owner only)

			// Tenant user management
			protectedTenantGroup.GET("/:id/users", tenantController.GetTenantUsers)                  // Get tenant users
			protectedTenantGroup.POST("/:id/users", tenantController.AddUserToTenant)                // Add user to tenant
			protectedTenantGroup.DELETE("/:id/users/:userId", tenantController.RemoveUserFromTenant) // Remove user from tenant
			protectedTenantGroup.PUT("/:id/users/:userId/role", tenantController.UpdateUserRole)     // Update user role
		}

		// User tenant routes (user's own tenant operations)
		userTenantGroup := apiGroup.Group("/user/tenants")
		userTenantGroup.Use(middleware.AuthMiddleware(oauthService))
		{
			userTenantGroup.GET("", tenantController.GetUserTenants)                 // Get user's tenants
			userTenantGroup.POST("/:tenantId/switch", tenantController.SwitchTenant) // Switch active tenant
		}

		// Current tenant context routes (requires tenant resolution)
		currentTenantGroup := apiGroup.Group("/tenant")
		currentTenantGroup.Use(middleware.AuthMiddleware(oauthService))
		{
			// Routes that work with tenant resolved by header
			headerTenantGroup := currentTenantGroup.Group("")
			headerTenantGroup.Use(tenantMiddleware.ResolveTenantByHeader())
			headerTenantGroup.Use(tenantMiddleware.RequireTenantAccess())
			{
				headerTenantGroup.GET("/current", tenantController.GetCurrentTenant)    // Get current tenant
				headerTenantGroup.GET("/users", tenantController.GetCurrentTenantUsers) // Get current tenant users
				headerTenantGroup.GET("/user/role", tenantController.GetUserRole)       // Get user's role in current tenant
			}
		}
	}

	// Subdomain-based tenant routes (tenant.example.com)
	subdomainTenantGroup := router.Group("")
	subdomainTenantGroup.Use(tenantMiddleware.ResolveTenantBySubdomain())
	{
		// Public routes for subdomain tenants
		subdomainPublicGroup := subdomainTenantGroup.Group("/api")
		{
			// Public tenant information
			subdomainPublicGroup.GET("/tenant/info", tenantController.GetCurrentTenant)
		}

		// Protected routes for subdomain tenants
		subdomainProtectedGroup := subdomainTenantGroup.Group("/api")
		subdomainProtectedGroup.Use(middleware.AuthMiddleware(oauthService))
		subdomainProtectedGroup.Use(tenantMiddleware.RequireTenantAccess())
		{
			// Tenant-scoped operations
			subdomainProtectedGroup.GET("/tenant", tenantController.GetCurrentTenant)
			subdomainProtectedGroup.GET("/tenant/users", tenantController.GetCurrentTenantUsers)
			subdomainProtectedGroup.GET("/tenant/user/role", tenantController.GetUserRole)

			// Admin-only routes (require admin role in tenant)
			adminGroup := subdomainProtectedGroup.Group("")
			adminGroup.Use(tenantMiddleware.RequireTenantAdmin())
			{
				adminGroup.POST("/tenant/users", tenantController.AddUserToTenant)
				adminGroup.DELETE("/tenant/users/:userId", tenantController.RemoveUserFromTenant)
				adminGroup.PUT("/tenant/users/:userId/role", tenantController.UpdateUserRole)
			}

			// Owner-only routes (require owner role in tenant)
			ownerGroup := subdomainProtectedGroup.Group("")
			ownerGroup.Use(tenantMiddleware.RequireTenantOwner())
			{
				ownerGroup.PUT("/tenant", tenantController.UpdateTenant)
				ownerGroup.DELETE("/tenant", tenantController.DeleteTenant)
			}
		}
	}

	// Custom domain-based tenant routes (custom.domain.com)
	domainTenantGroup := router.Group("")
	domainTenantGroup.Use(tenantMiddleware.ResolveTenantByDomain())
	{
		// Public routes for custom domain tenants
		domainPublicGroup := domainTenantGroup.Group("/api")
		{
			// Public tenant information
			domainPublicGroup.GET("/tenant/info", tenantController.GetCurrentTenant)
		}

		// Protected routes for custom domain tenants
		domainProtectedGroup := domainTenantGroup.Group("/api")
		domainProtectedGroup.Use(middleware.AuthMiddleware(oauthService))
		domainProtectedGroup.Use(tenantMiddleware.RequireTenantAccess())
		{
			// Tenant-scoped operations
			domainProtectedGroup.GET("/tenant", tenantController.GetCurrentTenant)
			domainProtectedGroup.GET("/tenant/users", tenantController.GetCurrentTenantUsers)
			domainProtectedGroup.GET("/tenant/user/role", tenantController.GetUserRole)

			// Admin-only routes (require admin role in tenant)
			adminGroup := domainProtectedGroup.Group("")
			adminGroup.Use(tenantMiddleware.RequireTenantAdmin())
			{
				adminGroup.POST("/tenant/users", tenantController.AddUserToTenant)
				adminGroup.DELETE("/tenant/users/:userId", tenantController.RemoveUserFromTenant)
				adminGroup.PUT("/tenant/users/:userId/role", tenantController.UpdateUserRole)
			}

			// Owner-only routes (require owner role in tenant)
			ownerGroup := domainProtectedGroup.Group("")
			ownerGroup.Use(tenantMiddleware.RequireTenantOwner())
			{
				ownerGroup.PUT("/tenant", tenantController.UpdateTenant)
				ownerGroup.DELETE("/tenant", tenantController.DeleteTenant)
			}
		}
	}
}

// RegisterTenantWebRoutes registers web routes for tenant management
func RegisterTenantWebRoutes(
	router *gin.Engine,
	tenantController *api.TenantController,
	tenantService services.TenantServiceInterface,
	oauthService oauth.OAuthServiceInterface,
	logger logger.Logger,
) {
	// Create tenant middleware
	tenantMiddleware := middleware.NewTenantMiddleware(tenantService, logger)

	// Web routes for tenant management dashboard
	webGroup := router.Group("/web")
	webGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		// Tenant management pages
		tenantGroup := webGroup.Group("/tenants")
		{
			// These would render HTML pages for tenant management
			// For now, we'll redirect to API endpoints or return JSON
			tenantGroup.GET("", func(c *gin.Context) {
				// Redirect to API or render tenant list page
				c.Redirect(302, "/api/user/tenants")
			})

			tenantGroup.GET("/:id", func(c *gin.Context) {
				// Redirect to API or render tenant details page
				tenantID := c.Param("id")
				c.Redirect(302, "/api/tenants/"+tenantID)
			})
		}

		// Current tenant web routes
		currentTenantGroup := webGroup.Group("/tenant")
		currentTenantGroup.Use(tenantMiddleware.ResolveTenantByHeader())
		currentTenantGroup.Use(tenantMiddleware.RequireTenantAccess())
		{
			currentTenantGroup.GET("", func(c *gin.Context) {
				// Render tenant dashboard
				c.Redirect(302, "/api/tenant/current")
			})

			currentTenantGroup.GET("/users", func(c *gin.Context) {
				// Render tenant users page
				c.Redirect(302, "/api/tenant/users")
			})
		}
	}
}
