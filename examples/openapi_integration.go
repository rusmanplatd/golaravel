package examples

import (
	"log"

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

	// Register basic example routes for demonstration
	v1 := router.Group("/api/v1")
	{
		v1.GET("/users", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "List users"})
		})
		v1.POST("/users", func(c *gin.Context) {
			c.JSON(201, gin.H{"message": "Create user"})
		})
		v1.GET("/users/:id", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "Get user", "id": c.Param("id")})
		})

		auth := v1.Group("/auth")
		{
			auth.POST("/login", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Login successful"})
			})
			auth.POST("/register", func(c *gin.Context) {
				c.JSON(201, gin.H{"message": "Registration successful"})
			})
		}
	}

	// Create OpenAPI documentation builder
	options := &openapi.GeneratorOptions{
		Title:       "GoLaravel API",
		Description: "Comprehensive API documentation for GoLaravel framework",
		Version:     "1.0.0",
		BasePath:    "/api/v1",
		Host:        "localhost:8080",
		Schemes:     []string{"http", "https"},
		Tags: []openapi.Tag{
			{
				Name:        "authentication",
				Description: "Authentication and authorization endpoints",
			},
			{
				Name:        "users",
				Description: "User management operations",
			},
			{
				Name:        "roles",
				Description: "Role and permission management",
			},
			{
				Name:        "tenants",
				Description: "Multi-tenant operations",
			},
			{
				Name:        "notifications",
				Description: "Notification system endpoints",
			},
			{
				Name:        "files",
				Description: "File upload and management",
			},
		},
		Security: []openapi.SecurityRequirement{
			{"BearerAuth": []string{}},
		},
	}

	builder := openapi.NewDocumentationBuilder(options)

	// Build documentation from the router
	err := builder.BuildFromGinEngine(router)
	if err != nil {
		log.Fatalf("Failed to build OpenAPI documentation: %v", err)
	}

	// Configure OpenAPI middleware
	middlewareConfig := &openapi.MiddlewareConfig{
		BasePath:         "/docs",
		SwaggerUIPath:    "/swagger",
		DocsPath:         "/openapi.json",
		RedocPath:        "/redoc",
		SwaggerUIVersion: "4.15.5",
		RedocVersion:     "2.0.0",
		Title:            "GoLaravel API Documentation",
		EnableSwaggerUI:  true,
		EnableRedoc:      true,
		EnableAuth:       false, // Set to true for production
		AuthUsers: map[string]string{
			"admin": "password", // Only used if EnableAuth is true
		},
	}

	// Register OpenAPI documentation routes
	middleware := builder.GetMiddlewareWithConfig(middlewareConfig)
	middleware.RegisterRoutes(router)

	// Add custom OpenAPI enhancements
	enhanceOpenAPIDocumentation(builder)

	// Start the server
	log.Println("Starting server with OpenAPI documentation...")
	log.Println("API: http://localhost:8080/api/v1")
	log.Println("Swagger UI: http://localhost:8080/docs/swagger")
	log.Println("Redoc: http://localhost:8080/docs/redoc")
	log.Println("OpenAPI JSON: http://localhost:8080/docs/openapi.json")

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// enhanceOpenAPIDocumentation adds custom enhancements to the OpenAPI documentation
func enhanceOpenAPIDocumentation(builder *openapi.DocumentationBuilder) {
	// Add additional servers
	builder.AddServer(openapi.Server{
		URL:         "https://api.example.com/v1",
		Description: "Production server",
	})

	builder.AddServer(openapi.Server{
		URL:         "https://staging-api.example.com/v1",
		Description: "Staging server",
	})

	// Add OAuth2 security scheme
	builder.AddSecurityScheme("OAuth2", openapi.SecurityScheme{
		Type:        "oauth2",
		Description: "OAuth2 authentication with authorization code flow",
		Flows: &openapi.OAuthFlows{
			AuthorizationCode: &openapi.OAuthFlow{
				AuthorizationURL: "/oauth/authorize",
				TokenURL:         "/oauth/token",
				RefreshURL:       "/oauth/refresh",
				Scopes: map[string]string{
					"read":        "Read access to resources",
					"write":       "Write access to resources",
					"admin":       "Administrative access",
					"user:read":   "Read user information",
					"user:write":  "Modify user information",
					"roles:read":  "Read roles and permissions",
					"roles:write": "Modify roles and permissions",
				},
			},
		},
	})

	// Add API Key security scheme
	builder.AddSecurityScheme("ApiKeyAuth", openapi.SecurityScheme{
		Type:        "apiKey",
		In:          "header",
		Name:        "X-API-Key",
		Description: "API key authentication",
	})

	// Update API info
	builder.SetInfo(openapi.Info{
		Title:          "GoLaravel API",
		Description:    "A comprehensive API built with the GoLaravel framework, providing user management, authentication, multi-tenancy, and more.",
		Version:        "1.0.0",
		TermsOfService: "https://example.com/terms",
		Contact: &openapi.Contact{
			Name:  "API Support",
			URL:   "https://example.com/support",
			Email: "support@example.com",
		},
		License: &openapi.License{
			Name: "MIT",
			URL:  "https://opensource.org/licenses/MIT",
		},
	})

	// Add custom schemas for enhanced documentation
	addCustomSchemas(builder)
}

// addCustomSchemas adds custom schemas to enhance the documentation
func addCustomSchemas(builder *openapi.DocumentationBuilder) {
	generator := builder.GetGenerator()

	// Add enhanced user schema
	generator.GetSpec().Components.Schemas["UserDetailed"] = &openapi.Schema{
		Type: "object",
		Properties: map[string]*openapi.Schema{
			"id": {
				Type:        "string",
				Format:      "ulid",
				Description: "Unique user identifier",
				Example:     "01H8XYZ123456789ABCDEF0123",
			},
			"name": {
				Type:        "string",
				Description: "User's full name",
				Example:     "John Doe",
				MinLength:   1,
				MaxLength:   255,
			},
			"email": {
				Type:        "string",
				Format:      "email",
				Description: "User's email address",
				Example:     "john.doe@example.com",
			},
			"email_verified_at": {
				Type:        "string",
				Format:      "date-time",
				Description: "Email verification timestamp",
				Example:     "2023-01-01T00:00:00Z",
				Nullable:    true,
			},
			"avatar_url": {
				Type:        "string",
				Format:      "uri",
				Description: "User's avatar URL",
				Example:     "https://example.com/avatars/user.jpg",
				Nullable:    true,
			},
			"status": {
				Type:        "string",
				Description: "User account status",
				Example:     "active",
				Enum:        []interface{}{"active", "inactive", "suspended", "pending"},
			},
			"roles": {
				Type: "array",
				Items: &openapi.Schema{
					Ref: "#/components/schemas/Role",
				},
				Description: "User's assigned roles",
			},
			"permissions": {
				Type: "array",
				Items: &openapi.Schema{
					Ref: "#/components/schemas/Permission",
				},
				Description: "User's effective permissions",
			},
			"last_login_at": {
				Type:        "string",
				Format:      "date-time",
				Description: "Last login timestamp",
				Example:     "2023-01-01T00:00:00Z",
				Nullable:    true,
			},
			"created_at": {
				Type:        "string",
				Format:      "date-time",
				Description: "Account creation timestamp",
				Example:     "2023-01-01T00:00:00Z",
			},
			"updated_at": {
				Type:        "string",
				Format:      "date-time",
				Description: "Last update timestamp",
				Example:     "2023-01-01T00:00:00Z",
			},
		},
		Required: []string{"id", "name", "email", "status", "created_at", "updated_at"},
	}

	// Add role schema
	generator.GetSpec().Components.Schemas["Role"] = &openapi.Schema{
		Type: "object",
		Properties: map[string]*openapi.Schema{
			"id": {
				Type:        "string",
				Format:      "ulid",
				Description: "Role identifier",
				Example:     "01H8XYZ123456789ABCDEF0123",
			},
			"name": {
				Type:        "string",
				Description: "Role name",
				Example:     "admin",
			},
			"guard_name": {
				Type:        "string",
				Description: "Guard name for the role",
				Example:     "web",
				Default:     "web",
			},
			"permissions": {
				Type: "array",
				Items: &openapi.Schema{
					Ref: "#/components/schemas/Permission",
				},
				Description: "Permissions associated with this role",
			},
		},
		Required: []string{"id", "name", "guard_name"},
	}

	// Add permission schema
	generator.GetSpec().Components.Schemas["Permission"] = &openapi.Schema{
		Type: "object",
		Properties: map[string]*openapi.Schema{
			"id": {
				Type:        "string",
				Format:      "ulid",
				Description: "Permission identifier",
				Example:     "01H8XYZ123456789ABCDEF0123",
			},
			"name": {
				Type:        "string",
				Description: "Permission name",
				Example:     "user.create",
			},
			"guard_name": {
				Type:        "string",
				Description: "Guard name for the permission",
				Example:     "web",
				Default:     "web",
			},
		},
		Required: []string{"id", "name", "guard_name"},
	}

	// Add tenant schema
	generator.GetSpec().Components.Schemas["Tenant"] = &openapi.Schema{
		Type: "object",
		Properties: map[string]*openapi.Schema{
			"id": {
				Type:        "string",
				Format:      "ulid",
				Description: "Tenant identifier",
				Example:     "01H8XYZ123456789ABCDEF0123",
			},
			"name": {
				Type:        "string",
				Description: "Tenant name",
				Example:     "Acme Corporation",
			},
			"slug": {
				Type:        "string",
				Description: "Tenant URL slug",
				Example:     "acme-corp",
				Pattern:     "^[a-z0-9-]+$",
			},
			"domain": {
				Type:        "string",
				Format:      "hostname",
				Description: "Tenant custom domain",
				Example:     "acme.example.com",
				Nullable:    true,
			},
			"settings": {
				Type:                 "object",
				Description:          "Tenant-specific settings",
				AdditionalProperties: true,
			},
			"status": {
				Type:        "string",
				Description: "Tenant status",
				Example:     "active",
				Enum:        []interface{}{"active", "inactive", "suspended"},
			},
		},
		Required: []string{"id", "name", "slug", "status"},
	}

	// Add notification schema
	generator.GetSpec().Components.Schemas["Notification"] = &openapi.Schema{
		Type: "object",
		Properties: map[string]*openapi.Schema{
			"id": {
				Type:        "string",
				Format:      "ulid",
				Description: "Notification identifier",
				Example:     "01H8XYZ123456789ABCDEF0123",
			},
			"title": {
				Type:        "string",
				Description: "Notification title",
				Example:     "Welcome to the platform",
			},
			"message": {
				Type:        "string",
				Description: "Notification message",
				Example:     "Thank you for joining our platform!",
			},
			"type": {
				Type:        "string",
				Description: "Notification type",
				Example:     "info",
				Enum:        []interface{}{"info", "success", "warning", "error", "announcement"},
			},
			"read_at": {
				Type:        "string",
				Format:      "date-time",
				Description: "Read timestamp",
				Example:     "2023-01-01T00:00:00Z",
				Nullable:    true,
			},
			"data": {
				Type:                 "object",
				Description:          "Additional notification data",
				AdditionalProperties: true,
			},
		},
		Required: []string{"id", "title", "message", "type"},
	}

	// Add file upload response schema
	generator.GetSpec().Components.Schemas["FileUploadResponse"] = &openapi.Schema{
		Type: "object",
		Properties: map[string]*openapi.Schema{
			"id": {
				Type:        "string",
				Format:      "ulid",
				Description: "File identifier",
				Example:     "01H8XYZ123456789ABCDEF0123",
			},
			"name": {
				Type:        "string",
				Description: "Original filename",
				Example:     "document.pdf",
			},
			"path": {
				Type:        "string",
				Description: "File storage path",
				Example:     "uploads/documents/document_20230101_120000.pdf",
			},
			"url": {
				Type:        "string",
				Format:      "uri",
				Description: "File access URL",
				Example:     "https://example.com/storage/uploads/documents/document_20230101_120000.pdf",
			},
			"size": {
				Type:        "integer",
				Description: "File size in bytes",
				Example:     1024576,
			},
			"mime_type": {
				Type:        "string",
				Description: "File MIME type",
				Example:     "application/pdf",
			},
			"visibility": {
				Type:        "string",
				Description: "File visibility",
				Example:     "private",
				Enum:        []interface{}{"public", "private"},
			},
		},
		Required: []string{"id", "name", "path", "url", "size", "mime_type", "visibility"},
	}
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
