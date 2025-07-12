package providers

import (
	"os"
	"path/filepath"

	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/openapi"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// OpenAPIServiceProvider provides OpenAPI documentation services
type OpenAPIServiceProvider struct{}

// NewOpenAPIServiceProvider creates a new OpenAPI service provider
func NewOpenAPIServiceProvider() *OpenAPIServiceProvider {
	return &OpenAPIServiceProvider{}
}

// Register registers OpenAPI services in the container
func (p *OpenAPIServiceProvider) Register(app *framework.Application) error {
	// Register OpenAPI generator
	app.Singleton("openapi.generator", func() interface{} {
		config := app.GetConfig()
		generator := openapi.NewGenerator(&openapi.GeneratorOptions{
			Title:       config.App.Name + " API",
			Version:     "1.0.0",
			Description: "API documentation for " + config.App.Name,
			Host:        config.App.URL,
			BasePath:    "/api",
			Schemes:     []string{"https", "http"},
		})
		return generator
	})

	// Register OpenAPI middleware configuration
	app.Singleton("openapi.middleware.config", func() interface{} {
		config := app.GetConfig()
		return &openapi.MiddlewareConfig{
			BasePath:         "/docs",
			SwaggerUIPath:    "/swagger",
			DocsPath:         "/openapi.json",
			RedocPath:        "/redoc",
			SwaggerUIVersion: "4.15.5",
			RedocVersion:     "2.0.0",
			Title:            config.App.Name + " API Documentation",
			EnableSwaggerUI:  true,
			EnableRedoc:      true,
			EnableAuth:       config.App.Env == "production",
			AuthUsers: map[string]string{
				"admin": "admin123", // In production, use proper authentication
			},
			EnableCORS:          true,
			CORSOrigins:         []string{"*"}, // Configure appropriately for production
			EnableRateLimit:     true,
			RateLimitRequests:   100,
			EnableAPIVersioning: true,
			APIVersions:         []string{"v1"},
			DefaultAPIVersion:   "v1",
			EnableSecurity:      config.App.Env == "production",
			CSPPolicy:           "default-src 'self'; script-src 'self' 'unsafe-inline' cdn.jsdelivr.net",
			EnableCaching:       config.App.Env == "production",
			CacheMaxAge:         3600,
		}
	})

	// Register OpenAPI middleware
	app.Singleton("openapi.middleware", func() interface{} {
		generator := app.MustMake("openapi.generator").(*openapi.Generator)
		config := app.MustMake("openapi.middleware.config").(*openapi.MiddlewareConfig)
		return openapi.NewOpenAPIMiddleware(generator, config)
	})

	// Register OpenAPI route analyzer
	app.Singleton("openapi.route_analyzer", func() interface{} {
		return openapi.NewRouteAnalyzer()
	})

	// Register OpenAPI schema generator
	app.Singleton("openapi.schema_generator", func() interface{} {
		generator := app.MustMake("openapi.generator").(*openapi.Generator)
		return openapi.NewSchemaGenerator(generator)
	})

	// Register OpenAPI annotation parser
	app.Singleton("openapi.annotation_parser", func() interface{} {
		return openapi.NewAnnotationParser()
	})

	// Register OpenAPI testing utilities
	app.Singleton("openapi.testing", func() interface{} {
		generator := app.MustMake("openapi.generator").(*openapi.Generator)
		return openapi.NewTestFrameworkFromGenerator(generator)
	})

	return nil
}

// Boot boots the OpenAPI service provider
func (p *OpenAPIServiceProvider) Boot(app *framework.Application) error {
	// Register OpenAPI routes
	app.RegisterRoutes(func(r *router.Router) {
		p.registerOpenAPIRoutes(r, app)
	})

	// Configure automatic route analysis
	p.configureRouteAnalysis(app)

	// Set up OpenAPI generation hooks
	p.setupGenerationHooks(app)

	return nil
}

// registerOpenAPIRoutes registers OpenAPI documentation routes
func (p *OpenAPIServiceProvider) registerOpenAPIRoutes(r *router.Router, app *framework.Application) {
	middleware := app.MustMake("openapi.middleware").(*openapi.OpenAPIMiddleware)

	// Register OpenAPI middleware routes
	middleware.RegisterRoutes(r.GetEngine())
}

// configureRouteAnalysis sets up automatic route analysis for OpenAPI generation
func (p *OpenAPIServiceProvider) configureRouteAnalysis(app *framework.Application) {
	analyzer := app.MustMake("openapi.route_analyzer").(*openapi.RouteAnalyzer)
	generator := app.MustMake("openapi.generator").(*openapi.Generator)
	annotationParser := app.MustMake("openapi.annotation_parser").(*openapi.AnnotationParser)

	// Configure automatic analysis of controller files
	controllerPaths := []string{
		"app/controllers/api",
		"app/controllers/api/v1",
	}

	// Scan all subdirectories in app/controllers/api
	apiDir := "app/controllers/api"
	entries, err := os.ReadDir(apiDir)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				dirPath := filepath.Join(apiDir, entry.Name())
				controllerPaths = append(controllerPaths, dirPath)
			}
		}
	}

	// Process each controller path
	for _, path := range controllerPaths {
		// Parse annotations from controller files
		controllerAnnotations, methodAnnotations, err := annotationParser.ParseControllerDirectory(path)
		if err != nil {
			app.GetLogger().Warn("Failed to parse annotations from directory: " + path + " - " + err.Error())
			continue
		}

		// Apply parsed annotations to the specification
		spec := generator.GetSpec()
		annotationParser.ApplyAnnotationsToSpec(spec, controllerAnnotations, methodAnnotations)
	}

	// Analyze routes and generate OpenAPI spec
	router := app.GetRouter()
	routes := router.GetEngine().Routes()
	if err := analyzer.AnalyzeRoutes(routes); err != nil {
		app.GetLogger().Error("Failed to analyze routes for OpenAPI generation: " + err.Error())
	}

	// Add analyzed routes to the OpenAPI specification
	generator.AddRoutesToSpec(analyzer.GetRoutes())

	// Generate and validate the OpenAPI specification
	validationErrors := generator.Validate()
	if len(validationErrors) > 0 {
		for _, err := range validationErrors {
			app.GetLogger().Error("OpenAPI specification validation error: " + err)
		}
	} else {
		stats := generator.GetStatistics()
		pathCount := 0
		schemaCount := 0
		tagCount := 0

		if paths, ok := stats["paths"].(int); ok {
			pathCount = paths
		}
		if schemas, ok := stats["schemas"].(int); ok {
			schemaCount = schemas
		}
		if tags, ok := stats["tags"].(int); ok {
			tagCount = tags
		}

		app.GetLogger().Info("OpenAPI specification generated successfully",
			logger.Int("paths", pathCount),
			logger.Int("schemas", schemaCount),
			logger.Int("tags", tagCount))
	}
}

// setupGenerationHooks sets up hooks for OpenAPI generation events
func (p *OpenAPIServiceProvider) setupGenerationHooks(app *framework.Application) {
	generator := app.MustMake("openapi.generator").(*openapi.Generator)

	// Add security schemes for OAuth2 and API keys
	generator.AddSecurityScheme("BearerAuth", openapi.SecurityScheme{
		Type:         "http",
		Scheme:       "bearer",
		BearerFormat: "JWT",
		Description:  "JWT token obtained from authentication endpoints",
	})

	generator.AddSecurityScheme("ApiKeyAuth", openapi.SecurityScheme{
		Type:        "apiKey",
		In:          "header",
		Name:        "X-API-Key",
		Description: "API key for service-to-service authentication",
	})

	generator.AddSecurityScheme("OAuth2", openapi.SecurityScheme{
		Type: "oauth2",
		Flows: &openapi.OAuthFlows{
			AuthorizationCode: &openapi.OAuthFlow{
				AuthorizationURL: "/api/v1/oauth/authorize",
				TokenURL:         "/api/v1/oauth/token",
				Scopes: map[string]string{
					"read":  "Read access to resources",
					"write": "Write access to resources",
					"admin": "Administrative access",
				},
			},
			ClientCredentials: &openapi.OAuthFlow{
				TokenURL: "/api/v1/oauth/token",
				Scopes: map[string]string{
					"api": "API access for service-to-service communication",
				},
			},
		},
		Description: "OAuth2 authentication with authorization code and client credentials flows",
	})

	// Add common response schemas
	generator.AddResponse("ValidationError", openapi.Response{
		Description: "Validation error response",
		Content: map[string]openapi.MediaType{
			"application/json": {
				Schema: &openapi.Schema{
					Type: "object",
					Properties: map[string]*openapi.Schema{
						"message": {Type: "string", Example: "Validation failed"},
						"errors": {
							Type: "object",
							AdditionalProperties: &openapi.Schema{
								Type:  "array",
								Items: &openapi.Schema{Type: "string"},
							},
						},
					},
				},
			},
		},
	})

	generator.AddResponse("Unauthorized", openapi.Response{
		Description: "Unauthorized access",
		Content: map[string]openapi.MediaType{
			"application/json": {
				Schema: &openapi.Schema{
					Type: "object",
					Properties: map[string]*openapi.Schema{
						"message": {Type: "string", Example: "Unauthorized"},
						"code":    {Type: "integer", Example: 401},
					},
				},
			},
		},
	})

	generator.AddResponse("Forbidden", openapi.Response{
		Description: "Forbidden access",
		Content: map[string]openapi.MediaType{
			"application/json": {
				Schema: &openapi.Schema{
					Type: "object",
					Properties: map[string]*openapi.Schema{
						"message": {Type: "string", Example: "Forbidden"},
						"code":    {Type: "integer", Example: 403},
					},
				},
			},
		},
	})

	generator.AddResponse("NotFound", openapi.Response{
		Description: "Resource not found",
		Content: map[string]openapi.MediaType{
			"application/json": {
				Schema: &openapi.Schema{
					Type: "object",
					Properties: map[string]*openapi.Schema{
						"message": {Type: "string", Example: "Resource not found"},
						"code":    {Type: "integer", Example: 404},
					},
				},
			},
		},
	})

	generator.AddResponse("InternalServerError", openapi.Response{
		Description: "Internal server error",
		Content: map[string]openapi.MediaType{
			"application/json": {
				Schema: &openapi.Schema{
					Type: "object",
					Properties: map[string]*openapi.Schema{
						"message": {Type: "string", Example: "Internal server error"},
						"code":    {Type: "integer", Example: 500},
					},
				},
			},
		},
	})

	// Add common parameters
	generator.AddParameter("PageParam", openapi.Parameter{
		Name:        "page",
		In:          "query",
		Description: "Page number for pagination",
		Required:    false,
		Schema: &openapi.Schema{
			Type:    "integer",
			Minimum: 1,
			Default: 1,
		},
	})

	generator.AddParameter("LimitParam", openapi.Parameter{
		Name:        "limit",
		In:          "query",
		Description: "Number of items per page",
		Required:    false,
		Schema: &openapi.Schema{
			Type:    "integer",
			Minimum: 1,
			Maximum: 100,
			Default: 15,
		},
	})

	generator.AddParameter("SearchParam", openapi.Parameter{
		Name:        "search",
		In:          "query",
		Description: "Search term for filtering results",
		Required:    false,
		Schema: &openapi.Schema{
			Type: "string",
		},
	})

	// // Add common tags
	// generator.AddTag(openapi.Tag{
	// 	Name:        "Authentication",
	// 	Description: "Authentication and authorization endpoints",
	// })

	// generator.AddTag(openapi.Tag{
	// 	Name:        "Users",
	// 	Description: "User management and profile operations",
	// })

	// generator.AddTag(openapi.Tag{
	// 	Name:        "Roles",
	// 	Description: "Role-based access control management",
	// })

	// generator.AddTag(openapi.Tag{
	// 	Name:        "Permissions",
	// 	Description: "Permission management and assignment",
	// })

	// generator.AddTag(openapi.Tag{
	// 	Name:        "Tenants",
	// 	Description: "Multi-tenant organization management",
	// })

	// Set global security requirements
	generator.SetGlobalSecurity([]openapi.SecurityRequirement{
		{"BearerAuth": {}},
		{"OAuth2": {"read", "write"}},
	})

	// Add servers
	config := app.GetConfig()
	generator.AddServer(openapi.Server{
		URL:         config.App.URL,
		Description: "Production server",
	})

	if config.App.Env != "production" {
		generator.AddServer(openapi.Server{
			URL:         "http://localhost:8080",
			Description: "Development server",
		})
	}
}
