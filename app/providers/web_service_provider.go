package providers

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/router"
	"github.com/rusman-plat-d/golaravel/routes/web"
)

// WebServiceProvider provides web-specific services and routes
type WebServiceProvider struct{}

// NewWebServiceProvider creates a new web service provider
func NewWebServiceProvider() *WebServiceProvider {
	return &WebServiceProvider{}
}

// Register registers web services in the container
func (p *WebServiceProvider) Register(app *framework.Application) error {
	// Register web-specific middleware configuration
	app.Singleton("web.session.config", func() interface{} {
		return &middleware.WebSessionConfig{
			Name:      "golaravel_web_session",
			MaxAge:    86400 * 30, // 30 days
			Path:      "/",
			HTTPOnly:  true,
			SecretKey: app.GetConfig().App.Key, // Use app key from config
		}
	})

	// Register web middleware stack
	app.Singleton("web.middleware", func() interface{} {
		sessionConfig := app.MustMake("web.session.config").(*middleware.WebSessionConfig)
		return middleware.CreateWebMiddlewareGroup(sessionConfig)
	})

	return nil
}

// Boot boots the web service provider
func (p *WebServiceProvider) Boot(app *framework.Application) error {
	// Register web routes
	app.RegisterRoutes(func(r *router.Router) {
		p.registerWebRoutes(r, app)
	})

	return nil
}

// registerWebRoutes registers all web routes
func (p *WebServiceProvider) registerWebRoutes(r *router.Router, app *framework.Application) {
	// Get Gin engine for route registration
	ginEngine := r.GetEngine()

	// Get services from container
	authService := app.MustMake("auth.service").(services.AuthServiceInterface)
	userService := app.MustMake("user.service").(services.UserServiceInterface)
	rolePermissionService := app.MustMake("role_permission.service").(services.RolePermissionServiceInterface)
	tenantService := app.MustMake("tenant.service").(services.TenantServiceInterface)
	oauthService := app.MustMake("oauth.service").(oauth.OAuthServiceInterface)

	// Register web authentication routes
	web.AuthRoutes(ginEngine, authService, userService, oauthService)

	// Register admin routes
	web.AdminRoutes(ginEngine, userService, rolePermissionService, tenantService, oauthService)

	// Register welcome/landing page
	ginEngine.GET("/", func(c *gin.Context) {
		c.HTML(200, "welcome", gin.H{
			"title": "Welcome to GoLaravel",
		})
	})

	// Add health check routes
	ginEngine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Add debug routes for development
	if app.IsDebug() {
		ginEngine.GET("/debug/routes", func(c *gin.Context) {
			routes := r.GetRoutes()
			c.JSON(200, gin.H{
				"routes": routes,
				"count":  len(routes),
			})
		})

		ginEngine.GET("/debug/services", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "Services registered",
				"auth":    authService != nil,
				"user":    userService != nil,
				"tenant":  tenantService != nil,
				"oauth":   oauthService != nil,
			})
		})
	}
}

// GetOrder returns the boot order for this provider
func (p *WebServiceProvider) GetOrder() int {
	return 150 // Boot after core services and template provider
}

// GetName returns the name of this provider
func (p *WebServiceProvider) GetName() string {
	return "WebServiceProvider"
}

// GetDescription returns the description of this provider
func (p *WebServiceProvider) GetDescription() string {
	return "Provides web routes, middleware, and authentication for the web interface"
}

// GetDependencies returns the dependencies of this provider
func (p *WebServiceProvider) GetDependencies() []string {
	return []string{
		"router",
		"template.engine",
		"auth.service",
		"user.service",
		"role_permission.service",
		"tenant.service",
		"oauth.service",
	}
}

// IsDeferred returns whether this provider is deferred
func (p *WebServiceProvider) IsDeferred() bool {
	return false
}

// GetProvidedServices returns the services provided by this provider
func (p *WebServiceProvider) GetProvidedServices() []string {
	return []string{
		"web.routes",
		"web.middleware",
		"web.session.config",
	}
}
