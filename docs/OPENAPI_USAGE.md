# OpenAPI Usage Guide

This guide provides comprehensive examples and best practices for using the OpenAPI feature in GoLaravel applications.

## Table of Contents

1. [Quick Start](#quick-start)
2. [Real-World Integration](#real-world-integration)
3. [Controller Annotations](#controller-annotations)
4. [Model Integration](#model-integration)
5. [Security Configuration](#security-configuration)
6. [API Versioning](#api-versioning)
7. [Testing with OpenAPI](#testing-with-openapi)
8. [Production Deployment](#production-deployment)
9. [Troubleshooting](#troubleshooting)

## Quick Start

### Basic Setup

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/rusman-plat-d/golaravel/internal/openapi"
)

func main() {
    router := gin.Default()
    
    // Register your API routes
    api := router.Group("/api/v1")
    api.GET("/users", getUsersHandler)
    api.POST("/users", createUserHandler)
    
    // Setup OpenAPI documentation
    options := &openapi.GeneratorOptions{
        Title:       "My API",
        Description: "API for my application",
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
    
    router.Run(":8080")
}
```

### CLI Usage

```bash
# Generate documentation
go run main.go openapi generate --output=docs/openapi.json

# Serve interactive documentation
go run main.go openapi serve-docs --port=8081

# Validate specification
go run main.go openapi validate docs/openapi.json --strict
```

## Real-World Integration

### Complete GoLaravel Application

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/rusman-plat-d/golaravel/app/controllers/api"
    "github.com/rusman-plat-d/golaravel/internal/framework"
    "github.com/rusman-plat-d/golaravel/internal/openapi"
)

func main() {
    // Initialize GoLaravel application
    app, err := framework.NewApplication()
    if err != nil {
        log.Fatal("Failed to initialize application:", err)
    }
    
    if err := app.Boot(); err != nil {
        log.Fatal("Failed to boot application:", err)
    }
    
    // Create router
    router := gin.Default()
    
    // Register application routes
    setupApplicationRoutes(router, app)
    
    // Setup OpenAPI documentation
    setupOpenAPIDocumentation(router, app)
    
    router.Run(":8080")
}

func setupApplicationRoutes(router *gin.Engine, app *framework.Application) {
    // Get controllers from container
    userController := app.Make("controller.user").(*api.UserController)
    authController := app.Make("controller.auth").(*api.AuthController)
    roleController := app.Make("controller.role").(*api.RoleController)
    
    v1 := router.Group("/api/v1")
    
    // Authentication routes
    auth := v1.Group("/auth")
    {
        auth.POST("/login", authController.Login)
        auth.POST("/register", authController.Register)
        auth.POST("/logout", authController.Logout)
        auth.POST("/refresh", authController.RefreshToken)
    }
    
    // Protected routes
    protected := v1.Group("/")
    protected.Use(app.Make("middleware.auth").(gin.HandlerFunc))
    {
        // User routes
        users := protected.Group("/users")
        {
            users.GET("", userController.Index)
            users.POST("", userController.Store)
            users.GET("/:id", userController.Show)
            users.PUT("/:id", userController.Update)
            users.DELETE("/:id", userController.Destroy)
        }
        
        // Role routes
        roles := protected.Group("/roles")
        {
            roles.GET("", roleController.Index)
            roles.POST("", roleController.Store)
            roles.GET("/:id", roleController.Show)
            roles.PUT("/:id", roleController.Update)
            roles.DELETE("/:id", roleController.Destroy)
        }
    }
}

func setupOpenAPIDocumentation(router *gin.Engine, app *framework.Application) {
    config := app.Config()
    
    options := &openapi.GeneratorOptions{
        Title:       config.GetString("app.name", "GoLaravel API"),
        Description: "Complete API with authentication, RBAC, and business logic",
        Version:     config.GetString("app.version", "1.0.0"),
        BasePath:    "/api/v1",
        Host:        config.GetString("app.url", "localhost:8080"),
        Schemes:     []string{"http", "https"},
        Tags:        getAPITags(),
        Security:    getSecurityRequirements(),
    }
    
    builder := openapi.NewDocumentationBuilder(options)
    builder.BuildFromGinEngine(router)
    
    // Add custom schemas
    addCustomSchemas(builder, app)
    
    // Configure middleware
    middlewareConfig := &openapi.MiddlewareConfig{
        BasePath:            "/docs",
        EnableAuth:          config.GetBool("docs.auth", false),
        AuthUsers:           config.GetStringMapString("docs.users"),
        EnableCORS:          true,
        CORSOrigins:         config.GetStringSlice("docs.cors_origins"),
        EnableRateLimit:     true,
        RateLimitRequests:   config.GetInt("docs.rate_limit", 100),
        EnableSecurity:      true,
        EnableAPIVersioning: config.GetBool("api.versioning", false),
        APIVersions:         config.GetStringSlice("api.versions"),
    }
    
    middleware := builder.GetMiddlewareWithConfig(middlewareConfig)
    middleware.RegisterRoutes(router)
}
```

## Controller Annotations

### Using Comments for Documentation

```go
package controllers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/rusman-plat-d/golaravel/app/models"
)

type UserController struct {
    userService UserServiceInterface
}

// GetUsers retrieves a paginated list of users
// @Summary List users
// @Description Get a paginated list of users with optional filtering and sorting
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1) minimum(1)
// @Param limit query int false "Items per page" default(15) minimum(1) maximum(100)
// @Param search query string false "Search term for name or email"
// @Param sort query string false "Sort field and direction" default("created_at:desc")
// @Param status query string false "Filter by user status" Enums(active, inactive, pending)
// @Success 200 {object} PaginatedUsersResponse "List of users"
// @Failure 400 {object} ErrorResponse "Invalid parameters"
// @Failure 401 {object} ErrorResponse "Authentication required"
// @Failure 403 {object} ErrorResponse "Insufficient permissions"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Security BearerAuth
// @Security OAuth2[user:read]
// @Router /api/v1/users [get]
func (c *UserController) GetUsers(ctx *gin.Context) {
    // Implementation
}

// CreateUser creates a new user account
// @Summary Create user
// @Description Create a new user account with role assignment
// @Tags users
// @Accept json
// @Produce json
// @Param user body CreateUserRequest true "User creation data"
// @Success 201 {object} UserResponse "User created successfully"
// @Failure 400 {object} ErrorResponse "Invalid request data"
// @Failure 422 {object} ValidationErrorResponse "Validation errors"
// @Failure 401 {object} ErrorResponse "Authentication required"
// @Failure 403 {object} ErrorResponse "Insufficient permissions"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Security BearerAuth
// @Security OAuth2[user:write]
// @Router /api/v1/users [post]
func (c *UserController) CreateUser(ctx *gin.Context) {
    // Implementation
}

// GetUser retrieves a specific user by ID
// @Summary Get user
// @Description Get detailed information about a specific user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID (ULID format)" format(ulid)
// @Success 200 {object} UserResponse "User details"
// @Failure 400 {object} ErrorResponse "Invalid user ID"
// @Failure 401 {object} ErrorResponse "Authentication required"
// @Failure 403 {object} ErrorResponse "Insufficient permissions"
// @Failure 404 {object} ErrorResponse "User not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Security BearerAuth
// @Security OAuth2[user:read]
// @Router /api/v1/users/{id} [get]
func (c *UserController) GetUser(ctx *gin.Context) {
    // Implementation
}
```

### Request/Response Models

```go
// CreateUserRequest represents the request body for creating a user
type CreateUserRequest struct {
    Name     string   `json:"name" binding:"required,min=2,max=100" example:"John Doe"`
    Email    string   `json:"email" binding:"required,email" example:"john@example.com"`
    Password string   `json:"password" binding:"required,min=8" example:"SecurePass123!"`
    RoleIDs  []string `json:"role_ids" binding:"required" example:"01ARZ3NDEKTSV4RRFFQ69G5FAV"`
    TenantID string   `json:"tenant_id,omitempty" example:"01ARZ3NDEKTSV4RRFFQ69G5FAV"`
}

// UserResponse represents a user in API responses
type UserResponse struct {
    ID          string    `json:"id" example:"01ARZ3NDEKTSV4RRFFQ69G5FAV"`
    Name        string    `json:"name" example:"John Doe"`
    Email       string    `json:"email" example:"john@example.com"`
    Status      string    `json:"status" example:"active"`
    Roles       []Role    `json:"roles"`
    TenantID    string    `json:"tenant_id,omitempty" example:"01ARZ3NDEKTSV4RRFFQ69G5FAV"`
    CreatedAt   time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
    UpdatedAt   time.Time `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// PaginatedUsersResponse represents a paginated list of users
type PaginatedUsersResponse struct {
    Data       []UserResponse `json:"data"`
    Pagination Pagination     `json:"pagination"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
    Error   string      `json:"error" example:"Invalid request"`
    Message string      `json:"message" example:"The provided data is invalid"`
    Code    string      `json:"code,omitempty" example:"INVALID_REQUEST"`
    Details interface{} `json:"details,omitempty"`
}

// ValidationErrorResponse represents validation errors
type ValidationErrorResponse struct {
    Error   string                    `json:"error" example:"Validation failed"`
    Message string                    `json:"message" example:"The given data was invalid"`
    Errors  map[string][]string       `json:"errors"`
}
```

## Model Integration

### Automatic Schema Generation

```go
package models

import (
    "time"
    "github.com/rusman-plat-d/golaravel/internal/models"
)

// User represents a user in the system
type User struct {
    models.BaseModel
    
    // Basic information
    Name     string `json:"name" gorm:"not null" validate:"required,min=2,max=100" example:"John Doe"`
    Email    string `json:"email" gorm:"unique;not null" validate:"required,email" example:"john@example.com"`
    Password string `json:"-" gorm:"not null" validate:"required,min=8"`
    
    // Status and verification
    Status           string     `json:"status" gorm:"default:'pending'" validate:"oneof=active inactive pending" example:"active"`
    EmailVerifiedAt  *time.Time `json:"email_verified_at,omitempty"`
    LastLoginAt      *time.Time `json:"last_login_at,omitempty"`
    
    // Multi-tenancy
    TenantID string `json:"tenant_id,omitempty" gorm:"type:char(26);index" example:"01ARZ3NDEKTSV4RRFFQ69G5FAV"`
    
    // Relationships
    Roles        []Role        `json:"roles,omitempty" gorm:"many2many:user_roles;"`
    Permissions  []Permission  `json:"permissions,omitempty" gorm:"many2many:user_permissions;"`
    Tenant       *Tenant       `json:"tenant,omitempty" gorm:"foreignKey:TenantID"`
    
    // Timestamps (from BaseModel)
    // ID        string     `json:"id" gorm:"primaryKey;type:char(26)"`
    // CreatedAt time.Time  `json:"created_at"`
    // CreatedBy string     `json:"created_by" gorm:"type:char(26)"`
    // UpdatedAt time.Time  `json:"updated_at"`
    // UpdatedBy string     `json:"updated_by" gorm:"type:char(26)"`
    // DeletedAt *time.Time `json:"deleted_at,omitempty" gorm:"index"`
    // DeletedBy *string    `json:"deleted_by,omitempty" gorm:"type:char(26)"`
}

// Role represents a role in the RBAC system
type Role struct {
    models.BaseModel
    
    Name        string `json:"name" gorm:"unique;not null" validate:"required,min=2,max=50" example:"admin"`
    DisplayName string `json:"display_name" gorm:"not null" validate:"required,min=2,max=100" example:"Administrator"`
    Description string `json:"description,omitempty" validate:"max=500" example:"Full system access"`
    GuardName   string `json:"guard_name" gorm:"not null;default:'web'" example:"web"`
    
    // Hierarchy
    ParentID string `json:"parent_id,omitempty" gorm:"type:char(26);index" example:"01ARZ3NDEKTSV4RRFFQ69G5FAV"`
    Level    int    `json:"level" gorm:"default:0" example:"1"`
    
    // Multi-tenancy
    TenantID string `json:"tenant_id,omitempty" gorm:"type:char(26);index" example:"01ARZ3NDEKTSV4RRFFQ69G5FAV"`
    
    // Relationships
    Permissions []Permission `json:"permissions,omitempty" gorm:"many2many:role_permissions;"`
    Users       []User       `json:"users,omitempty" gorm:"many2many:user_roles;"`
    Parent      *Role        `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
    Children    []Role       `json:"children,omitempty" gorm:"foreignKey:ParentID"`
}

// Permission represents a permission in the RBAC system
type Permission struct {
    models.BaseModel
    
    Name        string `json:"name" gorm:"unique;not null" validate:"required,min=2,max=50" example:"user.create"`
    DisplayName string `json:"display_name" gorm:"not null" validate:"required,min=2,max=100" example:"Create Users"`
    Description string `json:"description,omitempty" validate:"max=500" example:"Ability to create new users"`
    GuardName   string `json:"guard_name" gorm:"not null;default:'web'" example:"web"`
    
    // Categorization
    Category string `json:"category,omitempty" validate:"max=50" example:"user_management"`
    Resource string `json:"resource,omitempty" validate:"max=50" example:"user"`
    Action   string `json:"action,omitempty" validate:"max=50" example:"create"`
    
    // Relationships
    Roles []Role `json:"roles,omitempty" gorm:"many2many:role_permissions;"`
    Users []User `json:"users,omitempty" gorm:"many2many:user_permissions;"`
}
```

### Custom Schema Registration

```go
func addCustomSchemas(builder *openapi.DocumentationBuilder, app *framework.Application) {
    generator := builder.GetGenerator()
    
    // Register model schemas automatically
    userType := reflect.TypeOf(models.User{})
    generator.AddSchema("User", generator.GenerateSchemaFromType(userType, "User"))
    
    roleType := reflect.TypeOf(models.Role{})
    generator.AddSchema("Role", generator.GenerateSchemaFromType(roleType, "Role"))
    
    // Add custom request/response schemas
    generator.AddSchema("CreateUserRequest", &openapi.Schema{
        Type: "object",
        Properties: map[string]*openapi.Schema{
            "name": {
                Type:        "string",
                MinLength:   2,
                MaxLength:   100,
                Description: "Full name of the user",
                Example:     "John Doe",
            },
            "email": {
                Type:        "string",
                Format:      "email",
                Description: "Email address (must be unique)",
                Example:     "john@example.com",
            },
            "password": {
                Type:        "string",
                MinLength:   8,
                Description: "Password (minimum 8 characters)",
                Example:     "SecurePass123!",
            },
            "role_ids": {
                Type: "array",
                Items: &openapi.Schema{
                    Type:      "string",
                    MinLength: 26,
                    MaxLength: 26,
                    Pattern:   "^[0-9A-HJKMNP-TV-Z]{26}$",
                },
                Description: "Array of role IDs to assign to the user",
                Example:     []string{"01ARZ3NDEKTSV4RRFFQ69G5FAV"},
            },
        },
        Required: []string{"name", "email", "password", "role_ids"},
    })
    
    // Add pagination schema
    generator.AddSchema("Pagination", &openapi.Schema{
        Type: "object",
        Properties: map[string]*openapi.Schema{
            "current_page": {Type: "integer", Example: 1},
            "per_page":     {Type: "integer", Example: 15},
            "total":        {Type: "integer", Example: 100},
            "last_page":    {Type: "integer", Example: 7},
            "from":         {Type: "integer", Example: 1},
            "to":           {Type: "integer", Example: 15},
        },
    })
}
```

## Security Configuration

### OAuth2 Setup

```go
func setupOAuth2Security(builder *openapi.DocumentationBuilder) {
    builder.AddSecurityScheme("OAuth2", openapi.SecurityScheme{
        Type:        "oauth2",
        Description: "OAuth2 authentication with PKCE support",
        Flows: &openapi.OAuthFlows{
            AuthorizationCode: &openapi.OAuthFlow{
                AuthorizationURL: "/oauth/authorize",
                TokenURL:         "/oauth/token",
                RefreshURL:       "/oauth/refresh",
                Scopes: map[string]string{
                    // User management
                    "user:read":   "Read user information",
                    "user:write":  "Create and update users",
                    "user:delete": "Delete users",
                    
                    // Role management
                    "role:read":   "Read roles and permissions",
                    "role:write":  "Create and update roles",
                    "role:delete": "Delete roles",
                    
                    // Admin access
                    "admin": "Full administrative access",
                    
                    // Tenant management
                    "tenant:read":  "Read tenant information",
                    "tenant:write": "Manage tenant settings",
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
    
    // Set global security
    builder.SetGlobalSecurity([]openapi.SecurityRequirement{
        {"BearerAuth": []string{}},
        {"OAuth2": []string{"user:read"}},
    })
}
```

### API Key Authentication

```go
func setupAPIKeyAuth(builder *openapi.DocumentationBuilder) {
    builder.AddSecurityScheme("ApiKeyAuth", openapi.SecurityScheme{
        Type:        "apiKey",
        In:          "header",
        Name:        "X-API-Key",
        Description: "API key for server-to-server authentication",
    })
    
    builder.AddSecurityScheme("ApiKeyQuery", openapi.SecurityScheme{
        Type:        "apiKey",
        In:          "query",
        Name:        "api_key",
        Description: "API key passed as query parameter",
    })
}
```

## API Versioning

### Version-Specific Routes

```go
func setupVersionedAPI(router *gin.Engine) {
    // API v1
    v1 := router.Group("/api/v1")
    {
        v1.GET("/users", getUsersV1)
        v1.POST("/users", createUserV1)
    }
    
    // API v2 with breaking changes
    v2 := router.Group("/api/v2")
    {
        v2.GET("/users", getUsersV2)
        v2.POST("/users", createUserV2)
    }
}

func setupVersionedDocumentation(router *gin.Engine) {
    // Documentation for each version
    versions := []string{"v1", "v2"}
    
    for _, version := range versions {
        options := &openapi.GeneratorOptions{
            Title:       fmt.Sprintf("GoLaravel API %s", strings.ToUpper(version)),
            Description: fmt.Sprintf("API documentation for version %s", version),
            Version:     version,
            BasePath:    fmt.Sprintf("/api/%s", version),
        }
        
        builder := openapi.NewDocumentationBuilder(options)
        builder.BuildFromGinEngine(router)
        
        config := &openapi.MiddlewareConfig{
            BasePath:            fmt.Sprintf("/docs/%s", version),
            EnableAPIVersioning: true,
            APIVersions:         []string{version},
            DefaultAPIVersion:   version,
        }
        
        middleware := builder.GetMiddlewareWithConfig(config)
        middleware.RegisterRoutes(router)
    }
}
```

## Testing with OpenAPI

### Specification Testing

```go
package tests

import (
    "encoding/json"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/rusman-plat-d/golaravel/internal/openapi"
)

func TestOpenAPISpecification(t *testing.T) {
    // Create test router
    router := setupTestRouter()
    
    // Generate OpenAPI spec
    options := &openapi.GeneratorOptions{
        Title:    "Test API",
        Version:  "1.0.0",
        BasePath: "/api/v1",
    }
    
    builder := openapi.NewDocumentationBuilder(options)
    err := builder.BuildFromGinEngine(router)
    assert.NoError(t, err)
    
    // Validate specification
    spec := builder.GetGenerator().GetSpec()
    assert.Equal(t, "3.0.3", spec.OpenAPI)
    assert.Equal(t, "Test API", spec.Info.Title)
    assert.NotEmpty(t, spec.Paths)
    
    // Test JSON generation
    jsonBytes, err := builder.GetGenerator().ToJSON()
    assert.NoError(t, err)
    assert.NotEmpty(t, jsonBytes)
    
    // Validate JSON structure
    var specMap map[string]interface{}
    err = json.Unmarshal(jsonBytes, &specMap)
    assert.NoError(t, err)
    assert.Contains(t, specMap, "openapi")
    assert.Contains(t, specMap, "info")
    assert.Contains(t, specMap, "paths")
}

func TestEndpointDocumentation(t *testing.T) {
    router := setupTestRouter()
    
    builder := openapi.NewDocumentationBuilder(&openapi.GeneratorOptions{})
    builder.BuildFromGinEngine(router)
    
    spec := builder.GetGenerator().GetSpec()
    
    // Test specific endpoint documentation
    userPath, exists := spec.Paths["/api/v1/users"]
    assert.True(t, exists)
    assert.NotNil(t, userPath.Get)
    assert.NotNil(t, userPath.Post)
    
    // Test GET operation
    getOp := userPath.Get
    assert.Contains(t, getOp.Tags, "users")
    assert.NotEmpty(t, getOp.Parameters)
    assert.Contains(t, getOp.Responses, "200")
    
    // Test POST operation
    postOp := userPath.Post
    assert.NotNil(t, postOp.RequestBody)
    assert.Contains(t, postOp.Responses, "201")
    assert.Contains(t, postOp.Responses, "400")
}
```

### Contract Testing

```go
func TestAPIContract(t *testing.T) {
    // Load OpenAPI specification
    specBytes, err := ioutil.ReadFile("docs/openapi.json")
    assert.NoError(t, err)
    
    var spec openapi.OpenAPISpec
    err = json.Unmarshal(specBytes, &spec)
    assert.NoError(t, err)
    
    // Test actual API against specification
    server := httptest.NewServer(setupTestRouter())
    defer server.Close()
    
    // Test user creation endpoint
    userPath := spec.Paths["/api/v1/users"]
    postOp := userPath.Post
    
    // Create test request based on schema
    requestBody := map[string]interface{}{
        "name":     "Test User",
        "email":    "test@example.com",
        "password": "TestPass123!",
        "role_ids": []string{"01ARZ3NDEKTSV4RRFFQ69G5FAV"},
    }
    
    // Send request
    resp, err := sendJSONRequest(server.URL+"/api/v1/users", "POST", requestBody)
    assert.NoError(t, err)
    
    // Validate response against schema
    assert.Equal(t, 201, resp.StatusCode)
    
    var responseBody map[string]interface{}
    err = json.NewDecoder(resp.Body).Decode(&responseBody)
    assert.NoError(t, err)
    
    // Validate response structure
    assert.Contains(t, responseBody, "data")
    assert.Contains(t, responseBody, "message")
}
```

## Production Deployment

### Environment Configuration

```yaml
# config/openapi.yaml
openapi:
  enabled: true
  title: "Production API"
  description: "Production API with comprehensive documentation"
  version: "1.0.0"
  host: "api.example.com"
  schemes: ["https"]
  
  # Documentation settings
  docs:
    enabled: true
    base_path: "/docs"
    auth: true
    users:
      admin: "secure-password-hash"
    rate_limit: 50
    cors_origins:
      - "https://admin.example.com"
      - "https://dashboard.example.com"
    
  # Security settings
  security:
    enabled: true
    csp_policy: "default-src 'self'; script-src 'self' 'unsafe-inline' cdn.jsdelivr.net"
    
  # Caching settings
  caching:
    enabled: true
    max_age: 7200  # 2 hours
    
  # API versioning
  versioning:
    enabled: true
    versions: ["v1", "v2"]
    default: "v1"
```

### Docker Configuration

```dockerfile
# Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/main .
COPY --from=builder /app/config ./config
COPY --from=builder /app/docs ./docs

EXPOSE 8080
CMD ["./main"]
```

### Kubernetes Deployment

```yaml
# k8s/openapi-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: golaravel-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: golaravel-api
  template:
    metadata:
      labels:
        app: golaravel-api
    spec:
      containers:
      - name: api
        image: golaravel-api:latest
        ports:
        - containerPort: 8080
        env:
        - name: APP_ENV
          value: "production"
        - name: DOCS_AUTH
          value: "true"
        - name: DOCS_RATE_LIMIT
          value: "50"
        volumeMounts:
        - name: config
          mountPath: /app/config
      volumes:
      - name: config
        configMap:
          name: golaravel-config

---
apiVersion: v1
kind: Service
metadata:
  name: golaravel-api-service
spec:
  selector:
    app: golaravel-api
  ports:
  - port: 80
    targetPort: 8080
  type: LoadBalancer

---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: golaravel-api-ingress
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  tls:
  - hosts:
    - api.example.com
    secretName: api-tls
  rules:
  - host: api.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: golaravel-api-service
            port:
              number: 80
```

## Troubleshooting

### Common Issues

#### 1. Missing Route Documentation

**Problem**: Routes not appearing in OpenAPI spec

**Solution**:
```go
// Ensure routes are registered before building documentation
router := gin.Default()
setupRoutes(router)  // Register routes first
builder.BuildFromGinEngine(router)  // Then build docs
```

#### 2. Schema Generation Errors

**Problem**: Models not generating proper schemas

**Solution**:
```go
// Use proper struct tags
type User struct {
    ID    string `json:"id" gorm:"primaryKey;type:char(26)" example:"01ARZ3NDEKTSV4RRFFQ69G5FAV"`
    Name  string `json:"name" binding:"required" example:"John Doe"`
    Email string `json:"email" binding:"required,email" example:"john@example.com"`
}
```

#### 3. CORS Issues

**Problem**: Documentation not accessible from frontend

**Solution**:
```go
config := &openapi.MiddlewareConfig{
    EnableCORS:  true,
    CORSOrigins: []string{"http://localhost:3000", "https://yourdomain.com"},
}
```

#### 4. Authentication Problems

**Problem**: Cannot access protected documentation

**Solution**:
```go
config := &openapi.MiddlewareConfig{
    EnableAuth: true,
    AuthUsers: map[string]string{
        "admin": "your-secure-password",
    },
}
```

### Debug Mode

Enable verbose logging for troubleshooting:

```bash
# Generate with verbose output
go run main.go openapi generate --verbose

# Validate with detailed errors
go run main.go openapi validate --strict --verbose

# Serve with debug logging
GIN_MODE=debug go run main.go openapi serve-docs
```

### Performance Optimization

```go
// Cache generated schemas
var schemaCache = make(map[string]*openapi.Schema)

func getCachedSchema(typeName string, generator func() *openapi.Schema) *openapi.Schema {
    if schema, exists := schemaCache[typeName]; exists {
        return schema
    }
    
    schema := generator()
    schemaCache[typeName] = schema
    return schema
}

// Use connection pooling for database operations
func setupDatabasePool() {
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(25)
    db.SetConnMaxLifetime(5 * time.Minute)
}
```

## Best Practices

1. **Documentation First**: Write OpenAPI specs before implementing endpoints
2. **Consistent Naming**: Use consistent naming conventions across all endpoints
3. **Comprehensive Examples**: Provide realistic examples for all request/response models
4. **Security Documentation**: Document all authentication and authorization requirements
5. **Error Handling**: Document all possible error responses with appropriate status codes
6. **Versioning Strategy**: Plan API versioning from the beginning
7. **Performance Monitoring**: Monitor documentation endpoint performance in production
8. **Regular Validation**: Validate OpenAPI specs in CI/CD pipelines
9. **User Feedback**: Collect feedback from API consumers to improve documentation
10. **Keep Updated**: Ensure documentation stays in sync with implementation changes 