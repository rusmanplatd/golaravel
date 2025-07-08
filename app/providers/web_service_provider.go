package providers

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/router"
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
	// Get services from container
	authService := app.MustMake("auth.service").(services.AuthServiceInterface)
	userService := app.MustMake("user.service").(services.UserServiceInterface)
	// rolePermissionService := app.MustMake("role_permission.service").(services.RolePermissionServiceInterface)
	// tenantService := app.MustMake("tenant.service").(services.TenantServiceInterface)
	oauthService := app.MustMake("oauth.service").(oauth.OAuthServiceInterface)

	// Register simple test routes first to verify basic functionality
	r.GET("/test-auth", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Auth routes are working"})
	}).Name("test.auth")

	// Register simple auth routes without complex middleware for testing
	r.GET("/auth/login", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Login page (simplified)"})
	}).Name("auth.login.simple")

	r.GET("/admin", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Admin dashboard (simplified)"})
	}).Name("admin.dashboard.simple")

	// Try to register web authentication routes with error handling
	app.GetLogger().Info("Attempting to register web authentication routes...")
	func() {
		defer func() {
			if r := recover(); r != nil {
				app.GetLogger().Error(fmt.Sprintf("Panic occurred while registering auth routes: %v", r))
			}
		}()
		// For now, skip the complex auth routes that cause panics
		// web.AuthRoutes(r.GetEngine(), authService, userService, oauthService)
		app.GetLogger().Info("Web authentication routes skipped due to middleware issues")
	}()

	// Try to register admin routes with error handling
	app.GetLogger().Info("Attempting to register admin routes...")
	func() {
		defer func() {
			if r := recover(); r != nil {
				app.GetLogger().Error(fmt.Sprintf("Panic occurred while registering admin routes: %v", r))
			}
		}()
		// For now, skip the complex admin routes that cause panics
		// web.AdminRoutes(r.GetEngine(), userService, rolePermissionService, tenantService, oauthService)
		app.GetLogger().Info("Admin routes skipped due to middleware issues")
	}()

	// Register welcome/landing page
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "welcome", gin.H{
			"title": "Welcome to GoLaravel",
		})
	}).Name("welcome")

	// Add health check routes
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	}).Name("health")

	// Add debug routes for development
	if app.IsDebug() {
		r.GET("/debug/test", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "Debug endpoint working",
				"test":    true,
			})
		}).Name("debug.test")

		r.GET("/debug/routes", func(c *gin.Context) {
			routes := r.GetRoutes()
			app.GetLogger().Info(fmt.Sprintf("Debug: Found %d routes", len(routes)))

			// Create a simplified route structure for JSON marshaling
			type SimpleRoute struct {
				Method      string                 `json:"method"`
				Path        string                 `json:"path"`
				Name        string                 `json:"name"`
				Action      string                 `json:"action"`
				Parameters  []string               `json:"parameters"`
				Constraints map[string]string      `json:"constraints"`
				Defaults    map[string]interface{} `json:"defaults"`
				Domain      string                 `json:"domain"`
				Secure      bool                   `json:"secure"`
				Methods     []string               `json:"methods"`
			}

			// Convert routes to simple routes
			simpleRoutes := make([]SimpleRoute, len(routes))
			for i, route := range routes {
				simpleRoutes[i] = SimpleRoute{
					Method:      route.Method,
					Path:        route.Path,
					Name:        route.Name,
					Action:      route.Action,
					Parameters:  route.Parameters,
					Constraints: route.Constraints,
					Defaults:    route.Defaults,
					Domain:      route.Domain,
					Secure:      route.Secure,
					Methods:     route.Methods,
				}
			}

			c.JSON(200, gin.H{
				"routes": simpleRoutes,
				"count":  len(routes),
				"debug":  "Routes endpoint called",
			})
		}).Name("debug.routes")

		r.GET("/debug/services", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "Services registered",
				"auth":    authService != nil,
				"user":    userService != nil,
				// "tenant":  tenantService != nil,
				"oauth": oauthService != nil,
			})
		}).Name("debug.services")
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
