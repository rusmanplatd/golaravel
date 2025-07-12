package openapi

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

// OpenAPIMiddleware provides OpenAPI documentation endpoints
type OpenAPIMiddleware struct {
	generator *Generator
	config    *MiddlewareConfig
}

// MiddlewareConfig holds configuration for the OpenAPI middleware
type MiddlewareConfig struct {
	// BasePath is the base path for OpenAPI endpoints
	BasePath string
	// SwaggerUIPath is the path for Swagger UI
	SwaggerUIPath string
	// DocsPath is the path for OpenAPI JSON spec
	DocsPath string
	// RedocPath is the path for Redoc documentation
	RedocPath string
	// SwaggerUIVersion is the version of Swagger UI to use
	SwaggerUIVersion string
	// RedocVersion is the version of Redoc to use
	RedocVersion string
	// Title is the title shown in the documentation
	Title string
	// EnableSwaggerUI enables Swagger UI endpoint
	EnableSwaggerUI bool
	// EnableRedoc enables Redoc endpoint
	EnableRedoc bool
	// EnableAuth enables authentication for docs
	EnableAuth bool
	// AuthUsers contains username:password pairs for basic auth
	AuthUsers map[string]string
	// EnableCORS enables CORS headers
	EnableCORS bool
	// CORSOrigins allowed CORS origins
	CORSOrigins []string
	// EnableRateLimit enables rate limiting for docs endpoints
	EnableRateLimit bool
	// RateLimitRequests requests per minute for rate limiting
	RateLimitRequests int
	// EnableAPIVersioning enables API versioning support
	EnableAPIVersioning bool
	// APIVersions supported API versions
	APIVersions []string
	// DefaultAPIVersion default API version
	DefaultAPIVersion string
	// EnableSecurity enables security middleware for docs
	EnableSecurity bool
	// CSPPolicy Content Security Policy for documentation pages
	CSPPolicy string
	// EnableCaching enables caching headers for static assets
	EnableCaching bool
	// CacheMaxAge cache max age in seconds
	CacheMaxAge int
}

// NewOpenAPIMiddleware creates a new OpenAPI middleware
func NewOpenAPIMiddleware(generator *Generator, config *MiddlewareConfig) *OpenAPIMiddleware {
	if config == nil {
		config = &MiddlewareConfig{
			BasePath:            "/docs",
			SwaggerUIPath:       "/swagger",
			DocsPath:            "/openapi.json",
			RedocPath:           "/redoc",
			SwaggerUIVersion:    "4.15.5",
			RedocVersion:        "2.0.0",
			Title:               "GoLaravel API Documentation",
			EnableSwaggerUI:     true,
			EnableRedoc:         true,
			EnableAuth:          false,
			AuthUsers:           make(map[string]string),
			EnableCORS:          true,
			CORSOrigins:         []string{"*"},
			EnableRateLimit:     false,
			RateLimitRequests:   100,
			EnableAPIVersioning: false,
			APIVersions:         []string{"v1"},
			DefaultAPIVersion:   "v1",
			EnableSecurity:      true,
			CSPPolicy:           "default-src 'self' 'unsafe-inline' 'unsafe-eval' cdn.jsdelivr.net fonts.googleapis.com",
			EnableCaching:       true,
			CacheMaxAge:         3600,
		}
	}

	return &OpenAPIMiddleware{
		generator: generator,
		config:    config,
	}
}

// RegisterRoutes registers OpenAPI documentation routes
func (m *OpenAPIMiddleware) RegisterRoutes(router *gin.Engine) {
	// Create docs group
	docs := router.Group(m.config.BasePath)

	// Apply security middleware
	if m.config.EnableSecurity {
		docs.Use(m.securityMiddleware())
	}

	// Apply CORS middleware
	if m.config.EnableCORS {
		docs.Use(m.corsMiddleware())
	}

	// Apply rate limiting middleware
	if m.config.EnableRateLimit {
		docs.Use(m.rateLimitMiddleware())
	}

	// Apply caching middleware
	if m.config.EnableCaching {
		docs.Use(m.cachingMiddleware())
	}

	// Add authentication if enabled
	if m.config.EnableAuth {
		docs.Use(gin.BasicAuth(gin.Accounts(m.config.AuthUsers)))
	}

	// API versioning support
	if m.config.EnableAPIVersioning {
		m.registerVersionedRoutes(docs)
	} else {
		m.registerStandardRoutes(docs)
	}

	// Register a catch-all route for the root path to redirect to the default version or standard docs
	router.GET(m.config.BasePath, func(c *gin.Context) {
		if m.config.EnableAPIVersioning {
			c.Redirect(http.StatusMovedPermanently, m.config.BasePath+"/"+m.config.DefaultAPIVersion+m.config.SwaggerUIPath)
		} else {
			c.Redirect(http.StatusMovedPermanently, m.config.BasePath+m.config.SwaggerUIPath)
		}
	})
}

// registerStandardRoutes registers standard OpenAPI routes
func (m *OpenAPIMiddleware) registerStandardRoutes(docs *gin.RouterGroup) {
	// OpenAPI JSON spec endpoint
	docs.GET(m.config.DocsPath, m.handleOpenAPISpec)

	// OpenAPI YAML spec endpoint
	docs.GET("/openapi.yaml", m.handleOpenAPIYAMLSpec)

	// Swagger UI endpoint
	if m.config.EnableSwaggerUI {
		docs.GET(m.config.SwaggerUIPath, m.handleSwaggerUI)
		docs.GET(m.config.SwaggerUIPath+"/*filepath", m.handleSwaggerUIAssets)
	}

	// Redoc endpoint
	if m.config.EnableRedoc {
		docs.GET(m.config.RedocPath, m.handleRedoc)
	}

	// Default redirect to Swagger UI
	docs.GET("/", func(c *gin.Context) {
		if m.config.EnableSwaggerUI {
			c.Redirect(http.StatusMovedPermanently, m.config.BasePath+m.config.SwaggerUIPath)
		} else if m.config.EnableRedoc {
			c.Redirect(http.StatusMovedPermanently, m.config.BasePath+m.config.RedocPath)
		} else {
			c.Redirect(http.StatusMovedPermanently, m.config.BasePath+m.config.DocsPath)
		}
	})
}

// registerVersionedRoutes registers versioned OpenAPI routes
func (m *OpenAPIMiddleware) registerVersionedRoutes(docs *gin.RouterGroup) {
	// Register routes for each API version
	for _, version := range m.config.APIVersions {
		versionGroup := docs.Group("/" + version)

		// OpenAPI JSON spec endpoint
		versionGroup.GET(m.config.DocsPath, m.handleVersionedOpenAPISpec(version))

		// OpenAPI YAML spec endpoint
		versionGroup.GET("/openapi.yaml", m.handleVersionedOpenAPIYAMLSpec(version))

		// Swagger UI endpoint
		if m.config.EnableSwaggerUI {
			versionGroup.GET(m.config.SwaggerUIPath, m.handleVersionedSwaggerUI(version))
			versionGroup.GET(m.config.SwaggerUIPath+"/*filepath", m.handleSwaggerUIAssets)
		}

		// Redoc endpoint
		if m.config.EnableRedoc {
			versionGroup.GET(m.config.RedocPath, m.handleVersionedRedoc(version))
		}
	}

	// Default version redirect
	docs.GET("/", func(c *gin.Context) {
		defaultPath := "/" + m.config.DefaultAPIVersion
		if m.config.EnableSwaggerUI {
			c.Redirect(http.StatusMovedPermanently, m.config.BasePath+defaultPath+m.config.SwaggerUIPath)
		} else if m.config.EnableRedoc {
			c.Redirect(http.StatusMovedPermanently, m.config.BasePath+defaultPath+m.config.RedocPath)
		} else {
			c.Redirect(http.StatusMovedPermanently, m.config.BasePath+defaultPath+m.config.DocsPath)
		}
	})
}

// handleOpenAPISpec serves the OpenAPI JSON specification
func (m *OpenAPIMiddleware) handleOpenAPISpec(c *gin.Context) {
	spec := m.generator.GetSpec()

	// Set CORS headers
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

	c.JSON(http.StatusOK, spec)
}

// handleOpenAPIYAMLSpec serves the OpenAPI YAML specification
func (m *OpenAPIMiddleware) handleOpenAPIYAMLSpec(c *gin.Context) {
	// Get the YAML data
	yamlData, err := m.generator.ToYAML()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate YAML specification",
		})
		return
	}

	// Set CORS headers
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

	// Set content type for YAML
	c.Header("Content-Type", "application/yaml; charset=utf-8")

	// Write the YAML data
	c.Writer.Write(yamlData)
}

// handleSwaggerUI serves the Swagger UI HTML page
func (m *OpenAPIMiddleware) handleSwaggerUI(c *gin.Context) {
	html := m.generateSwaggerUIHTML()
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, html)
}

// handleSwaggerUIAssets serves Swagger UI static assets
func (m *OpenAPIMiddleware) handleSwaggerUIAssets(c *gin.Context) {
	// This is a simplified implementation
	// In production, you might want to proxy to CDN or serve local assets
	filepath := c.Param("filepath")

	// Redirect to CDN for assets
	cdnURL := fmt.Sprintf("https://cdn.jsdelivr.net/npm/swagger-ui-dist@%s%s",
		m.config.SwaggerUIVersion, filepath)

	c.Redirect(http.StatusMovedPermanently, cdnURL)
}

// handleRedoc serves the Redoc HTML page
func (m *OpenAPIMiddleware) handleRedoc(c *gin.Context) {
	html := m.generateRedocHTML()
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, html)
}

// generateSwaggerUIHTML generates the Swagger UI HTML page
func (m *OpenAPIMiddleware) generateSwaggerUIHTML() string {
	specURL := m.config.BasePath + m.config.DocsPath

	return fmt.Sprintf(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>%s</title>
    <link rel="stylesheet" type="text/css" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@%s/swagger-ui.css" />
    <link rel="icon" type="image/png" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@%s/favicon-32x32.png" sizes="32x32" />
    <link rel="icon" type="image/png" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@%s/favicon-16x16.png" sizes="16x16" />
    <style>
        html {
            box-sizing: border-box;
            overflow: -moz-scrollbars-vertical;
            overflow-y: scroll;
        }
        *, *:before, *:after {
            box-sizing: inherit;
        }
        body {
            margin:0;
            background: #fafafa;
        }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@%s/swagger-ui-bundle.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@%s/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: '%s',
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout",
                validatorUrl: null,
                tryItOutEnabled: true,
                supportedSubmitMethods: ['get', 'post', 'put', 'delete', 'patch'],
                onComplete: function(swaggerApi, swaggerUi) {
                    console.log("Swagger UI loaded");
                },
                onFailure: function(data) {
                    console.log("Unable to Load SwaggerUI");
                    console.log(data);
                }
            });
        };
    </script>
</body>
</html>
`, m.config.Title, m.config.SwaggerUIVersion, m.config.SwaggerUIVersion,
		m.config.SwaggerUIVersion, m.config.SwaggerUIVersion, m.config.SwaggerUIVersion, specURL)
}

// generateRedocHTML generates the Redoc HTML page
func (m *OpenAPIMiddleware) generateRedocHTML() string {
	specURL := m.config.BasePath + m.config.DocsPath

	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>%s</title>
    <meta charset="utf-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <link href="https://fonts.googleapis.com/css?family=Montserrat:300,400,700|Roboto:300,400,700" rel="stylesheet">
    <style>
        body {
            margin: 0;
            padding: 0;
        }
    </style>
</head>
<body>
    <redoc spec-url='%s'></redoc>
    <script src="https://cdn.jsdelivr.net/npm/redoc@%s/bundles/redoc.standalone.js"></script>
</body>
</html>
`, m.config.Title, specURL, m.config.RedocVersion)
}

// securityMiddleware provides security headers for documentation endpoints
func (m *OpenAPIMiddleware) securityMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Set security headers
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		// Set Content Security Policy if configured
		if m.config.CSPPolicy != "" {
			c.Header("Content-Security-Policy", m.config.CSPPolicy)
		}

		c.Next()
	}
}

// corsMiddleware provides CORS headers for documentation endpoints
func (m *OpenAPIMiddleware) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Check if origin is allowed
		allowed := false
		for _, allowedOrigin := range m.config.CORSOrigins {
			if allowedOrigin == "*" || allowedOrigin == origin {
				allowed = true
				break
			}
		}

		if allowed {
			if origin != "" {
				c.Header("Access-Control-Allow-Origin", origin)
			} else {
				c.Header("Access-Control-Allow-Origin", "*")
			}
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Max-Age", "86400")
		}

		// Handle preflight requests
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// rateLimitMiddleware provides rate limiting for documentation endpoints
func (m *OpenAPIMiddleware) rateLimitMiddleware() gin.HandlerFunc {
	// Simple in-memory rate limiter for documentation endpoints
	// In production, you might want to use Redis or a more sophisticated solution
	clients := make(map[string][]time.Time)

	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		now := time.Now()

		// Clean old entries
		if timestamps, exists := clients[clientIP]; exists {
			var validTimestamps []time.Time
			cutoff := now.Add(-time.Minute)

			for _, timestamp := range timestamps {
				if timestamp.After(cutoff) {
					validTimestamps = append(validTimestamps, timestamp)
				}
			}
			clients[clientIP] = validTimestamps
		}

		// Check rate limit
		if len(clients[clientIP]) >= m.config.RateLimitRequests {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "Rate limit exceeded for documentation endpoints",
				"retry_after": 60,
			})
			c.Abort()
			return
		}

		// Add current request
		clients[clientIP] = append(clients[clientIP], now)

		c.Next()
	}
}

// cachingMiddleware provides caching headers for static documentation assets
func (m *OpenAPIMiddleware) cachingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Set caching headers for static assets
		if strings.Contains(c.Request.URL.Path, "swagger-ui") ||
			strings.Contains(c.Request.URL.Path, "redoc") ||
			strings.HasSuffix(c.Request.URL.Path, ".css") ||
			strings.HasSuffix(c.Request.URL.Path, ".js") ||
			strings.HasSuffix(c.Request.URL.Path, ".png") ||
			strings.HasSuffix(c.Request.URL.Path, ".ico") {

			c.Header("Cache-Control", fmt.Sprintf("public, max-age=%d", m.config.CacheMaxAge))
			c.Header("ETag", fmt.Sprintf(`"%d"`, time.Now().Unix()))
		} else {
			// Don't cache API specs and HTML pages
			c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
			c.Header("Pragma", "no-cache")
			c.Header("Expires", "0")
		}

		c.Next()
	}
}

// handleVersionedOpenAPISpec returns a handler for versioned OpenAPI specs
func (m *OpenAPIMiddleware) handleVersionedOpenAPISpec(version string) gin.HandlerFunc {
	return func(c *gin.Context) {
		spec := m.generator.GetSpec()

		// Modify spec for specific version if needed
		versionedSpec := m.createVersionedSpec(spec, version)

		// Set CORS headers
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		c.JSON(http.StatusOK, versionedSpec)
	}
}

// handleVersionedSwaggerUI returns a handler for versioned Swagger UI
func (m *OpenAPIMiddleware) handleVersionedSwaggerUI(version string) gin.HandlerFunc {
	return func(c *gin.Context) {
		html := m.generateVersionedSwaggerUIHTML(version)
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, html)
	}
}

// handleVersionedRedoc returns a handler for versioned Redoc
func (m *OpenAPIMiddleware) handleVersionedRedoc(version string) gin.HandlerFunc {
	return func(c *gin.Context) {
		html := m.generateVersionedRedocHTML(version)
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, html)
	}
}

// handleVersionedOpenAPIYAMLSpec returns a handler for versioned OpenAPI YAML specs
func (m *OpenAPIMiddleware) handleVersionedOpenAPIYAMLSpec(version string) gin.HandlerFunc {
	return func(c *gin.Context) {
		spec := m.generator.GetSpec()

		// Modify spec for specific version if needed
		versionedSpec := m.createVersionedSpec(spec, version)

		// Convert to YAML
		yamlData, err := yaml.Marshal(versionedSpec)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to generate YAML specification",
			})
			return
		}

		// Set CORS headers
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Set content type for YAML
		c.Header("Content-Type", "application/yaml; charset=utf-8")

		// Write the YAML data
		c.Writer.Write(yamlData)
	}
}

// createVersionedSpec creates a version-specific OpenAPI spec
func (m *OpenAPIMiddleware) createVersionedSpec(spec *OpenAPISpec, version string) *OpenAPISpec {
	// Create a copy of the spec
	versionedSpec := *spec

	// Update info for version
	info := versionedSpec.Info
	info.Version = version
	info.Title = fmt.Sprintf("%s (API %s)", info.Title, version)
	versionedSpec.Info = info

	// Filter paths by version if needed
	// This is a simple implementation - you might want more sophisticated versioning
	filteredPaths := make(map[string]PathItem)
	for path, pathItem := range versionedSpec.Paths {
		// Include paths that match the version or are version-agnostic
		if strings.Contains(path, "/"+version+"/") || !strings.Contains(path, "/v") {
			filteredPaths[path] = pathItem
		}
	}
	versionedSpec.Paths = filteredPaths

	return &versionedSpec
}

// generateVersionedSwaggerUIHTML generates versioned Swagger UI HTML
func (m *OpenAPIMiddleware) generateVersionedSwaggerUIHTML(version string) string {
	specURL := fmt.Sprintf("%s/%s%s", m.config.BasePath, version, m.config.DocsPath)

	return fmt.Sprintf(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>%s - API %s</title>
    <link rel="stylesheet" type="text/css" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@%s/swagger-ui.css" />
    <link rel="icon" type="image/png" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@%s/favicon-32x32.png" sizes="32x32" />
    <link rel="icon" type="image/png" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@%s/favicon-16x16.png" sizes="16x16" />
    <style>
        html {
            box-sizing: border-box;
            overflow: -moz-scrollbars-vertical;
            overflow-y: scroll;
        }
        *, *:before, *:after {
            box-sizing: inherit;
        }
        body {
            margin:0;
            background: #fafafa;
        }
        .version-badge {
            position: fixed;
            top: 10px;
            right: 10px;
            background: #61affe;
            color: white;
            padding: 5px 10px;
            border-radius: 4px;
            font-size: 12px;
            z-index: 1000;
        }
    </style>
</head>
<body>
    <div class="version-badge">API %s</div>
    <div id="swagger-ui"></div>
    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@%s/swagger-ui-bundle.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@%s/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: '%s',
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout",
                validatorUrl: null,
                tryItOutEnabled: true,
                supportedSubmitMethods: ['get', 'post', 'put', 'delete', 'patch'],
                onComplete: function(swaggerApi, swaggerUi) {
                    console.log("Swagger UI loaded for API version %s");
                },
                onFailure: function(data) {
                    console.log("Unable to Load SwaggerUI");
                    console.log(data);
                }
            });
        };
    </script>
</body>
</html>
`, m.config.Title, version, m.config.SwaggerUIVersion, m.config.SwaggerUIVersion,
		m.config.SwaggerUIVersion, version, m.config.SwaggerUIVersion, m.config.SwaggerUIVersion,
		specURL, version)
}

// generateVersionedRedocHTML generates versioned Redoc HTML
func (m *OpenAPIMiddleware) generateVersionedRedocHTML(version string) string {
	specURL := fmt.Sprintf("%s/%s%s", m.config.BasePath, version, m.config.DocsPath)

	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>%s - API %s</title>
    <meta charset="utf-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <link href="https://fonts.googleapis.com/css?family=Montserrat:300,400,700|Roboto:300,400,700" rel="stylesheet">
    <style>
        body {
            margin: 0;
            padding: 0;
        }
        .version-badge {
            position: fixed;
            top: 10px;
            right: 10px;
            background: #263238;
            color: white;
            padding: 5px 10px;
            border-radius: 4px;
            font-size: 12px;
            z-index: 1000;
        }
    </style>
</head>
<body>
    <div class="version-badge">API %s</div>
    <redoc spec-url='%s'></redoc>
    <script src="https://cdn.jsdelivr.net/npm/redoc@%s/bundles/redoc.standalone.js"></script>
</body>
</html>
`, m.config.Title, version, version, specURL, m.config.RedocVersion)
}

// DocumentationBuilder helps build OpenAPI documentation from routes
type DocumentationBuilder struct {
	generator     *Generator
	routeAnalyzer *RouteAnalyzer
	reflector     *ControllerReflector
	schemaGen     *SchemaGenerator
}

// NewDocumentationBuilder creates a new documentation builder
func NewDocumentationBuilder(options *GeneratorOptions) *DocumentationBuilder {
	generator := NewGenerator(options)
	schemaGen := NewSchemaGenerator(generator)

	return &DocumentationBuilder{
		generator:     generator,
		routeAnalyzer: NewRouteAnalyzer(),
		reflector:     NewControllerReflector(),
		schemaGen:     schemaGen,
	}
}

// BuildFromGinEngine builds OpenAPI documentation from a Gin engine
func (db *DocumentationBuilder) BuildFromGinEngine(engine *gin.Engine) error {
	// Analyze routes
	err := db.routeAnalyzer.AnalyzeGinEngine(engine)
	if err != nil {
		return fmt.Errorf("failed to analyze routes: %w", err)
	}

	// Build paths from routes
	err = db.buildPaths()
	if err != nil {
		return fmt.Errorf("failed to build paths: %w", err)
	}

	// Generate common schemas
	db.schemaGen.GenerateRequestSchemas()
	db.schemaGen.GenerateResponseSchemas()

	return nil
}

// BuildFromRoutes builds OpenAPI documentation from route information
func (db *DocumentationBuilder) BuildFromRoutes(routes []gin.RouteInfo) error {
	// Analyze routes
	err := db.routeAnalyzer.AnalyzeRoutes(routes)
	if err != nil {
		return fmt.Errorf("failed to analyze routes: %w", err)
	}

	// Build paths from routes
	err = db.buildPaths()
	if err != nil {
		return fmt.Errorf("failed to build paths: %w", err)
	}

	// Generate common schemas
	db.schemaGen.GenerateRequestSchemas()
	db.schemaGen.GenerateResponseSchemas()

	return nil
}

// buildPaths builds OpenAPI paths from analyzed routes
func (db *DocumentationBuilder) buildPaths() error {
	routes := db.routeAnalyzer.GetRoutes()

	for _, route := range routes {
		pathItem := db.generator.spec.Paths[route.Path]

		// Create operation
		operation := &Operation{
			Tags:        route.Tags,
			Summary:     route.Summary,
			Description: route.Description,
			OperationID: route.HandlerName,
			Parameters:  db.convertParameters(route.Parameters),
			Responses:   db.convertResponses(route.Responses),
			Security:    route.Security,
			Deprecated:  route.Deprecated,
		}

		// Add request body if present
		if route.RequestBody != nil {
			operation.RequestBody = &RequestBody{
				Description: route.RequestBody.Description,
				Required:    route.RequestBody.Required,
				Content: map[string]MediaType{
					route.RequestBody.ContentType: {
						Schema: route.RequestBody.Schema,
					},
				},
			}
		}

		// Add operation to path item
		switch strings.ToUpper(route.Method) {
		case "GET":
			pathItem.Get = operation
		case "POST":
			pathItem.Post = operation
		case "PUT":
			pathItem.Put = operation
		case "DELETE":
			pathItem.Delete = operation
		case "PATCH":
			pathItem.Patch = operation
		case "OPTIONS":
			pathItem.Options = operation
		case "HEAD":
			pathItem.Head = operation
		}

		db.generator.spec.Paths[route.Path] = pathItem
	}

	return nil
}

// convertParameters converts route parameters to OpenAPI parameters
func (db *DocumentationBuilder) convertParameters(params []RouteParameter) []Parameter {
	var parameters []Parameter

	for _, param := range params {
		parameter := Parameter{
			Name:        param.Name,
			In:          param.In,
			Description: param.Description,
			Required:    param.Required,
			Schema: &Schema{
				Type:    param.Type,
				Example: param.Example,
			},
		}

		if len(param.Enum) > 0 {
			parameter.Schema.Enum = param.Enum
		}

		parameters = append(parameters, parameter)
	}

	return parameters
}

// convertResponses converts route responses to OpenAPI responses
func (db *DocumentationBuilder) convertResponses(responses map[string]RouteResponse) map[string]Response {
	openAPIResponses := make(map[string]Response)

	for code, response := range responses {
		openAPIResponse := Response{
			Description: response.Description,
			Headers:     response.Headers,
		}

		if response.Schema != nil {
			openAPIResponse.Content = map[string]MediaType{
				response.ContentType: {
					Schema:  response.Schema,
					Example: response.Example,
				},
			}
		}

		openAPIResponses[code] = openAPIResponse
	}

	return openAPIResponses
}

// GetGenerator returns the OpenAPI generator
func (db *DocumentationBuilder) GetGenerator() *Generator {
	return db.generator
}

// GetMiddleware returns OpenAPI middleware with default configuration
func (db *DocumentationBuilder) GetMiddleware() *OpenAPIMiddleware {
	return NewOpenAPIMiddleware(db.generator, nil)
}

// GetMiddlewareWithConfig returns OpenAPI middleware with custom configuration
func (db *DocumentationBuilder) GetMiddlewareWithConfig(config *MiddlewareConfig) *OpenAPIMiddleware {
	return NewOpenAPIMiddleware(db.generator, config)
}

// AddTag adds a tag to the OpenAPI specification
func (db *DocumentationBuilder) AddTag(tag Tag) {
	db.generator.spec.Tags = append(db.generator.spec.Tags, tag)
}

// AddServer adds a server to the OpenAPI specification
func (db *DocumentationBuilder) AddServer(server Server) {
	db.generator.spec.Servers = append(db.generator.spec.Servers, server)
}

// SetInfo sets the OpenAPI info section
func (db *DocumentationBuilder) SetInfo(info Info) {
	db.generator.spec.Info = info
}

// AddSecurityScheme adds a security scheme to the OpenAPI specification
func (db *DocumentationBuilder) AddSecurityScheme(name string, scheme SecurityScheme) {
	if db.generator.spec.Components == nil {
		db.generator.spec.Components = &Components{}
	}
	if db.generator.spec.Components.SecuritySchemes == nil {
		db.generator.spec.Components.SecuritySchemes = make(map[string]SecurityScheme)
	}
	db.generator.spec.Components.SecuritySchemes[name] = scheme
}

// SetGlobalSecurity sets global security requirements
func (db *DocumentationBuilder) SetGlobalSecurity(security []SecurityRequirement) {
	db.generator.spec.Security = security
}
