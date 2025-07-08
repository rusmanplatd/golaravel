package cmd

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/internal/openapi"
)

// openapiCmd represents the openapi command
var openapiCmd = &cobra.Command{
	Use:   "openapi",
	Short: "Generate OpenAPI documentation",
	Long: `Generate OpenAPI v3 documentation for your API routes.

This command analyzes your API routes and generates comprehensive OpenAPI documentation
including schemas, parameters, responses, and security definitions.

Examples:
  # Generate OpenAPI documentation to stdout
  go run main.go openapi generate

  # Generate and save to file
  go run main.go openapi generate --output=docs/openapi.json

  # Generate with custom configuration
  go run main.go openapi generate --title="My API" --version="2.0.0"

  # Generate and serve documentation
  go run main.go openapi serve

  # Validate existing OpenAPI spec
  go run main.go openapi validate docs/openapi.json`,
}

// generateCmd represents the generate command
var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate OpenAPI documentation",
	Long: `Generate OpenAPI v3 documentation from your API routes.

This command analyzes your application routes and generates a complete OpenAPI specification
including request/response schemas, parameters, authentication, and examples.`,
	RunE: runGenerate,
}

// serveDocsCmd represents the serve-docs command
var serveDocsCmd = &cobra.Command{
	Use:   "serve-docs",
	Short: "Serve OpenAPI documentation",
	Long: `Generate and serve OpenAPI documentation with Swagger UI.

This command generates OpenAPI documentation and serves it with an interactive
Swagger UI interface for easy API exploration and testing.`,
	RunE: runServeDocs,
}

// validateCmd represents the validate command
var validateCmd = &cobra.Command{
	Use:   "validate [file]",
	Short: "Validate OpenAPI specification",
	Long: `Validate an OpenAPI specification file.

This command validates an OpenAPI specification file for syntax errors,
schema compliance, and best practices.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runValidate,
}

var (
	// Generate command flags
	outputFile    string
	title         string
	description   string
	version       string
	host          string
	basePath      string
	schemes       []string
	format        string
	controllers   string
	includeModels bool
	prettify      bool

	// Serve command flags
	port     int
	docsPath string
	authUser string
	authPass string

	// Validate command flags
	strict bool
)

func init() {
	rootCmd.AddCommand(openapiCmd)
	openapiCmd.AddCommand(generateCmd)
	openapiCmd.AddCommand(serveDocsCmd)
	openapiCmd.AddCommand(validateCmd)

	// Generate command flags
	generateCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file path (default: stdout)")
	generateCmd.Flags().StringVar(&title, "title", "GoLaravel API", "API title")
	generateCmd.Flags().StringVar(&description, "description", "API documentation for GoLaravel framework", "API description")
	generateCmd.Flags().StringVar(&version, "version", "1.0.0", "API version")
	generateCmd.Flags().StringVar(&host, "host", "localhost:8080", "API host")
	generateCmd.Flags().StringVar(&basePath, "base-path", "/api/v1", "API base path")
	generateCmd.Flags().StringSliceVar(&schemes, "schemes", []string{"http"}, "API schemes")
	generateCmd.Flags().StringVar(&format, "format", "json", "Output format (json, yaml)")
	generateCmd.Flags().StringVar(&controllers, "controllers", "app/controllers/api", "Controllers directory")
	generateCmd.Flags().BoolVar(&includeModels, "include-models", true, "Include model schemas")
	generateCmd.Flags().BoolVar(&prettify, "prettify", true, "Pretty print JSON output")

	// Serve docs command flags
	serveDocsCmd.Flags().IntVar(&port, "port", 8081, "Port to serve documentation")
	serveDocsCmd.Flags().StringVar(&docsPath, "docs-path", "/docs", "Documentation base path")
	serveDocsCmd.Flags().StringVar(&authUser, "auth-user", "", "Basic auth username")
	serveDocsCmd.Flags().StringVar(&authPass, "auth-pass", "", "Basic auth password")

	// Validate command flags
	validateCmd.Flags().BoolVar(&strict, "strict", false, "Enable strict validation")
}

func runGenerate(cmd *cobra.Command, args []string) error {
	// Create generator options
	options := &openapi.GeneratorOptions{
		Title:       title,
		Description: description,
		Version:     version,
		BasePath:    basePath,
		Host:        host,
		Schemes:     schemes,
		Tags:        getDefaultTags(),
		Security:    getDefaultSecurity(),
	}

	// Create documentation builder
	builder := openapi.NewDocumentationBuilder(options)

	// Create a mock Gin engine to analyze routes
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()

	// Register routes (this would need to be adapted based on your actual route registration)
	err := registerAPIRoutes(engine, builder)
	if err != nil {
		return fmt.Errorf("failed to register routes: %w", err)
	}

	// Build documentation from routes
	err = builder.BuildFromGinEngine(engine)
	if err != nil {
		return fmt.Errorf("failed to build documentation: %w", err)
	}

	// Generate output
	var output []byte
	if format == "yaml" {
		output, err = builder.GetGenerator().ToYAML()
	} else {
		if prettify {
			output, err = json.MarshalIndent(builder.GetGenerator().GetSpec(), "", "  ")
		} else {
			output, err = json.Marshal(builder.GetGenerator().GetSpec())
		}
	}

	if err != nil {
		return fmt.Errorf("failed to generate output: %w", err)
	}

	// Write output
	if outputFile != "" {
		// Ensure output directory exists
		dir := filepath.Dir(outputFile)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create output directory: %w", err)
		}

		err = ioutil.WriteFile(outputFile, output, 0644)
		if err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
		fmt.Printf("OpenAPI documentation generated: %s\n", outputFile)
	} else {
		fmt.Print(string(output))
	}

	return nil
}

func runServeDocs(cmd *cobra.Command, args []string) error {
	// Create generator options
	options := &openapi.GeneratorOptions{
		Title:       title,
		Description: description,
		Version:     version,
		BasePath:    basePath,
		Host:        host,
		Schemes:     schemes,
		Tags:        getDefaultTags(),
		Security:    getDefaultSecurity(),
	}

	// Create documentation builder
	builder := openapi.NewDocumentationBuilder(options)

	// Create a mock Gin engine to analyze routes
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()

	// Register routes
	err := registerAPIRoutes(engine, builder)
	if err != nil {
		return fmt.Errorf("failed to register routes: %w", err)
	}

	// Build documentation from routes
	err = builder.BuildFromGinEngine(engine)
	if err != nil {
		return fmt.Errorf("failed to build documentation: %w", err)
	}

	// Create documentation server
	docServer := gin.New()
	docServer.Use(gin.Recovery())

	// Configure middleware
	middlewareConfig := &openapi.MiddlewareConfig{
		BasePath:         docsPath,
		SwaggerUIPath:    "/swagger",
		DocsPath:         "/openapi.json",
		RedocPath:        "/redoc",
		SwaggerUIVersion: "4.15.5",
		RedocVersion:     "2.0.0",
		Title:            title,
		EnableSwaggerUI:  true,
		EnableRedoc:      true,
		EnableAuth:       authUser != "" && authPass != "",
		AuthUsers:        map[string]string{},
	}

	if middlewareConfig.EnableAuth {
		middlewareConfig.AuthUsers[authUser] = authPass
	}

	// Register documentation routes
	middleware := builder.GetMiddlewareWithConfig(middlewareConfig)
	middleware.RegisterRoutes(docServer)

	// Start server
	fmt.Printf("OpenAPI documentation server starting on :%d\n", port)
	fmt.Printf("Swagger UI: http://localhost:%d%s%s\n", port, docsPath, middlewareConfig.SwaggerUIPath)
	fmt.Printf("Redoc: http://localhost:%d%s%s\n", port, docsPath, middlewareConfig.RedocPath)
	fmt.Printf("OpenAPI JSON: http://localhost:%d%s%s\n", port, docsPath, middlewareConfig.DocsPath)

	return docServer.Run(fmt.Sprintf(":%d", port))
}

func runValidate(cmd *cobra.Command, args []string) error {
	var filename string
	if len(args) > 0 {
		filename = args[0]
	} else {
		filename = "docs/openapi.json"
	}

	// Read the file
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", filename, err)
	}

	// Parse the OpenAPI spec
	var spec openapi.OpenAPISpec
	err = json.Unmarshal(data, &spec)
	if err != nil {
		return fmt.Errorf("failed to parse OpenAPI spec: %w", err)
	}

	// Basic validation
	if spec.OpenAPI == "" {
		return fmt.Errorf("missing OpenAPI version")
	}

	if spec.Info.Title == "" {
		return fmt.Errorf("missing API title")
	}

	if spec.Info.Version == "" {
		return fmt.Errorf("missing API version")
	}

	if len(spec.Paths) == 0 {
		return fmt.Errorf("no paths defined")
	}

	// Additional strict validation
	if strict {
		// Validate each path
		for path, pathItem := range spec.Paths {
			if pathItem.Get == nil && pathItem.Post == nil && pathItem.Put == nil &&
				pathItem.Delete == nil && pathItem.Patch == nil && pathItem.Options == nil {
				return fmt.Errorf("path %s has no operations", path)
			}
		}

		// Validate schemas
		if spec.Components != nil && spec.Components.Schemas != nil {
			for name, schema := range spec.Components.Schemas {
				if schema.Type == "" && schema.Ref == "" {
					return fmt.Errorf("schema %s has no type or reference", name)
				}
			}
		}
	}

	fmt.Printf("✓ OpenAPI specification %s is valid\n", filename)
	return nil
}

// registerAPIRoutes registers API routes for documentation generation
func registerAPIRoutes(engine *gin.Engine, builder *openapi.DocumentationBuilder) error {
	// Create a simplified API structure for OpenAPI documentation
	// This creates basic route patterns without requiring full service implementations

	v1 := engine.Group("/api/v1")

	// Authentication routes
	auth := v1.Group("/auth")
	{
		auth.POST("/login", mockHandler)
		auth.POST("/register", mockHandler)
		auth.POST("/logout", mockHandler)
		auth.POST("/refresh", mockHandler)
		auth.POST("/forgot-password", mockHandler)
		auth.POST("/reset-password", mockHandler)
		auth.POST("/verify-email", mockHandler)
		auth.POST("/resend-verification", mockHandler)
	}

	// User routes
	users := v1.Group("/users")
	{
		users.GET("", mockHandler)
		users.POST("", mockHandler)
		users.GET("/:id", mockHandler)
		users.PUT("/:id", mockHandler)
		users.DELETE("/:id", mockHandler)
		users.GET("/:id/roles", mockHandler)
		users.POST("/:id/roles", mockHandler)
		users.DELETE("/:id/roles/:role_id", mockHandler)
	}

	// Role routes
	roles := v1.Group("/roles")
	{
		roles.GET("", mockHandler)
		roles.POST("", mockHandler)
		roles.GET("/:id", mockHandler)
		roles.PUT("/:id", mockHandler)
		roles.DELETE("/:id", mockHandler)
		roles.GET("/:id/permissions", mockHandler)
		roles.POST("/:id/permissions", mockHandler)
		roles.DELETE("/:id/permissions/:permission_id", mockHandler)
	}

	// Permission routes
	permissions := v1.Group("/permissions")
	{
		permissions.GET("", mockHandler)
		permissions.POST("", mockHandler)
		permissions.GET("/:id", mockHandler)
		permissions.PUT("/:id", mockHandler)
		permissions.DELETE("/:id", mockHandler)
	}

	// Tenant routes
	tenants := v1.Group("/tenants")
	{
		tenants.GET("", mockHandler)
		tenants.POST("", mockHandler)
		tenants.GET("/:id", mockHandler)
		tenants.PUT("/:id", mockHandler)
		tenants.DELETE("/:id", mockHandler)
		tenants.GET("/:id/users", mockHandler)
		tenants.POST("/:id/users", mockHandler)
		tenants.DELETE("/:id/users/:user_id", mockHandler)
	}

	// Notification routes
	notifications := v1.Group("/notifications")
	{
		notifications.GET("", mockHandler)
		notifications.POST("", mockHandler)
		notifications.GET("/:id", mockHandler)
		notifications.PUT("/:id", mockHandler)
		notifications.DELETE("/:id", mockHandler)
		notifications.POST("/:id/mark-read", mockHandler)
	}

	// File/Storage routes
	files := v1.Group("/files")
	{
		files.GET("", mockHandler)
		files.POST("", mockHandler)
		files.GET("/:id", mockHandler)
		files.PUT("/:id", mockHandler)
		files.DELETE("/:id", mockHandler)
		files.GET("/:id/download", mockHandler)
	}

	// OAuth routes
	oauth := v1.Group("/oauth")
	{
		oauth.POST("/token", mockHandler)
		oauth.POST("/refresh", mockHandler)
		oauth.POST("/revoke", mockHandler)
		oauth.GET("/clients", mockHandler)
		oauth.POST("/clients", mockHandler)
		oauth.GET("/clients/:id", mockHandler)
		oauth.PUT("/clients/:id", mockHandler)
		oauth.DELETE("/clients/:id", mockHandler)
	}

	// Activity log routes
	activityLogs := v1.Group("/activity-logs")
	{
		activityLogs.GET("", mockHandler)
		activityLogs.GET("/:id", mockHandler)
		activityLogs.GET("/user/:user_id", mockHandler)
		activityLogs.GET("/subject/:subject_type/:subject_id", mockHandler)
	}

	// Settings routes
	settings := v1.Group("/settings")
	{
		settings.GET("", mockHandler)
		settings.POST("", mockHandler)
		settings.GET("/:key", mockHandler)
		settings.PUT("/:key", mockHandler)
		settings.DELETE("/:key", mockHandler)
	}

	// Dashboard routes
	dashboard := v1.Group("/dashboard")
	{
		dashboard.GET("", mockHandler)
		dashboard.GET("/stats", mockHandler)
		dashboard.GET("/charts", mockHandler)
		dashboard.GET("/recent", mockHandler)
	}

	return nil
}

// mockHandler is a simple mock handler for route registration
func mockHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "This is a mock endpoint for OpenAPI documentation"})
}

// getDefaultTags returns default tags for the API
func getDefaultTags() []openapi.Tag {
	return []openapi.Tag{
		{
			Name:        "authentication",
			Description: "Authentication and authorization endpoints",
		},
		{
			Name:        "users",
			Description: "User management endpoints",
		},
		{
			Name:        "roles",
			Description: "Role management endpoints",
		},
		{
			Name:        "permissions",
			Description: "Permission management endpoints",
		},
		{
			Name:        "tenants",
			Description: "Multi-tenant management endpoints",
		},
		{
			Name:        "oauth",
			Description: "OAuth2 authentication endpoints",
		},
		{
			Name:        "notifications",
			Description: "Notification management endpoints",
		},
		{
			Name:        "activity-logs",
			Description: "Activity logging endpoints",
		},
		{
			Name:        "dashboard",
			Description: "Dashboard and analytics endpoints",
		},
		{
			Name:        "settings",
			Description: "Application settings endpoints",
		},
		{
			Name:        "files",
			Description: "File upload and management endpoints",
		},
	}
}

// getDefaultSecurity returns default security requirements
func getDefaultSecurity() []openapi.SecurityRequirement {
	return []openapi.SecurityRequirement{
		{"BearerAuth": []string{}},
	}
}
