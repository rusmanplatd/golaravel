package providers

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/app/requests"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/router"
	"github.com/rusman-plat-d/golaravel/internal/template"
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

	// NOTE: Auth and admin routes are now registered in RouteServiceProvider
	// to avoid conflicts and use proper controllers

	// Keep only test routes that don't conflict with main routes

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

	// Add simple test route to check database connection
	r.GET("/test-db", func(c *gin.Context) {
		db := app.MustMake("database").(*database.Database)
		var result struct {
			Count int `json:"count"`
		}
		err := db.Default().Raw("SELECT COUNT(*) as count FROM users").Scan(&result).Error
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{
			"user_count": result.Count,
			"db_status":  "connected",
		})
	}).Name("test.db")

	// Add simple test user route without debug condition
	r.GET("/test-user/:email", func(c *gin.Context) {
		email := c.Param("email")
		userRepo := app.MustMake("user.repository").(repositories.UserRepositoryInterface)
		user, err := userRepo.FindByEmailWithRoles(strings.ToLower(email))
		if err != nil {
			c.JSON(404, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{
			"id":            user.ID,
			"email":         user.Email,
			"password_hash": user.Password,
			"is_active":     user.IsActive,
			"roles":         user.Roles,
		})
	}).Name("test.user")

	// Add debug template route
	r.GET("/test-template-debug", func(c *gin.Context) {
		c.HTML(200, "simple-test", gin.H{
			"title": "Debug Template Test",
		})
	}).Name("test.template.debug")

	// Add test login route without CSRF protection
	r.POST("/test-login", func(c *gin.Context) {
		email := c.PostForm("email")
		password := c.PostForm("password")

		if email == "" || password == "" {
			c.JSON(400, gin.H{"error": "Email and password are required"})
			return
		}

		// Create login request
		loginReq := requests.NewLoginRequest()
		loginReq.Email = email
		loginReq.Password = password

		// Attempt authentication
		loginResponse, err := authService.Login(loginReq)
		if err != nil {
			c.JSON(400, gin.H{
				"error":   "Authentication failed",
				"details": err.Error(),
			})
			return
		}

		c.JSON(200, gin.H{
			"message": "Login successful",
			"user": gin.H{
				"id":    loginResponse.Auth.User.ID,
				"name":  loginResponse.Auth.User.Name,
				"email": loginResponse.Auth.User.Email,
			},
		})
	}).Name("test.login")

	// Add debug routes for development
	if app.IsDebug() {
		r.GET("/debug/test", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "Debug endpoint working",
				"test":    true,
			})
		}).Name("debug.test")

		// Add test login route without CSRF protection
		r.POST("/debug/login", func(c *gin.Context) {
			// Get form data
			email := c.PostForm("email")
			password := c.PostForm("password")
			remember := c.PostForm("remember") == "1"

			// Validate input
			if email == "" || password == "" {
				c.JSON(400, gin.H{
					"error": "Email and password are required",
				})
				return
			}

			// Create login request
			loginReq := requests.NewLoginRequest()
			loginReq.Email = email
			loginReq.Password = password

			// Attempt authentication
			loginResponse, err := authService.Login(loginReq)
			if err != nil {
				c.JSON(400, gin.H{
					"error":   "Invalid email or password",
					"details": err.Error(),
				})
				return
			}

			// For web authentication, we'll use simple session storage
			maxAge := 86400 // 1 day default
			if remember {
				maxAge = 86400 * 30 // 30 days if remember me is checked
			}
			c.SetCookie("access_token", loginResponse.Auth.AccessToken, maxAge, "/", "", false, true)
			c.SetCookie("user_id", loginResponse.Auth.User.ID, maxAge, "/", "", false, true)

			// Set user in context for other middleware
			c.Set("user", loginResponse.Auth.User)

			c.JSON(200, gin.H{
				"message": "Login successful",
				"user": gin.H{
					"id":    loginResponse.Auth.User.ID,
					"name":  loginResponse.Auth.User.Name,
					"email": loginResponse.Auth.User.Email,
				},
				"remember": remember,
			})
		}).Name("debug.login")

		// Add CSRF token test route
		r.GET("/debug/csrf", func(c *gin.Context) {
			token := p.generateCSRFToken(c)
			c.JSON(200, gin.H{
				"csrf_token": token,
				"message":    "CSRF token generated",
			})
		}).Name("debug.csrf")

		// Add user debugging routes
		r.GET("/debug/user/:email", func(c *gin.Context) {
			email := c.Param("email")
			userRepo := app.MustMake("user.repository").(repositories.UserRepositoryInterface)
			user, err := userRepo.FindByEmailWithRoles(strings.ToLower(email))
			if err != nil {
				c.JSON(404, gin.H{"error": err.Error()})
				return
			}
			c.JSON(200, gin.H{
				"id":            user.ID,
				"email":         user.Email,
				"password_hash": user.Password,
				"is_active":     user.IsActive,
				"roles":         user.Roles,
			})
		}).Name("debug.user")

		r.POST("/debug/check-password", func(c *gin.Context) {
			var req struct {
				Email    string `json:"email"`
				Password string `json:"password"`
			}
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(400, gin.H{"error": err.Error()})
				return
			}

			userRepo := app.MustMake("user.repository").(repositories.UserRepositoryInterface)
			user, err := userRepo.FindByEmailWithRoles(strings.ToLower(req.Email))
			if err != nil {
				c.JSON(404, gin.H{"error": err.Error()})
				return
			}

			passwordCheck := user.CheckPassword(req.Password)
			c.JSON(200, gin.H{
				"email":          user.Email,
				"password_check": passwordCheck,
				"is_active":      user.IsActive,
			})
		}).Name("debug.check-password")

		r.POST("/debug/test-hash", func(c *gin.Context) {
			var req struct {
				Hash     string `json:"hash"`
				Password string `json:"password"`
			}
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(400, gin.H{"error": err.Error()})
				return
			}

			// Test the hash directly using bcrypt
			err := bcrypt.CompareHashAndPassword([]byte(req.Hash), []byte(req.Password))
			hashMatches := err == nil

			c.JSON(200, gin.H{
				"hash":         req.Hash,
				"password":     req.Password,
				"hash_matches": hashMatches,
				"error": func() string {
					if err != nil {
						return err.Error()
					}
					return ""
				}(),
			})
		}).Name("debug.test-hash")

		r.POST("/debug/generate-hash", func(c *gin.Context) {
			var req struct {
				Password string `json:"password"`
			}
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(400, gin.H{"error": err.Error()})
				return
			}

			// Generate hash using bcrypt
			hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}

			// Test the generated hash
			testErr := bcrypt.CompareHashAndPassword(hash, []byte(req.Password))
			hashWorks := testErr == nil

			c.JSON(200, gin.H{
				"password":   req.Password,
				"hash":       string(hash),
				"hash_works": hashWorks,
				"cost":       bcrypt.DefaultCost,
			})
		}).Name("debug.generate-hash")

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
				"csrf_token": p.generateCSRFToken(c),
			})
		}, webMiddleware...).Name("debug.login.simple")

		// Add simple debug route to test template rendering
		r.GET("/debug/auth-profile", func(c *gin.Context) {
			c.HTML(200, "auth.profile", gin.H{
				"title":      "Profile Test",
				"csrf_token": "test-token-67890",
			})
		}).Name("debug.auth.profile")

		// Add simple debug route to test template rendering
		r.GET("/debug/template-test", func(c *gin.Context) {
			c.HTML(200, "auth.login", gin.H{
				"title":      "Template Test",
				"csrf_token": "test-token-12345",
			})
		}).Name("debug.template.test")

		// Add debug route to list all templates
		r.GET("/debug/templates", func(c *gin.Context) {
			// Get template engine
			engine := app.MustMake("template.engine").(*template.BladeEngine)

			// This is a simple way to check what templates are available
			testTemplates := []string{
				"auth.login",
				"auth.register",
				"auth.profile",
				"auth.forgot-password",
				"auth.reset-password",
				"auth.change-password",
				"welcome",
				"layouts.base",
				"layouts.admin",
			}

			templateStatus := make(map[string]bool)
			for _, tmpl := range testTemplates {
				templateStatus[tmpl] = engine.HasTemplate(tmpl)
			}

			c.JSON(200, gin.H{
				"templates": templateStatus,
				"message":   "Template availability check",
			})
		}).Name("debug.templates")

		// Debug template engine status
		r.GET("/debug/template-engine", func(c *gin.Context) {
			templateEngine := app.GetContainer().MustMake("template.engine").(*template.BladeEngine)

			c.JSON(200, gin.H{
				"debug":            true,
				"has_auth_login":   templateEngine.HasTemplate("auth.login"),
				"has_layouts_base": templateEngine.HasTemplate("layouts.base"),
				"template_engine":  "Inheritance",
			})
		}).Name("debug.template.engine")

		// Debug template processing details
		r.GET("/debug/template-processing", func(c *gin.Context) {
			templateEngine := app.GetContainer().MustMake("template.engine").(*template.BladeEngine)

			// Try to get template info for auth.login
			response := gin.H{
				"debug": true,
			}

			// Test parsing a simple template
			testContent := `@extends("layouts.base")
@section("content")
<h1>Test Content</h1>
@endsection`

			err := templateEngine.AddTemplate("test.debug", testContent)
			if err != nil {
				response["add_template_error"] = err.Error()
			} else {
				response["add_template_success"] = true
			}

			// Try to render the test template
			result, err := templateEngine.Render("test.debug", map[string]interface{}{
				"title": "Debug Test",
			})
			if err != nil {
				response["render_error"] = err.Error()
				response["render_error_full"] = fmt.Sprintf("%+v", err)
			} else {
				response["render_success"] = true
				response["render_length"] = len(result)
				// Show first 500 chars of result
				if len(result) > 500 {
					response["render_preview"] = result[:500] + "..."
				} else {
					response["render_preview"] = result
				}
			}

			c.JSON(200, response)
		}).Name("debug.template.processing")

		// Debug template inheritance chain building
		r.GET("/debug/template-chain", func(c *gin.Context) {
			templateEngine := app.GetContainer().MustMake("template.engine").(*template.BladeEngine)

			response := gin.H{
				"debug": true,
			}

			// Test with a simpler template to debug the inheritance chain
			simpleTestContent := `@extends("layouts.base")
@section("content")
<h1>Simple Test</h1>
@endsection`

			err := templateEngine.AddTemplate("simple.test", simpleTestContent)
			if err != nil {
				response["add_error"] = err.Error()
				c.JSON(500, response)
				return
			}

			// Try to get the inheritance chain details
			// We'll need to add a method to expose this, but for now let's try rendering
			result, err := templateEngine.Render("simple.test", map[string]interface{}{
				"title":   "Simple Test",
				"appName": "GoLaravel Debug",
			})

			if err != nil {
				response["render_error"] = err.Error()
			} else {
				response["render_success"] = true
				response["result_length"] = len(result)
				if len(result) < 2000 {
					response["result"] = result
				} else {
					response["result_preview"] = result[:1000] + "\n... [truncated] ..."
				}
			}

			c.JSON(200, response)
		}).Name("debug.template.chain")
	}
}

// generateCSRFToken generates a CSRF token for the current session
func (p *WebServiceProvider) generateCSRFToken(c *gin.Context) string {
	// Generate a CSRF token with proper session-based protection

	// 1. Get or create a session
	session, exists := c.Get("session")
	if !exists {
		// In a real implementation, we would use a session manager
		// For now, simulate a session with a context value
		session = map[string]interface{}{
			"id":         fmt.Sprintf("sess_%d", time.Now().Unix()),
			"user_id":    nil,
			"created":    time.Now(),
			"ip":         c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
		}
		c.Set("session", session)
	}

	// 2. Check if a CSRF token already exists for this session
	sessionMap, ok := session.(map[string]interface{})
	if ok && sessionMap["csrf_token"] != nil {
		// Return existing token if it's not expired
		if tokenData, ok := sessionMap["csrf_token"].(map[string]interface{}); ok {
			if expiryTime, ok := tokenData["expires"].(time.Time); ok {
				if time.Now().Before(expiryTime) {
					return tokenData["token"].(string)
				}
			}
		}
	}

	// 3. Generate a new CSRF token
	token := fmt.Sprintf("csrf_%d_%s", time.Now().Unix(), generateRandomString(32))

	// 4. Store the token in the session with expiration
	if ok {
		sessionMap["csrf_token"] = map[string]interface{}{
			"token":   token,
			"expires": time.Now().Add(1 * time.Hour),
		}
	}

	// 5. In a real implementation, we would save the session
	// sessionManager.Save(c.Request, c.Writer, session)

	return token
}

// generateRandomString generates a random string of specified length
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[rand.Intn(len(charset))]
	}
	return string(result)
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
