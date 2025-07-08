# OpenAPI Generator Documentation

The GoLaravel OpenAPI Generator provides automatic OpenAPI v3 specification generation from your API routes, with smart schema detection, middleware integration, and comprehensive CLI tools.

## Features

### Core Features
- **Automatic Route Analysis**: Extracts API endpoints from Gin routes with intelligent pattern detection
- **Smart Schema Generation**: Generates OpenAPI schemas from Go structs with ULID support and GoLaravel patterns
- **ULID Support**: Native support for ULID fields with proper validation and examples
- **Audit Trail Integration**: Automatic detection of GoLaravel's BaseModel audit fields
- **Middleware Integration**: Built-in documentation serving with Swagger UI and Redoc
- **CLI Tools**: Comprehensive command-line interface for generation, validation, and serving

### Security & Performance Features
- **API Versioning**: Support for multiple API versions with automatic filtering
- **Rate Limiting**: Built-in rate limiting for documentation endpoints
- **CORS Support**: Configurable CORS headers for cross-origin requests
- **Security Headers**: Automatic security headers (CSP, XSS protection, etc.)
- **Caching**: Smart caching for static assets with proper cache headers
- **Authentication**: Optional basic authentication for documentation access

### Validation & Quality
- **Comprehensive Validation**: OpenAPI 3.0.3 compliance checking with detailed error reporting
- **Statistics Reporting**: Detailed metrics on generated documentation
- **Warning System**: Non-blocking warnings for potential improvements
- **Strict Mode**: Additional validation for production-ready specifications

## Quick Start

### 1. Generate OpenAPI Documentation

```bash
# Generate to stdout
go run main.go openapi generate

# Generate to file with statistics
go run main.go openapi generate --output=docs/openapi.json --prettify

# Generate YAML format
go run main.go openapi generate --format=yaml --output=docs/openapi.yaml

# Custom configuration
go run main.go openapi generate \
  --title="My API" \
  --version="2.0.0" \
  --host="api.example.com" \
  --base-path="/api/v2" \
  --schemes=https
```

### 2. Serve Interactive Documentation

```bash
# Serve with default settings
go run main.go openapi serve-docs

# Custom port and path
go run main.go openapi serve-docs --port=8081 --docs-path=/api-docs

# With authentication
go run main.go openapi serve-docs --auth-user=admin --auth-pass=secret

# The server provides:
# - Swagger UI: http://localhost:8081/docs/swagger
# - Redoc: http://localhost:8081/docs/redoc
# - OpenAPI JSON: http://localhost:8081/docs/openapi.json
```

### 3. Validate OpenAPI Specifications

```bash
# Validate JSON file
go run main.go openapi validate docs/openapi.json

# Validate YAML file
go run main.go openapi validate docs/openapi.yaml

# Strict validation for production
go run main.go openapi validate --strict docs/openapi.json

# Auto-detect file if not specified (looks for docs/openapi.json)
go run main.go openapi validate
```

## Advanced Configuration

### Middleware Configuration

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/rusman-plat-d/golaravel/internal/openapi"
)

func setupDocumentation() {
    // Create generator with options
    options := &openapi.GeneratorOptions{
        Title:       "GoLaravel API",
        Description: "Complete API documentation with security and versioning",
        Version:     "1.0.0",
        BasePath:    "/api/v1",
        Host:        "localhost:8080",
        Schemes:     []string{"http", "https"},
    }
    
    // Build documentation
    builder := openapi.NewDocumentationBuilder(options)
    
    // Configure middleware with all features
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
        EnableAuth:          true,
        AuthUsers:           map[string]string{"admin": "secret"},
        EnableCORS:          true,
        CORSOrigins:         []string{"https://myapp.com", "http://localhost:3000"},
        EnableRateLimit:     true,
        RateLimitRequests:   100, // per minute
        EnableAPIVersioning: true,
        APIVersions:         []string{"v1", "v2"},
        DefaultAPIVersion:   "v1",
        EnableSecurity:      true,
        CSPPolicy:           "default-src 'self' 'unsafe-inline' cdn.jsdelivr.net",
        EnableCaching:       true,
        CacheMaxAge:         3600, // 1 hour
    }
    
    // Register routes
    router := gin.New()
    middleware := builder.GetMiddlewareWithConfig(middlewareConfig)
    middleware.RegisterRoutes(router)
}
```

### API Versioning

When versioning is enabled, the middleware creates separate documentation for each API version:

```
/docs/v1/swagger      - Swagger UI for API v1
/docs/v1/redoc        - Redoc for API v1
/docs/v1/openapi.json - OpenAPI spec for API v1
/docs/v2/swagger      - Swagger UI for API v2
/docs/v2/redoc        - Redoc for API v2
/docs/v2/openapi.json - OpenAPI spec for API v2
```

The middleware automatically filters paths and updates spec information for each version.

## Schema Generation

### ULID Support

The generator automatically detects and properly handles ULID fields:

```go
type User struct {
    ID        string    `json:"id" gorm:"primaryKey;type:char(26)"` // Detected as ULID
    CreatedBy string    `json:"created_by" gorm:"type:char(26)"`    // Detected as ULID
    UpdatedBy string    `json:"updated_by" gorm:"type:char(26)"`    // Detected as ULID
    Email     string    `json:"email" gorm:"unique"`                 // Detected as email
    Name      string    `json:"name"`                                // Regular string
}
```

Generated schema:
```json
{
  "User": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "minLength": 26,
        "maxLength": 26,
        "pattern": "^[0-9A-HJKMNP-TV-Z]{26}$",
        "example": "01ARZ3NDEKTSV4RRFFQ69G5FAV"
      },
      "email": {
        "type": "string",
        "format": "email",
        "example": "user@example.com"
      }
    }
  }
}
```

### GoLaravel Patterns

The generator recognizes common GoLaravel patterns:

```go
type BaseModel struct {
    ID        string     `json:"id" gorm:"primaryKey;type:char(26)"`
    CreatedAt time.Time  `json:"created_at"`
    CreatedBy string     `json:"created_by" gorm:"type:char(26)"`
    UpdatedAt time.Time  `json:"updated_at"`
    UpdatedBy string     `json:"updated_by" gorm:"type:char(26)"`
    DeletedAt *time.Time `json:"deleted_at,omitempty" gorm:"index"`
    DeletedBy *string    `json:"deleted_by,omitempty" gorm:"type:char(26)"`
}

type Article struct {
    BaseModel
    Title       string `json:"title"`
    Slug        string `json:"slug" gorm:"unique"`
    Content     string `json:"content"`
    Status      string `json:"status" gorm:"default:'draft'"`
    PublishedAt *time.Time `json:"published_at,omitempty"`
}
```

Automatic field detection:
- **ULID fields**: `id`, `*_id`, `created_by`, `updated_by`, `deleted_by`
- **Timestamp fields**: `created_at`, `updated_at`, `deleted_at`, `published_at`
- **Status fields**: `status` with enum values
- **Slug fields**: URL-safe string patterns
- **Email fields**: Email format validation

## Route Analysis

### Automatic Parameter Detection

The route analyzer automatically detects and generates parameters:

```go
// GET /api/v1/users - List users with pagination
func (c *UserController) GetUsers(ctx *gin.Context) {
    // Automatically generates:
    // - cursor: pagination cursor
    // - limit: page size (default 10)
    // - search: search query
}

// GET /api/v1/users/:id - Get user by ID
func (c *UserController) GetUser(ctx *gin.Context) {
    // Automatically generates:
    // - id: path parameter (ULID format)
}

// POST /api/v1/users - Create user
func (c *UserController) CreateUser(ctx *gin.Context) {
    // Automatically generates:
    // - Request body: User schema
    // - Response: Created user with 201 status
}
```

### Method Pattern Recognition

The analyzer recognizes common API patterns:

- **List endpoints**: `GET /resources` → pagination parameters
- **Search endpoints**: `GET /resources/search` → search parameters
- **Get endpoints**: `GET /resources/:id` → ID path parameter
- **Create endpoints**: `POST /resources` → request body + 201 response
- **Update endpoints**: `PUT/PATCH /resources/:id` → ID + body + 200 response
- **Delete endpoints**: `DELETE /resources/:id` → ID + 204 response

## CLI Commands

### Generate Command

```bash
go run main.go openapi generate [flags]

Flags:
  -o, --output string         Output file path (default: stdout)
      --title string          API title (default "GoLaravel API")
      --description string    API description
      --version string        API version (default "1.0.0")
      --host string          API host (default "localhost:8080")
      --base-path string     API base path (default "/api/v1")
      --schemes strings      API schemes (default [http])
      --format string        Output format: json, yaml (default "json")
      --controllers string   Controllers directory (default "app/controllers/api")
      --include-models       Include model schemas (default true)
      --prettify            Pretty print JSON output (default true)
```

### Serve Command

```bash
go run main.go openapi serve-docs [flags]

Flags:
      --port int            Port to serve documentation (default 8081)
      --docs-path string    Documentation base path (default "/docs")
      --auth-user string    Basic auth username
      --auth-pass string    Basic auth password
```

### Validate Command

```bash
go run main.go openapi validate [file] [flags]

Flags:
      --strict    Enable strict validation for production

Examples:
  go run main.go openapi validate                    # Validate docs/openapi.json
  go run main.go openapi validate docs/api.yaml     # Validate specific file
  go run main.go openapi validate --strict          # Strict validation
```

## Validation Features

### Standard Validation

- OpenAPI version compliance (3.0.x required)
- Required fields (title, version, paths)
- Basic structure validation
- Reference validation

### Strict Validation

Additional checks for production readiness:
- All operations have responses defined
- All operations have operationId
- All schemas have types or references
- Security schemes match security requirements
- No empty path items

### Validation Output

```bash
❌ OpenAPI specification docs/openapi.json has 3 validation errors:
  1. missing API title in info section
  2. operation in path /users/{id} missing operationId
  3. schema User has no type, reference, or composition

✅ OpenAPI specification docs/openapi.json is valid
📊 Specification contains:
  - OpenAPI version: 3.0.3
  - API title: GoLaravel API
  - API version: 1.0.0
  - Paths: 15
  - Operations: 42
  - Schemas: 8
  - Parameters: 12
  - Responses: 6
```

## Integration Examples

### Basic Integration

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/rusman-plat-d/golaravel/internal/openapi"
)

func main() {
    // Create Gin router
    router := gin.Default()
    
    // Register your API routes
    api := router.Group("/api/v1")
    api.GET("/users", getUsersHandler)
    api.POST("/users", createUserHandler)
    api.GET("/users/:id", getUserHandler)
    
    // Setup OpenAPI documentation
    options := &openapi.GeneratorOptions{
        Title:       "My API",
        Description: "API for my application",
        Version:     "1.0.0",
        BasePath:    "/api/v1",
    }
    
    builder := openapi.NewDocumentationBuilder(options)
    builder.BuildFromGinEngine(router)
    
    // Add documentation routes
    middleware := builder.GetMiddleware()
    middleware.RegisterRoutes(router)
    
    // Start server
    router.Run(":8080")
}
```

### Production Configuration

```go
func setupProductionDocs(router *gin.Engine) {
    options := &openapi.GeneratorOptions{
        Title:       "Production API",
        Description: "Secure API with comprehensive documentation",
        Version:     "2.0.0",
        BasePath:    "/api/v2",
        Host:        "api.example.com",
        Schemes:     []string{"https"},
    }
    
    builder := openapi.NewDocumentationBuilder(options)
    builder.BuildFromGinEngine(router)
    
    // Production middleware configuration
    config := &openapi.MiddlewareConfig{
        BasePath:            "/docs",
        EnableAuth:          true,
        AuthUsers:           map[string]string{"admin": "secure-password"},
        EnableCORS:          true,
        CORSOrigins:         []string{"https://admin.example.com"},
        EnableRateLimit:     true,
        RateLimitRequests:   50, // Conservative for docs
        EnableSecurity:      true,
        CSPPolicy:           "default-src 'self'; script-src 'self' 'unsafe-inline' cdn.jsdelivr.net",
        EnableAPIVersioning: true,
        APIVersions:         []string{"v1", "v2"},
        DefaultAPIVersion:   "v2",
        EnableCaching:       true,
        CacheMaxAge:         7200, // 2 hours
    }
    
    middleware := builder.GetMiddlewareWithConfig(config)
    middleware.RegisterRoutes(router)
}
```

## Best Practices

### 1. Documentation Structure

- Use clear, descriptive titles and descriptions
- Include comprehensive examples for all endpoints
- Document all possible response codes
- Provide meaningful error response schemas

### 2. Security

- Always enable authentication for production documentation
- Use HTTPS schemes in production
- Configure appropriate CORS origins
- Set restrictive CSP policies

### 3. Performance

- Enable caching for static assets
- Use appropriate rate limiting
- Consider API versioning for backward compatibility
- Validate specifications before deployment

### 4. Maintenance

- Regenerate documentation after API changes
- Use strict validation in CI/CD pipelines
- Monitor documentation access and usage
- Keep OpenAPI versions up to date

## Troubleshooting

### Common Issues

1. **Missing Operations**: Ensure route handlers are properly registered before building documentation
2. **Schema Generation**: Verify struct tags are properly formatted for JSON and GORM
3. **ULID Detection**: Use consistent field naming (`id`, `user_id`, etc.) and proper GORM tags
4. **Validation Errors**: Run with `--strict` flag to catch production issues early

### Debug Mode

Enable verbose output for troubleshooting:

```bash
go run main.go openapi generate --verbose
go run main.go openapi serve-docs --verbose
go run main.go openapi validate --verbose
```

## Contributing

The OpenAPI generator is designed to be extensible. Key areas for contribution:

- **Schema Generators**: Add support for additional Go types
- **Route Analyzers**: Improve pattern recognition for different frameworks
- **Validation Rules**: Add more comprehensive OpenAPI validation
- **Middleware Features**: Add new security and performance features

For more information, see the [Contributing Guide](../CONTRIBUTING.md). 