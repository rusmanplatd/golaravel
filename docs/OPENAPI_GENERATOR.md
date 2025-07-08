# OpenAPI v3 Generator for GoLaravel

The GoLaravel framework includes a powerful OpenAPI v3 generator that automatically creates comprehensive API documentation from your existing routes and controllers. This documentation system supports Swagger UI, Redoc, and provides CLI tools for generating and serving documentation.

## Features

- **Automatic Route Analysis**: Extracts API routes and generates OpenAPI specifications
- **Controller Reflection**: Analyzes Go controller methods and extracts documentation
- **Schema Generation**: Converts Go structs to OpenAPI schemas with validation rules
- **Annotation Support**: Supports OpenAPI annotations in Go comments
- **Multiple Output Formats**: JSON and YAML output support
- **Interactive Documentation**: Swagger UI and Redoc integration
- **CLI Tools**: Command-line tools for generation and validation
- **Middleware Integration**: Easy integration with existing Gin applications

## Quick Start

### 1. Basic Usage

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/rusman-plat-d/golaravel/internal/openapi"
)

func main() {
    // Create your Gin router
    router := gin.Default()
    
    // Register your API routes
    api := router.Group("/api/v1")
    api.GET("/users", getUsersHandler)
    api.POST("/users", createUserHandler)
    
    // Create OpenAPI documentation
    options := &openapi.GeneratorOptions{
        Title:       "My API",
        Description: "API documentation",
        Version:     "1.0.0",
        BasePath:    "/api/v1",
        Host:        "localhost:8080",
        Schemes:     []string{"http"},
    }
    
    builder := openapi.NewDocumentationBuilder(options)
    builder.BuildFromGinEngine(router)
    
    // Add documentation routes
    middleware := builder.GetMiddleware()
    middleware.RegisterRoutes(router)
    
    // Start server
    router.Run(":8080")
    // Visit http://localhost:8080/docs/swagger for Swagger UI
}
```

### 2. CLI Usage

```bash
# Generate OpenAPI documentation
go run main.go openapi generate

# Save to file
go run main.go openapi generate --output=docs/openapi.json

# Serve with Swagger UI
go run main.go openapi serve --port=8081

# Validate specification
go run main.go openapi validate docs/openapi.json
```

## Controller Annotations

Add OpenAPI annotations to your controller methods for enhanced documentation:

```go
// UserController handles user operations
type UserController struct {
    userService services.UserServiceInterface
}

// GetUsers returns a paginated list of users
// @Summary List users
// @Description Get a paginated list of users with optional filtering
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(15)
// @Param search query string false "Search term"
// @Success 200 {object} response.PaginatedResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/users [get]
func (c *UserController) GetUsers(ctx *gin.Context) {
    // Implementation
}

// CreateUser creates a new user
// @Summary Create user
// @Description Create a new user account
// @Tags users
// @Accept json
// @Produce json
// @Param user body requests.CreateUserRequest true "User data"
// @Success 201 {object} response.CreatedResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Security BearerAuth
// @Router /api/v1/users [post]
func (c *UserController) CreateUser(ctx *gin.Context) {
    // Implementation
}
```

## Annotation Reference

### Method Annotations

| Annotation | Description | Example |
|------------|-------------|---------|
| `@Summary` | Brief description | `@Summary List users` |
| `@Description` | Detailed description | `@Description Get paginated list of users` |
| `@Tags` | Group endpoints | `@Tags users,admin` |
| `@Accept` | Request content types | `@Accept json` |
| `@Produce` | Response content types | `@Produce json` |
| `@Security` | Security requirements | `@Security BearerAuth` |
| `@Deprecated` | Mark as deprecated | `@Deprecated` |
| `@Router` | Route definition | `@Router /api/v1/users [get]` |

### Parameter Annotations

```go
// @Param name type location required "description" example
@Param id path string true "User ID" "01H8XYZ123456789ABCDEF0123"
@Param page query int false "Page number" 1
@Param user body requests.CreateUserRequest true "User data"
```

**Parameter Locations:**
- `path` - URL path parameter
- `query` - Query string parameter
- `header` - HTTP header
- `cookie` - Cookie value
- `formData` - Form data (deprecated in OpenAPI 3.0)

### Response Annotations

```go
// @Success code {type} description
@Success 200 {object} response.SuccessResponse "Success"
@Success 201 {object} models.User "User created"

// @Failure code {type} description
@Failure 400 {object} response.ErrorResponse "Bad request"
@Failure 404 {object} response.ErrorResponse "Not found"
```

## Schema Generation

The generator automatically converts Go structs to OpenAPI schemas:

```go
type User struct {
    ID        string    `json:"id" gorm:"primaryKey;type:char(26)" example:"01H8XYZ123456789ABCDEF0123"`
    Name      string    `json:"name" binding:"required" example:"John Doe"`
    Email     string    `json:"email" binding:"required,email" example:"john@example.com"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

### Struct Tag Support

| Tag | Purpose | Example |
|-----|---------|---------|
| `json` | JSON field name | `json:"user_name"` |
| `binding` | Validation rules | `binding:"required,email"` |
| `example` | Example value | `example:"john@example.com"` |
| `description` | Field description | `description:"User email address"` |
| `gorm` | Database information | `gorm:"type:char(26)"` |

## Advanced Configuration

### Custom Generator Options

```go
options := &openapi.GeneratorOptions{
    Title:       "GoLaravel API",
    Description: "Comprehensive API for GoLaravel framework",
    Version:     "1.0.0",
    BasePath:    "/api/v1",
    Host:        "api.example.com",
    Schemes:     []string{"https", "http"},
    Tags: []openapi.Tag{
        {
            Name:        "users",
            Description: "User management operations",
        },
        {
            Name:        "auth",
            Description: "Authentication endpoints",
        },
    },
    Security: []openapi.SecurityRequirement{
        {"BearerAuth": []string{}},
        {"OAuth2": []string{"read", "write"}},
    },
}
```

### Middleware Configuration

```go
middlewareConfig := &openapi.MiddlewareConfig{
    BasePath:         "/docs",
    SwaggerUIPath:    "/swagger",
    DocsPath:         "/openapi.json",
    RedocPath:        "/redoc",
    SwaggerUIVersion: "4.15.5",
    RedocVersion:     "2.0.0",
    Title:            "API Documentation",
    EnableSwaggerUI:  true,
    EnableRedoc:      true,
    EnableAuth:       true,
    AuthUsers: map[string]string{
        "admin": "password",
    },
}

middleware := openapi.NewOpenAPIMiddleware(generator, middlewareConfig)
middleware.RegisterRoutes(router)
```

### Security Schemes

```go
// Bearer Token Authentication
builder.AddSecurityScheme("BearerAuth", openapi.SecurityScheme{
    Type:         "http",
    Scheme:       "bearer",
    BearerFormat: "JWT",
    Description:  "JWT Bearer token authentication",
})

// OAuth2 Authentication
builder.AddSecurityScheme("OAuth2", openapi.SecurityScheme{
    Type:        "oauth2",
    Description: "OAuth2 authentication",
    Flows: &openapi.OAuthFlows{
        AuthorizationCode: &openapi.OAuthFlow{
            AuthorizationURL: "/oauth/authorize",
            TokenURL:         "/oauth/token",
            RefreshURL:       "/oauth/refresh",
            Scopes: map[string]string{
                "read":  "Read access",
                "write": "Write access",
                "admin": "Administrative access",
            },
        },
    },
})

// API Key Authentication
builder.AddSecurityScheme("ApiKeyAuth", openapi.SecurityScheme{
    Type:        "apiKey",
    In:          "header",
    Name:        "X-API-Key",
    Description: "API key authentication",
})
```

## CLI Commands

### Generate Command

```bash
go run main.go openapi generate [flags]

Flags:
  -o, --output string         Output file path (default: stdout)
      --title string          API title (default: "GoLaravel API")
      --description string     API description
      --version string         API version (default: "1.0.0")
      --host string           API host (default: "localhost:8080")
      --base-path string      API base path (default: "/api/v1")
      --schemes strings       API schemes (default: ["http"])
      --format string         Output format (json, yaml) (default: "json")
      --controllers string    Controllers directory (default: "app/controllers/api")
      --include-models        Include model schemas (default: true)
      --prettify             Pretty print JSON output (default: true)
```

### Serve Command

```bash
go run main.go openapi serve [flags]

Flags:
      --port int              Port to serve documentation (default: 8081)
      --docs-path string      Documentation base path (default: "/docs")
      --auth-user string      Basic auth username
      --auth-pass string      Basic auth password
```

### Validate Command

```bash
go run main.go openapi validate [file] [flags]

Flags:
      --strict               Enable strict validation
```

## Integration Examples

### With Existing GoLaravel Application

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/rusman-plat-d/golaravel/internal/openapi"
    "github.com/rusman-plat-d/golaravel/routes/api"
)

func main() {
    // Initialize your services
    userService := services.NewUserService()
    authService := services.NewAuthService()
    // ... other services

    // Create router and register routes
    router := gin.Default()
    api.V1Routes(router, userService, authService /* ... other services */)

    // Add OpenAPI documentation
    options := &openapi.GeneratorOptions{
        Title:       "GoLaravel API",
        Description: "Complete API documentation",
        Version:     "1.0.0",
        BasePath:    "/api/v1",
        Host:        "localhost:8080",
        Schemes:     []string{"http"},
    }

    builder := openapi.NewDocumentationBuilder(options)
    builder.BuildFromGinEngine(router)

    // Configure and add middleware
    middleware := builder.GetMiddleware()
    middleware.RegisterRoutes(router)

    router.Run(":8080")
}
```

### Custom Schema Registration

```go
// Register custom schemas
schemaGen := openapi.NewSchemaGenerator(generator)

// Add custom user schema
userSchema := &openapi.Schema{
    Type: "object",
    Properties: map[string]*openapi.Schema{
        "id": {
            Type:        "string",
            Format:      "ulid",
            Description: "User identifier",
            Example:     "01H8XYZ123456789ABCDEF0123",
        },
        "name": {
            Type:        "string",
            Description: "User full name",
            Example:     "John Doe",
        },
        "email": {
            Type:        "string",
            Format:      "email",
            Description: "User email address",
            Example:     "john@example.com",
        },
    },
    Required: []string{"id", "name", "email"},
}

schemaGen.AddSchema("User", userSchema)
```

## Best Practices

### 1. Consistent Annotations

- Always include `@Summary` and `@Description`
- Use consistent tag names across related endpoints
- Include all possible response codes
- Document all parameters with examples

### 2. Schema Design

- Use meaningful schema names
- Include validation constraints
- Provide realistic examples
- Document all required fields

### 3. Security Documentation

- Document all authentication methods
- Specify required scopes for OAuth2
- Include security requirements on protected endpoints

### 4. Error Handling

- Document all error responses
- Use consistent error schema
- Include error codes and messages

### 5. Versioning

- Include version in API info
- Use consistent versioning scheme
- Document breaking changes

## Troubleshooting

### Common Issues

1. **Missing Routes**: Ensure routes are registered before building documentation
2. **Schema Not Found**: Check struct names and import paths
3. **Annotation Parsing**: Verify annotation syntax matches specification
4. **Authentication Issues**: Check middleware configuration and credentials

### Debug Mode

Enable debug logging for troubleshooting:

```go
gin.SetMode(gin.DebugMode)
```

### Validation Errors

Use the validate command to check specification:

```bash
go run main.go openapi validate --strict docs/openapi.json
```

## Contributing

To contribute to the OpenAPI generator:

1. Follow GoLaravel coding standards
2. Add tests for new features
3. Update documentation
4. Ensure backward compatibility

## License

The OpenAPI generator is part of the GoLaravel framework and follows the same license terms. 