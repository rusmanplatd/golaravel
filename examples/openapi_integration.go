package examples

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/openapi"
)

// OpenAPIIntegrationExample demonstrates how to integrate OpenAPI documentation
// with your existing GoLaravel application
func OpenAPIIntegrationExample() {
	// Create Gin engine
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	// Register routes with proper structure
	setupAPIRoutes(router)

	// Create OpenAPI documentation builder with production-ready configuration
	options := &openapi.GeneratorOptions{
		Title:       "GoLaravel API",
		Description: "Complete API documentation for GoLaravel framework with authentication, RBAC, multi-tenancy, and comprehensive business logic",
		Version:     "1.0.0",
		BasePath:    "/api/v1",
		Host:        "localhost:8080",
		Schemes:     []string{"http", "https"},
		Tags:        getProductionTags(),
		Security:    getProductionSecurity(),
	}

	builder := openapi.NewDocumentationBuilder(options)

	// Build documentation from the router
	err := builder.BuildFromGinEngine(router)
	if err != nil {
		log.Fatalf("Failed to build OpenAPI documentation: %v", err)
	}

	// Configure production-ready OpenAPI middleware
	middlewareConfig := &openapi.MiddlewareConfig{
		BasePath:            "/docs",
		SwaggerUIPath:       "/swagger",
		DocsPath:            "/openapi.json",
		RedocPath:           "/redoc",
		SwaggerUIVersion:    "4.15.5",
		RedocVersion:        "2.0.0",
		Title:               "GoLaravel API Documentation",
		EnableSwaggerUI:     true,
		EnableRedoc:         true,
		EnableAuth:          false, // Set to true for production
		AuthUsers:           map[string]string{"admin": "secure-password"},
		EnableCORS:          true,
		CORSOrigins:         []string{"http://localhost:3000", "https://admin.example.com"},
		EnableRateLimit:     true,
		RateLimitRequests:   100, // requests per minute
		EnableAPIVersioning: true,
		APIVersions:         []string{"v1", "v2"},
		DefaultAPIVersion:   "v1",
		EnableSecurity:      true,
		CSPPolicy:           "default-src 'self' 'unsafe-inline' cdn.jsdelivr.net fonts.googleapis.com",
		EnableCaching:       true,
		CacheMaxAge:         3600, // 1 hour
	}

	// Register OpenAPI documentation routes
	middleware := builder.GetMiddlewareWithConfig(middlewareConfig)
	middleware.RegisterRoutes(router)

	// Add production enhancements
	setupProductionEnhancements(builder)

	// Start the server with comprehensive logging
	log.Println("🚀 Starting GoLaravel API server with OpenAPI documentation...")
	log.Println("📊 API Endpoints:")
	log.Println("  - API Base: http://localhost:8080/api/v1")
	log.Println("  - Health Check: http://localhost:8080/api/v1/health")
	log.Println("📚 Documentation:")
	log.Println("  - Swagger UI: http://localhost:8080/docs/swagger")
	log.Println("  - Redoc: http://localhost:8080/docs/redoc")
	log.Println("  - OpenAPI JSON: http://localhost:8080/docs/openapi.json")
	log.Println("🔄 Versioned Docs:")
	log.Println("  - API v1: http://localhost:8080/docs/v1/swagger")
	log.Println("  - API v2: http://localhost:8080/docs/v2/swagger")

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// setupAPIRoutes configures comprehensive API routes
func setupAPIRoutes(router *gin.Engine) {
	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"service":   "golaravel-api",
			"version":   "1.0.0",
			"timestamp": "2024-01-01T00:00:00Z",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Authentication routes
		auth := v1.Group("/auth")
		{
			auth.POST("/login", mockAuthHandler("login"))
			auth.POST("/register", mockAuthHandler("register"))
			auth.POST("/logout", mockAuthHandler("logout"))
			auth.POST("/refresh", mockAuthHandler("refresh"))
			auth.POST("/forgot-password", mockAuthHandler("forgot-password"))
			auth.POST("/reset-password", mockAuthHandler("reset-password"))
			auth.POST("/verify-email", mockAuthHandler("verify-email"))
			auth.POST("/resend-verification", mockAuthHandler("resend-verification"))
		}

		// User management routes
		users := v1.Group("/users")
		{
			users.GET("", mockCRUDHandler("users", "list"))
			users.POST("", mockCRUDHandler("users", "create"))
			users.GET("/:id", mockCRUDHandler("users", "get"))
			users.PUT("/:id", mockCRUDHandler("users", "update"))
			users.PATCH("/:id", mockCRUDHandler("users", "patch"))
			users.DELETE("/:id", mockCRUDHandler("users", "delete"))

			// User relationships
			users.GET("/:id/roles", mockRelationHandler("users", "roles", "list"))
			users.POST("/:id/roles", mockRelationHandler("users", "roles", "attach"))
			users.DELETE("/:id/roles/:role_id", mockRelationHandler("users", "roles", "detach"))
			users.GET("/:id/permissions", mockRelationHandler("users", "permissions", "list"))
			users.GET("/:id/activity", mockRelationHandler("users", "activity", "list"))
		}

		// Role and permission management
		roles := v1.Group("/roles")
		{
			roles.GET("", mockCRUDHandler("roles", "list"))
			roles.POST("", mockCRUDHandler("roles", "create"))
			roles.GET("/:id", mockCRUDHandler("roles", "get"))
			roles.PUT("/:id", mockCRUDHandler("roles", "update"))
			roles.DELETE("/:id", mockCRUDHandler("roles", "delete"))
			roles.GET("/:id/permissions", mockRelationHandler("roles", "permissions", "list"))
			roles.POST("/:id/permissions", mockRelationHandler("roles", "permissions", "attach"))
			roles.DELETE("/:id/permissions/:permission_id", mockRelationHandler("roles", "permissions", "detach"))
		}

		permissions := v1.Group("/permissions")
		{
			permissions.GET("", mockCRUDHandler("permissions", "list"))
			permissions.POST("", mockCRUDHandler("permissions", "create"))
			permissions.GET("/:id", mockCRUDHandler("permissions", "get"))
			permissions.PUT("/:id", mockCRUDHandler("permissions", "update"))
			permissions.DELETE("/:id", mockCRUDHandler("permissions", "delete"))
		}

		// Multi-tenant management
		tenants := v1.Group("/tenants")
		{
			tenants.GET("", mockCRUDHandler("tenants", "list"))
			tenants.POST("", mockCRUDHandler("tenants", "create"))
			tenants.GET("/:id", mockCRUDHandler("tenants", "get"))
			tenants.PUT("/:id", mockCRUDHandler("tenants", "update"))
			tenants.DELETE("/:id", mockCRUDHandler("tenants", "delete"))
			tenants.GET("/:id/users", mockRelationHandler("tenants", "users", "list"))
			tenants.POST("/:id/users", mockRelationHandler("tenants", "users", "attach"))
			tenants.DELETE("/:id/users/:user_id", mockRelationHandler("tenants", "users", "detach"))
			tenants.GET("/:id/settings", mockRelationHandler("tenants", "settings", "list"))
		}

		// OAuth2 management
		oauth := v1.Group("/oauth")
		{
			oauth.POST("/token", mockOAuthHandler("token"))
			oauth.POST("/refresh", mockOAuthHandler("refresh"))
			oauth.POST("/revoke", mockOAuthHandler("revoke"))
			oauth.GET("/clients", mockOAuthHandler("clients-list"))
			oauth.POST("/clients", mockOAuthHandler("clients-create"))
			oauth.GET("/clients/:id", mockOAuthHandler("clients-get"))
			oauth.PUT("/clients/:id", mockOAuthHandler("clients-update"))
			oauth.DELETE("/clients/:id", mockOAuthHandler("clients-delete"))
			oauth.GET("/scopes", mockOAuthHandler("scopes"))
		}

		// Notification system
		notifications := v1.Group("/notifications")
		{
			notifications.GET("", mockCRUDHandler("notifications", "list"))
			notifications.POST("", mockCRUDHandler("notifications", "create"))
			notifications.GET("/:id", mockCRUDHandler("notifications", "get"))
			notifications.PUT("/:id", mockCRUDHandler("notifications", "update"))
			notifications.DELETE("/:id", mockCRUDHandler("notifications", "delete"))
			notifications.POST("/:id/mark-read", mockActionHandler("notifications", "mark-read"))
			notifications.POST("/mark-all-read", mockActionHandler("notifications", "mark-all-read"))
			notifications.GET("/unread-count", mockActionHandler("notifications", "unread-count"))
		}

		// File management
		files := v1.Group("/files")
		{
			files.GET("", mockCRUDHandler("files", "list"))
			files.POST("", mockFileHandler("upload"))
			files.GET("/:id", mockCRUDHandler("files", "get"))
			files.PUT("/:id", mockCRUDHandler("files", "update"))
			files.DELETE("/:id", mockCRUDHandler("files", "delete"))
			files.GET("/:id/download", mockFileHandler("download"))
			files.GET("/:id/preview", mockFileHandler("preview"))
		}

		// Activity logging
		activityLogs := v1.Group("/activity-logs")
		{
			activityLogs.GET("", mockCRUDHandler("activity-logs", "list"))
			activityLogs.GET("/:id", mockCRUDHandler("activity-logs", "get"))
			activityLogs.GET("/user/:user_id", mockFilterHandler("activity-logs", "by-user"))
			activityLogs.GET("/subject/:subject_type/:subject_id", mockFilterHandler("activity-logs", "by-subject"))
			activityLogs.GET("/events", mockFilterHandler("activity-logs", "events"))
		}

		// Settings management
		settings := v1.Group("/settings")
		{
			settings.GET("", mockCRUDHandler("settings", "list"))
			settings.POST("", mockCRUDHandler("settings", "create"))
			settings.GET("/:key", mockCRUDHandler("settings", "get"))
			settings.PUT("/:key", mockCRUDHandler("settings", "update"))
			settings.DELETE("/:key", mockCRUDHandler("settings", "delete"))
		}

		// Dashboard and analytics
		dashboard := v1.Group("/dashboard")
		{
			dashboard.GET("", mockDashboardHandler("overview"))
			dashboard.GET("/stats", mockDashboardHandler("stats"))
			dashboard.GET("/charts", mockDashboardHandler("charts"))
			dashboard.GET("/recent", mockDashboardHandler("recent"))
			dashboard.GET("/metrics", mockDashboardHandler("metrics"))
		}
	}

	// API v2 routes (for versioning example)
	v2 := router.Group("/api/v2")
	{
		v2.GET("/users", mockCRUDHandler("users-v2", "list"))
		v2.POST("/users", mockCRUDHandler("users-v2", "create"))
	}
}

// Mock handlers for demonstration
func mockAuthHandler(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch action {
		case "login":
			c.JSON(http.StatusOK, gin.H{
				"access_token":  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
				"refresh_token": "def50200a1b2c3d4e5f6...",
				"token_type":    "Bearer",
				"expires_in":    3600,
				"user": gin.H{
					"id":    "01ARZ3NDEKTSV4RRFFQ69G5FAV",
					"email": "user@example.com",
					"name":  "John Doe",
				},
			})
		case "register":
			c.JSON(http.StatusCreated, gin.H{
				"message": "User registered successfully",
				"user": gin.H{
					"id":    "01ARZ3NDEKTSV4RRFFQ69G5FAV",
					"email": "user@example.com",
					"name":  "John Doe",
				},
			})
		default:
			c.JSON(http.StatusOK, gin.H{"message": action + " successful"})
		}
	}
}

func mockCRUDHandler(resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch action {
		case "list":
			c.JSON(http.StatusOK, gin.H{
				"data": []gin.H{
					{"id": "01ARZ3NDEKTSV4RRFFQ69G5FAV", "name": "Example " + resource},
				},
				"pagination": gin.H{
					"current_page": 1,
					"per_page":     15,
					"total":        1,
					"last_page":    1,
				},
			})
		case "create":
			c.JSON(http.StatusCreated, gin.H{
				"message": resource + " created successfully",
				"data":    gin.H{"id": "01ARZ3NDEKTSV4RRFFQ69G5FAV"},
			})
		case "get":
			c.JSON(http.StatusOK, gin.H{
				"data": gin.H{
					"id":   c.Param("id"),
					"name": "Example " + resource,
				},
			})
		case "update", "patch":
			c.JSON(http.StatusOK, gin.H{
				"message": resource + " updated successfully",
				"data":    gin.H{"id": c.Param("id")},
			})
		case "delete":
			c.JSON(http.StatusNoContent, nil)
		}
	}
}

func mockRelationHandler(resource, relation, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": action + " " + relation + " for " + resource,
			"data":    gin.H{resource + "_id": c.Param("id")},
		})
	}
}

func mockOAuthHandler(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch action {
		case "token":
			c.JSON(http.StatusOK, gin.H{
				"access_token":  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
				"refresh_token": "def50200a1b2c3d4e5f6...",
				"token_type":    "Bearer",
				"expires_in":    3600,
				"scope":         "read write",
			})
		default:
			c.JSON(http.StatusOK, gin.H{"message": "OAuth " + action + " successful"})
		}
	}
}

func mockFileHandler(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch action {
		case "upload":
			c.JSON(http.StatusCreated, gin.H{
				"message": "File uploaded successfully",
				"data": gin.H{
					"id":       "01ARZ3NDEKTSV4RRFFQ69G5FAV",
					"filename": "example.pdf",
					"size":     1024,
					"url":      "/files/01ARZ3NDEKTSV4RRFFQ69G5FAV/download",
				},
			})
		default:
			c.JSON(http.StatusOK, gin.H{"message": "File " + action + " successful"})
		}
	}
}

func mockActionHandler(resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": action + " completed for " + resource,
			"success": true,
		})
	}
}

func mockFilterHandler(resource, filter string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"data": []gin.H{
				{"id": "01ARZ3NDEKTSV4RRFFQ69G5FAV", "type": filter},
			},
			"filter": filter,
		})
	}
}

func mockDashboardHandler(section string) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch section {
		case "stats":
			c.JSON(http.StatusOK, gin.H{
				"users":         1250,
				"active_users":  890,
				"total_revenue": 45000.50,
				"growth_rate":   12.5,
			})
		case "charts":
			c.JSON(http.StatusOK, gin.H{
				"user_growth": []gin.H{
					{"month": "Jan", "users": 100},
					{"month": "Feb", "users": 150},
				},
			})
		default:
			c.JSON(http.StatusOK, gin.H{"section": section, "data": "Dashboard " + section})
		}
	}
}

// getProductionTags returns comprehensive API tags
func getProductionTags() []openapi.Tag {
	return []openapi.Tag{
		{
			Name:        "authentication",
			Description: "User authentication and session management endpoints including login, registration, password reset, and email verification",
		},
		{
			Name:        "users",
			Description: "Complete user management operations including CRUD operations, role assignments, and profile management",
		},
		{
			Name:        "roles",
			Description: "Role-based access control (RBAC) management including role creation, permission assignment, and hierarchy management",
		},
		{
			Name:        "permissions",
			Description: "Permission management for fine-grained access control and authorization",
		},
		{
			Name:        "tenants",
			Description: "Multi-tenant architecture support with tenant isolation and management",
		},
		{
			Name:        "oauth",
			Description: "OAuth2 server implementation with client management, token issuance, and scope-based authorization",
		},
		{
			Name:        "notifications",
			Description: "Notification system for real-time and scheduled notifications across multiple channels",
		},
		{
			Name:        "activity-logs",
			Description: "Comprehensive activity logging and audit trail system for compliance and monitoring",
		},
		{
			Name:        "dashboard",
			Description: "Dashboard and analytics endpoints providing business intelligence and reporting",
		},
		{
			Name:        "settings",
			Description: "Application configuration and settings management with environment-specific overrides",
		},
		{
			Name:        "files",
			Description: "File upload, storage, and management system with support for multiple storage backends",
		},
	}
}

// getProductionSecurity returns production security requirements
func getProductionSecurity() []openapi.SecurityRequirement {
	return []openapi.SecurityRequirement{
		{"BearerAuth": []string{}},
		{"OAuth2": []string{"read", "write"}},
	}
}

// setupProductionEnhancements adds production-ready enhancements
func setupProductionEnhancements(builder *openapi.DocumentationBuilder) {
	// Add multiple server environments
	builder.AddServer(openapi.Server{
		URL:         "https://api.example.com/v1",
		Description: "Production server",
		Variables: map[string]openapi.ServerVariable{
			"version": {
				Default:     "v1",
				Enum:        []string{"v1", "v2"},
				Description: "API version",
			},
		},
	})

	builder.AddServer(openapi.Server{
		URL:         "https://staging-api.example.com/v1",
		Description: "Staging server for testing",
	})

	builder.AddServer(openapi.Server{
		URL:         "http://localhost:8080/api/v1",
		Description: "Development server",
	})

	// Add comprehensive security schemes
	builder.AddSecurityScheme("OAuth2", openapi.SecurityScheme{
		Type:        "oauth2",
		Description: "OAuth2 authentication with PKCE support and comprehensive scopes",
		Flows: &openapi.OAuthFlows{
			AuthorizationCode: &openapi.OAuthFlow{
				AuthorizationURL: "/oauth/authorize",
				TokenURL:         "/oauth/token",
				RefreshURL:       "/oauth/refresh",
				Scopes: map[string]string{
					"read":                "Read access to resources",
					"write":               "Write access to resources",
					"admin":               "Administrative access to all resources",
					"user:read":           "Read user information",
					"user:write":          "Modify user information",
					"user:delete":         "Delete user accounts",
					"roles:read":          "Read roles and permissions",
					"roles:write":         "Modify roles and permissions",
					"tenant:read":         "Read tenant information",
					"tenant:write":        "Modify tenant settings",
					"oauth:read":          "Read OAuth client information",
					"oauth:write":         "Manage OAuth clients",
					"notifications:read":  "Read notifications",
					"notifications:write": "Send and manage notifications",
					"files:read":          "Read file metadata",
					"files:write":         "Upload and manage files",
					"logs:read":           "Read activity logs and audit trails",
					"settings:read":       "Read application settings",
					"settings:write":      "Modify application settings",
				},
			},
			ClientCredentials: &openapi.OAuthFlow{
				TokenURL: "/oauth/token",
				Scopes: map[string]string{
					"api:read":  "Machine-to-machine read access",
					"api:write": "Machine-to-machine write access",
				},
			},
		},
	})

	builder.AddSecurityScheme("ApiKeyAuth", openapi.SecurityScheme{
		Type:        "apiKey",
		In:          "header",
		Name:        "X-API-Key",
		Description: "API key authentication for server-to-server communication",
	})

	// Update comprehensive API information
	builder.SetInfo(openapi.Info{
		Title:          "GoLaravel API",
		Description:    "A comprehensive REST API built with the GoLaravel framework, providing enterprise-grade features including user management, role-based access control, multi-tenancy, OAuth2 authentication, notification system, file management, activity logging, and business intelligence dashboard. This API follows OpenAPI 3.0.3 specification and implements industry best practices for security, performance, and scalability.",
		Version:        "1.0.0",
		TermsOfService: "https://example.com/terms-of-service",
		Contact: &openapi.Contact{
			Name:  "API Support Team",
			URL:   "https://example.com/support",
			Email: "api-support@example.com",
		},
		License: &openapi.License{
			Name: "MIT License",
			URL:  "https://opensource.org/licenses/MIT",
		},
	})

	// Set global security requirements
	builder.SetGlobalSecurity([]openapi.SecurityRequirement{
		{"BearerAuth": []string{}},
		{"OAuth2": []string{"read"}},
	})
}

// SimpleOpenAPIExample shows a minimal setup for OpenAPI documentation
func SimpleOpenAPIExample() {
	// Create a simple Gin router
	router := gin.Default()

	// Add a simple route
	router.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Create OpenAPI documentation
	options := &openapi.GeneratorOptions{
		Title:       "Simple API",
		Description: "A simple API example",
		Version:     "1.0.0",
		BasePath:    "/api",
		Host:        "localhost:8080",
		Schemes:     []string{"http"},
	}

	builder := openapi.NewDocumentationBuilder(options)
	builder.BuildFromGinEngine(router)

	// Add documentation routes
	middleware := builder.GetMiddleware()
	middleware.RegisterRoutes(router)

	log.Println("Simple API with OpenAPI documentation")
	log.Println("Health: http://localhost:8080/api/health")
	log.Println("Docs: http://localhost:8080/docs/swagger")

	router.Run(":8080")
}

// CLIUsageExample demonstrates how to use the CLI commands
func CLIUsageExample() {
	log.Println("OpenAPI CLI Usage Examples:")
	log.Println("")
	log.Println("Generate OpenAPI documentation:")
	log.Println("  go run main.go openapi generate")
	log.Println("")
	log.Println("Generate and save to file:")
	log.Println("  go run main.go openapi generate --output=docs/openapi.json")
	log.Println("")
	log.Println("Generate with custom settings:")
	log.Println("  go run main.go openapi generate \\")
	log.Println("    --title=\"My API\" \\")
	log.Println("    --version=\"2.0.0\" \\")
	log.Println("    --host=\"api.example.com\" \\")
	log.Println("    --schemes=https")
	log.Println("")
	log.Println("Serve documentation with Swagger UI:")
	log.Println("  go run main.go openapi serve --port=8081")
	log.Println("")
	log.Println("Validate OpenAPI specification:")
	log.Println("  go run main.go openapi validate docs/openapi.json")
	log.Println("")
}
