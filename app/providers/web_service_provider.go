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

	// Get the Gin engine for middleware registration
	ginEngine := r.GetEngine()

	// Create web session configuration
	sessionConfig := &middleware.WebSessionConfig{
		Name:      "golaravel_web_session",
		MaxAge:    86400 * 30, // 30 days
		Path:      "/",
		HTTPOnly:  true,
		SecretKey: app.GetConfig().App.Key, // Use app key from config
	}

	// Create web middleware stack
	webMiddleware := []gin.HandlerFunc{
		middleware.WebSessionMiddleware(sessionConfig),
		middleware.WebFlashMiddleware(),
		middleware.WebOldInputMiddleware(),
		middleware.WebValidationErrorsMiddleware(),
	}

	// Register simple test routes first to verify basic functionality
	r.GET("/test-auth", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Auth routes are working"})
	}).Name("test.auth")

	// Create auth route group with web middleware
	authGroup := ginEngine.Group("/auth")
	authGroup.Use(webMiddleware...)
	{
		// Guest routes (no authentication required)
		authGroup.GET("/login", func(c *gin.Context) {
			c.HTML(200, "auth.login", gin.H{
				"title":      "Login",
				"csrf_token": p.generateCSRFToken(c), // Generate CSRF token
			})
		})
		authGroup.GET("/register", func(c *gin.Context) {
			c.HTML(200, "auth.register", gin.H{
				"title":      "Register",
				"csrf_token": p.generateCSRFToken(c), // Generate CSRF token
			})
		})
		authGroup.GET("/forgot-password", func(c *gin.Context) {
			c.HTML(200, "auth.forgot-password", gin.H{
				"title":      "Forgot Password",
				"csrf_token": p.generateCSRFToken(c), // Generate CSRF token
			})
		})

		// POST routes for form submissions (with CSRF protection)
		authGroup.POST("/login", middleware.CSRFMiddleware(), func(c *gin.Context) {
			// TODO: Implement login logic
			c.JSON(200, gin.H{"message": "Login POST handler - to be implemented"})
		})
		authGroup.POST("/register", middleware.CSRFMiddleware(), func(c *gin.Context) {
			// TODO: Implement registration logic
			c.JSON(200, gin.H{"message": "Register POST handler - to be implemented"})
		})
		authGroup.POST("/forgot-password", middleware.CSRFMiddleware(), func(c *gin.Context) {
			// TODO: Implement forgot password logic
			c.JSON(200, gin.H{"message": "Forgot password POST handler - to be implemented"})
		})
	}

	// Create admin route group with web middleware + auth middleware
	adminGroup := ginEngine.Group("/admin")
	adminGroup.Use(webMiddleware...)
	adminGroup.Use(middleware.WebAuthenticationMiddleware()) // Require authentication
	{
		adminGroup.GET("/", func(c *gin.Context) {
			c.HTML(200, "admin.dashboard", gin.H{
				"title": "Admin Dashboard",
				"stats": gin.H{
					"total_users":      0,
					"total_roles":      0,
					"total_tenants":    0,
					"total_activities": 0,
				},
			})
		})

		adminGroup.GET("/users", func(c *gin.Context) {
			c.HTML(200, "admin.users.index", gin.H{
				"title": "Users",
			})
		})

		adminGroup.GET("/roles", func(c *gin.Context) {
			c.HTML(200, "admin.roles.index", gin.H{
				"title": "Roles",
			})
		})

		adminGroup.GET("/permissions", func(c *gin.Context) {
			c.HTML(200, "admin.permissions.index", gin.H{
				"title": "Permissions",
			})
		})
	}

	// Register simple auth routes without complex middleware for testing
	r.GET("/auth/login-simple", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Login page (simplified)"})
	}).Name("auth.login.simple")

	r.GET("/admin-simple", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Admin dashboard (simplified)"})
	}).Name("admin.dashboard.simple")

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
				"oauth":   oauthService != nil,
			})
		}).Name("debug.services")

		// Add template debug route
		r.GET("/debug/template", func(c *gin.Context) {
			c.HTML(200, "debug.template", gin.H{
				"title": "Debug Template",
			})
		}).Name("debug.template")

		// Add HTML test route
		r.GET("/debug/html", func(c *gin.Context) {
			c.Data(200, "text/html; charset=utf-8", []byte(`
<!DOCTYPE html>
<html>
<head>
    <title>Debug HTML</title>
</head>
<body>
    <h1>Debug HTML Response</h1>
    <p>This is a direct HTML response for testing.</p>
</body>
</html>
			`))
		}).Name("debug.html")

		// Add text debug route
		r.GET("/debug/text", func(c *gin.Context) {
			c.String(200, "Debug text response - server is working")
		}).Name("debug.text")

		// Add simple login test without layout
		r.GET("/debug/login-simple", func(c *gin.Context) {
			c.HTML(200, "debug.simple-login", gin.H{
				"title":      "Simple Login Test",
				"csrf_token": "test-csrf-token",
			})
		}).Name("debug.login.simple")
	}
}

// generateCSRFToken generates a CSRF token for the current session
func (p *WebServiceProvider) generateCSRFToken(c *gin.Context) string {
	// TODO: Implement proper CSRF token generation
	// For now, return a placeholder
	return "csrf-token-placeholder"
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
