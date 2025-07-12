package cmd

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/rusman-plat-d/golaravel/app/providers"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/openapi"
)

// openapiCmd represents the openapi command
var openapiCmd = &cobra.Command{
	Use:   "openapi",
	Short: "Generate OpenAPI documentation",
	Long: `Generate OpenAPI v3 documentation for your API routes.

This command analyzes your API routes and generates complete OpenAPI documentation
including schemas, parameters, responses, and security definitions.

Examples:
  # Generate OpenAPI documentation to stdout
  go run main.go openapi generate

  # Generate and save to file (creates both JSON and YAML files)
  go run main.go openapi generate --output=docs/openapi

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
including request/response schemas, parameters, authentication, and examples.

When an output file is specified with --output, both JSON and YAML files will be generated.
When no output file is specified, the output is sent to stdout in the format specified by --format.`,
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
	generateCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file path (default: stdout). When specified, both JSON and YAML files are generated")
	generateCmd.Flags().StringVar(&title, "title", "GoLaravel API", "API title")
	generateCmd.Flags().StringVar(&description, "description", "API documentation for GoLaravel framework", "API description")
	generateCmd.Flags().StringVar(&version, "version", "1.0.0", "API version")
	generateCmd.Flags().StringVar(&host, "host", "localhost:8080", "API host")
	generateCmd.Flags().StringVar(&basePath, "base-path", "/api/v1", "API base path")
	generateCmd.Flags().StringSliceVar(&schemes, "schemes", []string{"http"}, "API schemes")
	generateCmd.Flags().StringVar(&format, "format", "json", "Output format for stdout (json, yaml)")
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
	// Validate flags
	if err := validateGenerateFlags(); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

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
	if err := registerAPIRoutes(engine, builder); err != nil {
		return fmt.Errorf("failed to register routes: %w", err)
	}

	// Build documentation from routes
	if err := builder.BuildFromGinEngine(engine); err != nil {
		return fmt.Errorf("failed to build documentation: %w", err)
	}

	// Validate the generated spec
	if warnings := builder.GetGenerator().Validate(); len(warnings) > 0 {
		fmt.Printf("⚠️  OpenAPI spec has %d warnings:\n", len(warnings))
		for _, warning := range warnings {
			fmt.Printf("  - %s\n", warning)
		}
		fmt.Println()
	}

	// Get the generator for spec generation
	generator := builder.GetGenerator()

	// If output file is specified, generate both JSON and YAML
	if outputFile != "" {
		// Ensure output directory exists
		dir := filepath.Dir(outputFile)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create output directory: %w", err)
		}

		// Generate JSON output
		var jsonOutput []byte
		var err error
		if prettify {
			jsonOutput, err = json.MarshalIndent(generator.GetSpec(), "", "  ")
		} else {
			jsonOutput, err = json.Marshal(generator.GetSpec())
		}
		if err != nil {
			return fmt.Errorf("failed to generate JSON output: %w", err)
		}

		// Generate YAML output
		yamlOutput, err := generator.ToYAML()
		if err != nil {
			return fmt.Errorf("failed to generate YAML output: %w", err)
		}

		// Determine file paths
		jsonFilePath := outputFile
		yamlFilePath := outputFile

		// If the output file has a JSON extension, keep it for JSON and change for YAML
		if strings.HasSuffix(strings.ToLower(outputFile), ".json") {
			yamlFilePath = strings.TrimSuffix(outputFile, ".json") + ".yaml"
		} else if strings.HasSuffix(strings.ToLower(outputFile), ".yaml") || strings.HasSuffix(strings.ToLower(outputFile), ".yml") {
			// If the output file has a YAML extension, keep it for YAML and change for JSON
			jsonFilePath = strings.TrimSuffix(outputFile, filepath.Ext(outputFile)) + ".json"
		} else {
			// If no extension, add appropriate extensions
			jsonFilePath = outputFile + ".json"
			yamlFilePath = outputFile + ".yaml"
		}

		// Write JSON file
		if err := os.WriteFile(jsonFilePath, jsonOutput, 0644); err != nil {
			return fmt.Errorf("failed to write JSON output file: %w", err)
		}

		// Write YAML file
		if err := os.WriteFile(yamlFilePath, yamlOutput, 0644); err != nil {
			return fmt.Errorf("failed to write YAML output file: %w", err)
		}

		// Show statistics
		stats := generator.GetStatistics()
		fmt.Printf("✅ OpenAPI documentation generated:\n")
		fmt.Printf("  - JSON: %s\n", jsonFilePath)
		fmt.Printf("  - YAML: %s\n", yamlFilePath)
		fmt.Printf("📊 Statistics:\n")
		fmt.Printf("  - Paths: %v\n", stats["paths"])
		fmt.Printf("  - Schemas: %v\n", stats["schemas"])
		fmt.Printf("  - Operations: %v\n", stats["operations"])
		fmt.Printf("  - Parameters: %v\n", stats["parameters"])
		fmt.Printf("  - Responses: %v\n", stats["responses"])
	} else {
		// Output to stdout based on format flag
		var output []byte
		var err error

		if format == "yaml" {
			output, err = generator.ToYAML()
		} else {
			if prettify {
				output, err = json.MarshalIndent(generator.GetSpec(), "", "  ")
			} else {
				output, err = json.Marshal(generator.GetSpec())
			}
		}

		if err != nil {
			return fmt.Errorf("failed to generate output: %w", err)
		}

		fmt.Print(string(output))
	}

	return nil
}

func runServeDocs(cmd *cobra.Command, args []string) error {
	// Validate serve flags
	if err := validateServeFlags(); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

	// Create a new application instance
	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to create application: %w", err)
	}

	// Register all necessary service providers
	app.RegisterProvider(providers.NewAppServiceProvider())
	app.RegisterProvider(providers.NewRouteServiceProvider())
	app.RegisterProvider(providers.NewOpenAPIServiceProvider())

	// Boot the application to initialize all services
	if err := app.Boot(); err != nil {
		return fmt.Errorf("failed to boot application: %w", err)
	}

	// Now we can safely access the OpenAPI generator and middleware config
	generator := app.MustMake("openapi.generator").(*openapi.Generator)
	middlewareConfig := app.MustMake("openapi.middleware.config").(*openapi.MiddlewareConfig)

	// Override only the port and basePath from command line flags
	middlewareConfig.BasePath = docsPath

	// Create documentation server
	docServer := gin.New()
	docServer.Use(gin.Recovery())

	// Register documentation routes using the same middleware as the main app
	middleware := openapi.NewOpenAPIMiddleware(generator, middlewareConfig)
	middleware.RegisterRoutes(docServer)

	// Show statistics
	stats := generator.GetStatistics()
	fmt.Printf("🚀 OpenAPI documentation server starting on :%d\n", port)
	fmt.Printf("📊 Generated documentation with:\n")
	fmt.Printf("  - Paths: %v\n", stats["paths"])
	fmt.Printf("  - Schemas: %v\n", stats["schemas"])
	fmt.Printf("  - Operations: %v\n", stats["operations"])
	fmt.Printf("🌐 Access URLs:\n")
	fmt.Printf("  - Swagger UI: http://localhost:%d%s%s\n", port, docsPath, middlewareConfig.SwaggerUIPath)
	fmt.Printf("  - Redoc: http://localhost:%d%s%s\n", port, docsPath, middlewareConfig.RedocPath)
	fmt.Printf("  - OpenAPI JSON: http://localhost:%d%s%s\n", port, docsPath, middlewareConfig.DocsPath)
	fmt.Printf("  - OpenAPI YAML: http://localhost:%d%s/openapi.yaml\n", port, docsPath)

	// Add versioned API URLs if versioning is enabled
	if middlewareConfig.EnableAPIVersioning {
		for _, version := range middlewareConfig.APIVersions {
			fmt.Printf("  - OpenAPI YAML (%s): http://localhost:%d%s/%s/openapi.yaml\n", version, port, docsPath, version)
		}
	}

	if middlewareConfig.EnableAuth {
		fmt.Printf("🔐 Authentication enabled\n")
	}

	return docServer.Run(fmt.Sprintf(":%d", port))
}

func runValidate(cmd *cobra.Command, args []string) error {
	var filename string
	if len(args) > 0 {
		filename = args[0]
	} else {
		filename = "docs/openapi.json"
	}

	// Check if file exists
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return fmt.Errorf("file does not exist: %s", filename)
	}

	// Read the file
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", filename, err)
	}

	// Determine file format
	var spec openapi.OpenAPISpec
	if strings.HasSuffix(filename, ".yaml") || strings.HasSuffix(filename, ".yml") {
		// Parse YAML
		if err := yaml.Unmarshal(data, &spec); err != nil {
			return fmt.Errorf("failed to parse YAML OpenAPI spec: %w", err)
		}
	} else {
		// Parse JSON
		if err := json.Unmarshal(data, &spec); err != nil {
			return fmt.Errorf("failed to parse JSON OpenAPI spec: %w", err)
		}
	}

	// Create a generator for validation
	generator := openapi.NewGenerator(&openapi.GeneratorOptions{})
	generator.SetInfo(spec.Info)

	// Set the spec for validation
	if spec.Components != nil {
		for name, schema := range spec.Components.Schemas {
			generator.AddSchema(name, schema)
		}
	}

	for path, pathItem := range spec.Paths {
		generator.AddPath(path, pathItem)
	}

	// Validate the spec
	errors := generator.Validate()

	// Basic required field validation
	validationErrors := []string{}

	if spec.OpenAPI == "" {
		validationErrors = append(validationErrors, "missing OpenAPI version")
	} else if !strings.HasPrefix(spec.OpenAPI, "3.0") {
		validationErrors = append(validationErrors, fmt.Sprintf("unsupported OpenAPI version: %s (expected 3.0.x)", spec.OpenAPI))
	}

	if spec.Info.Title == "" {
		validationErrors = append(validationErrors, "missing API title in info section")
	}

	if spec.Info.Version == "" {
		validationErrors = append(validationErrors, "missing API version in info section")
	}

	if len(spec.Paths) == 0 {
		validationErrors = append(validationErrors, "no paths defined")
	}

	// Additional strict validation
	if strict {
		// Validate each path
		for path, pathItem := range spec.Paths {
			hasOperations := pathItem.Get != nil || pathItem.Post != nil || pathItem.Put != nil ||
				pathItem.Delete != nil || pathItem.Patch != nil || pathItem.Options != nil || pathItem.Head != nil

			if !hasOperations {
				validationErrors = append(validationErrors, fmt.Sprintf("path %s has no operations", path))
			}

			// Validate operations
			operations := []*openapi.Operation{pathItem.Get, pathItem.Post, pathItem.Put, pathItem.Delete, pathItem.Patch, pathItem.Options, pathItem.Head}
			for _, op := range operations {
				if op != nil {
					if len(op.Responses) == 0 {
						validationErrors = append(validationErrors, fmt.Sprintf("operation in path %s has no responses defined", path))
					}
					if op.OperationID == "" {
						validationErrors = append(validationErrors, fmt.Sprintf("operation in path %s missing operationId", path))
					}
				}
			}
		}

		// Validate schemas
		if spec.Components != nil && spec.Components.Schemas != nil {
			for name, schema := range spec.Components.Schemas {
				if schema.Type == "" && schema.Ref == "" && len(schema.AllOf) == 0 && len(schema.OneOf) == 0 && len(schema.AnyOf) == 0 {
					validationErrors = append(validationErrors, fmt.Sprintf("schema %s has no type, reference, or composition", name))
				}
			}
		}

		// Validate security schemes
		if len(spec.Security) > 0 {
			if spec.Components == nil || spec.Components.SecuritySchemes == nil {
				validationErrors = append(validationErrors, "security requirements defined but no security schemes provided")
			}
		}
	}

	// Combine all validation errors
	allErrors := append(validationErrors, errors...)

	if len(allErrors) > 0 {
		fmt.Printf("❌ OpenAPI specification %s has %d validation errors:\n", filename, len(allErrors))
		for i, err := range allErrors {
			fmt.Printf("  %d. %s\n", i+1, err)
		}
		return fmt.Errorf("validation failed")
	}

	// Show success with statistics
	stats := map[string]int{
		"paths":      len(spec.Paths),
		"operations": 0,
		"schemas":    0,
		"parameters": 0,
		"responses":  0,
	}

	// Count operations
	for _, pathItem := range spec.Paths {
		if pathItem.Get != nil {
			stats["operations"]++
		}
		if pathItem.Post != nil {
			stats["operations"]++
		}
		if pathItem.Put != nil {
			stats["operations"]++
		}
		if pathItem.Delete != nil {
			stats["operations"]++
		}
		if pathItem.Patch != nil {
			stats["operations"]++
		}
		if pathItem.Options != nil {
			stats["operations"]++
		}
		if pathItem.Head != nil {
			stats["operations"]++
		}
	}

	// Count components
	if spec.Components != nil {
		if spec.Components.Schemas != nil {
			stats["schemas"] = len(spec.Components.Schemas)
		}
		if spec.Components.Parameters != nil {
			stats["parameters"] = len(spec.Components.Parameters)
		}
		if spec.Components.Responses != nil {
			stats["responses"] = len(spec.Components.Responses)
		}
	}

	fmt.Printf("✅ OpenAPI specification %s is valid\n", filename)
	fmt.Printf("📊 Specification contains:\n")
	fmt.Printf("  - OpenAPI version: %s\n", spec.OpenAPI)
	fmt.Printf("  - API title: %s\n", spec.Info.Title)
	fmt.Printf("  - API version: %s\n", spec.Info.Version)
	fmt.Printf("  - Paths: %d\n", stats["paths"])
	fmt.Printf("  - Operations: %d\n", stats["operations"])
	fmt.Printf("  - Schemas: %d\n", stats["schemas"])
	fmt.Printf("  - Parameters: %d\n", stats["parameters"])
	fmt.Printf("  - Responses: %d\n", stats["responses"])

	return nil
}

// validateGenerateFlags validates the generate command flags
func validateGenerateFlags() error {
	if title == "" {
		return fmt.Errorf("title cannot be empty")
	}

	if version == "" {
		return fmt.Errorf("version cannot be empty")
	}

	if format != "json" && format != "yaml" {
		return fmt.Errorf("format must be 'json' or 'yaml', got: %s", format)
	}

	if outputFile != "" {
		// Check if output directory is writable
		dir := filepath.Dir(outputFile)
		if dir != "." {
			if _, err := os.Stat(dir); os.IsNotExist(err) {
				// Directory doesn't exist, check if parent is writable
				parent := filepath.Dir(dir)
				if _, err := os.Stat(parent); os.IsNotExist(err) {
					return fmt.Errorf("output directory parent does not exist: %s", parent)
				}
			}
		}
	}

	// Validate schemes
	validSchemes := map[string]bool{"http": true, "https": true, "ws": true, "wss": true}
	for _, scheme := range schemes {
		if !validSchemes[scheme] {
			return fmt.Errorf("invalid scheme: %s (valid: http, https, ws, wss)", scheme)
		}
	}

	return nil
}

// validateServeFlags validates the serve command flags
func validateServeFlags() error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got: %d", port)
	}

	if !strings.HasPrefix(docsPath, "/") {
		return fmt.Errorf("docs-path must start with '/', got: %s", docsPath)
	}

	if authUser != "" && authPass == "" {
		return fmt.Errorf("auth-pass is required when auth-user is provided")
	}

	if authPass != "" && authUser == "" {
		return fmt.Errorf("auth-user is required when auth-pass is provided")
	}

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
