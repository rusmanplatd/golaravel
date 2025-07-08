package openapi

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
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
}

// NewOpenAPIMiddleware creates a new OpenAPI middleware
func NewOpenAPIMiddleware(generator *Generator, config *MiddlewareConfig) *OpenAPIMiddleware {
	if config == nil {
		config = &MiddlewareConfig{
			BasePath:         "/docs",
			SwaggerUIPath:    "/swagger",
			DocsPath:         "/openapi.json",
			RedocPath:        "/redoc",
			SwaggerUIVersion: "4.15.5",
			RedocVersion:     "2.0.0",
			Title:            "GoLaravel API Documentation",
			EnableSwaggerUI:  true,
			EnableRedoc:      true,
			EnableAuth:       false,
			AuthUsers:        make(map[string]string),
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

	// Add authentication if enabled
	if m.config.EnableAuth {
		docs.Use(gin.BasicAuth(gin.Accounts(m.config.AuthUsers)))
	}

	// OpenAPI JSON spec endpoint
	docs.GET(m.config.DocsPath, m.handleOpenAPISpec)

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

// handleOpenAPISpec serves the OpenAPI JSON specification
func (m *OpenAPIMiddleware) handleOpenAPISpec(c *gin.Context) {
	spec := m.generator.GetSpec()

	// Set CORS headers
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

	c.JSON(http.StatusOK, spec)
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
