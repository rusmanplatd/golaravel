package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
)

// SetupOAuthRoutes sets up OAuth2 routes similar to Laravel Passport
func SetupOAuthRoutes(router *gin.Engine, oauthController *api.OAuthController, oauthService oauth.OAuthServiceInterface) {
	// OAuth route group
	oauthGroup := router.Group("/oauth")

	// Apply rate limiting middleware to OAuth routes
	oauthGroup.Use(middleware.RateLimitMiddleware(100, 60)) // 100 requests per minute

	// Public OAuth endpoints (no authentication required)
	// These are standard OAuth2 endpoints
	oauthGroup.POST("/token", oauthController.Token)           // RFC 6749 - Token endpoint
	oauthGroup.POST("/introspect", oauthController.Introspect) // RFC 7662 - Token introspection
	oauthGroup.POST("/revoke", oauthController.Revoke)         // RFC 7009 - Token revocation
	oauthGroup.GET("/scopes", oauthController.GetScopes)       // Available scopes

	// Authorization endpoint (requires authentication)
	authGroup := oauthGroup.Group("")
	authGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		authGroup.GET("/authorize", oauthController.Authorize) // RFC 6749 - Authorization endpoint
	}

	// Client management endpoints (requires authentication)
	clientGroup := oauthGroup.Group("/clients")
	clientGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		clientGroup.GET("", oauthController.GetClients)          // Get user's clients
		clientGroup.POST("", oauthController.CreateClient)       // Create new client
		clientGroup.GET("/:id", oauthController.GetClient)       // Get specific client
		clientGroup.PUT("/:id", oauthController.UpdateClient)    // Update client
		clientGroup.DELETE("/:id", oauthController.DeleteClient) // Delete client
	}

	// Personal access token endpoints (requires authentication)
	tokenGroup := oauthGroup.Group("/personal-access-tokens")
	tokenGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		tokenGroup.GET("", oauthController.GetPersonalAccessTokens)          // Get user's personal access tokens
		tokenGroup.POST("", oauthController.CreatePersonalAccessToken)       // Create personal access token
		tokenGroup.DELETE("/:id", oauthController.RevokePersonalAccessToken) // Revoke personal access token
	}
}

// SetupOAuthAPIRoutes sets up OAuth API routes under /api/oauth prefix
func SetupOAuthAPIRoutes(router *gin.Engine, oauthController *api.OAuthController, oauthService oauth.OAuthServiceInterface) {
	// API OAuth route group
	apiOAuthGroup := router.Group("/api/oauth")

	// Apply rate limiting middleware
	apiOAuthGroup.Use(middleware.RateLimitMiddleware(100, 60))

	// Public endpoints
	apiOAuthGroup.POST("/token", oauthController.Token)
	apiOAuthGroup.POST("/introspect", oauthController.Introspect)
	apiOAuthGroup.POST("/revoke", oauthController.Revoke)
	apiOAuthGroup.GET("/scopes", oauthController.GetScopes)

	// Protected endpoints
	protectedGroup := apiOAuthGroup.Group("")
	protectedGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		protectedGroup.GET("/authorize", oauthController.Authorize)

		// Client management
		protectedGroup.GET("/clients", oauthController.GetClients)
		protectedGroup.POST("/clients", oauthController.CreateClient)
		protectedGroup.GET("/clients/:id", oauthController.GetClient)
		protectedGroup.PUT("/clients/:id", oauthController.UpdateClient)
		protectedGroup.DELETE("/clients/:id", oauthController.DeleteClient)

		// Personal access tokens
		protectedGroup.GET("/personal-access-tokens", oauthController.GetPersonalAccessTokens)
		protectedGroup.POST("/personal-access-tokens", oauthController.CreatePersonalAccessToken)
		protectedGroup.DELETE("/personal-access-tokens/:id", oauthController.RevokePersonalAccessToken)
	}
}

// SetupOAuthWebRoutes sets up OAuth web routes for authorization flows
func SetupOAuthWebRoutes(router *gin.Engine, oauthController *api.OAuthController, oauthService oauth.OAuthServiceInterface) {
	// Web OAuth routes for authorization flows
	webOAuthGroup := router.Group("/oauth")

	// Authorization endpoint with HTML response
	webOAuthGroup.GET("/authorize", middleware.AuthMiddleware(oauthService), func(c *gin.Context) {
		// This could render an authorization consent page
		// For now, delegate to the API controller
		oauthController.Authorize(c)
	})

	// OAuth client management pages (if you want web interface)
	clientWebGroup := webOAuthGroup.Group("/clients")
	clientWebGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		// These could render HTML pages for client management
		clientWebGroup.GET("", func(c *gin.Context) {
			// Render clients list page or redirect to API
			c.Redirect(302, "/api/oauth/clients")
		})

		clientWebGroup.GET("/:id", func(c *gin.Context) {
			// Render client details page or redirect to API
			clientID := c.Param("id")
			c.Redirect(302, "/api/oauth/clients/"+clientID)
		})
	}

	// Personal access tokens management page
	tokenWebGroup := webOAuthGroup.Group("/personal-access-tokens")
	tokenWebGroup.Use(middleware.AuthMiddleware(oauthService))
	{
		tokenWebGroup.GET("", func(c *gin.Context) {
			// Render personal access tokens page or redirect to API
			c.Redirect(302, "/api/oauth/personal-access-tokens")
		})
	}
}
