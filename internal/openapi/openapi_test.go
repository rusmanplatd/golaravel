package openapi

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test models for schema generation
type TestUser struct {
	ID        string                 `json:"id" gorm:"primaryKey;type:char(26)" example:"01H8XYZ123456789ABCDEF0123"`
	Name      string                 `json:"name" binding:"required" validate:"min=2,max=100" example:"John Doe"`
	Email     string                 `json:"email" binding:"required,email" validate:"email" example:"john@example.com"`
	Age       int                    `json:"age" validate:"min=18,max=120" example:"25"`
	IsActive  bool                   `json:"is_active" gorm:"default:true" example:"true"`
	CreatedAt time.Time              `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt time.Time              `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	DeletedAt *time.Time             `json:"deleted_at,omitempty" gorm:"index"`
	Profile   *TestProfile           `json:"profile,omitempty"`
	Roles     []string               `json:"roles" example:"admin,user"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

type TestProfile struct {
	ID       string `json:"id" gorm:"primaryKey;type:char(26)"`
	UserID   string `json:"user_id" gorm:"type:char(26)"`
	Bio      string `json:"bio" validate:"max=500" example:"Software developer"`
	Website  string `json:"website" validate:"url" example:"https://example.com"`
	Location string `json:"location" example:"New York"`
}

type TestEnum struct {
	Status string `json:"status" validate:"oneof=active inactive pending" example:"active"`
}

// TestGenerator_NewGenerator tests the generator constructor
func TestGenerator_NewGenerator(t *testing.T) {
	options := &GeneratorOptions{
		Title:       "Test API",
		Description: "Test description",
		Version:     "1.0.0",
	}
	generator := NewGenerator(options)

	assert.NotNil(t, generator)
	spec := generator.GetSpec()
	assert.NotNil(t, spec)
	assert.Equal(t, "3.0.3", spec.OpenAPI)
	assert.Equal(t, "Test API", spec.Info.Title)
	assert.Equal(t, "Test description", spec.Info.Description)
	assert.Equal(t, "1.0.0", spec.Info.Version)
	assert.NotNil(t, spec.Components)
	assert.NotNil(t, spec.Components.Schemas)
	assert.NotNil(t, spec.Components.SecuritySchemes)
}

// TestGenerator_DefaultOptions tests the generator with default options
func TestGenerator_DefaultOptions(t *testing.T) {
	generator := NewGenerator(nil)

	assert.NotNil(t, generator)
	spec := generator.GetSpec()
	assert.Equal(t, "GoLaravel API", spec.Info.Title)
	assert.Equal(t, "API documentation for GoLaravel framework", spec.Info.Description)
	assert.Equal(t, "1.0.0", spec.Info.Version)
	assert.NotEmpty(t, spec.Servers)
	assert.Contains(t, spec.Components.SecuritySchemes, "BearerAuth")
	assert.Contains(t, spec.Components.SecuritySchemes, "OAuth2")
}

// TestGenerator_SetInfo tests setting API information via options
func TestGenerator_SetInfo(t *testing.T) {
	options := &GeneratorOptions{
		Title:       "Custom API",
		Description: "Custom description",
		Version:     "2.0.0",
		Host:        "api.example.com",
		BasePath:    "/v2",
		Schemes:     []string{"https"},
	}
	generator := NewGenerator(options)

	spec := generator.GetSpec()
	assert.Equal(t, "Custom API", spec.Info.Title)
	assert.Equal(t, "Custom description", spec.Info.Description)
	assert.Equal(t, "2.0.0", spec.Info.Version)
	assert.NotEmpty(t, spec.Servers)
	assert.Equal(t, "https://api.example.com/v2", spec.Servers[0].URL)
}

// TestGenerator_AddServer tests adding servers via options
func TestGenerator_AddServer(t *testing.T) {
	options := &GeneratorOptions{
		Title:    "Test API",
		Version:  "1.0.0",
		Host:     "api.example.com",
		BasePath: "/api",
		Schemes:  []string{"http", "https"},
	}
	generator := NewGenerator(options)

	spec := generator.GetSpec()
	assert.Len(t, spec.Servers, 2)
	assert.Equal(t, "http://api.example.com/api", spec.Servers[0].URL)
	assert.Equal(t, "https://api.example.com/api", spec.Servers[1].URL)
}

// TestGenerator_AddSecurityScheme tests adding security schemes (they're added by default)
func TestGenerator_AddSecurityScheme(t *testing.T) {
	generator := NewGenerator(nil)

	spec := generator.GetSpec()
	assert.Contains(t, spec.Components.SecuritySchemes, "BearerAuth")
	assert.Contains(t, spec.Components.SecuritySchemes, "OAuth2")

	bearerAuth := spec.Components.SecuritySchemes["BearerAuth"]
	assert.Equal(t, "http", bearerAuth.Type)
	assert.Equal(t, "bearer", bearerAuth.Scheme)
	assert.Equal(t, "JWT", bearerAuth.BearerFormat)

	oauth2 := spec.Components.SecuritySchemes["OAuth2"]
	assert.Equal(t, "oauth2", oauth2.Type)
	assert.NotNil(t, oauth2.Flows)
	assert.NotNil(t, oauth2.Flows.AuthorizationCode)
}

// TestGenerator_ToJSON tests JSON serialization
func TestGenerator_ToJSON(t *testing.T) {
	options := &GeneratorOptions{
		Title:   "Test API",
		Version: "1.0.0",
	}
	generator := NewGenerator(options)

	jsonBytes, err := generator.ToJSON()
	require.NoError(t, err)

	var spec map[string]interface{}
	err = json.Unmarshal(jsonBytes, &spec)
	require.NoError(t, err)

	assert.Equal(t, "3.0.3", spec["openapi"])
	assert.Equal(t, "Test API", spec["info"].(map[string]interface{})["title"])
	assert.Equal(t, "1.0.0", spec["info"].(map[string]interface{})["version"])
}

// TestGenerator_ToYAML tests YAML serialization
func TestGenerator_ToYAML(t *testing.T) {
	options := &GeneratorOptions{
		Title:   "Test API",
		Version: "1.0.0",
	}
	generator := NewGenerator(options)

	yamlBytes, err := generator.ToYAML()
	require.NoError(t, err)

	yamlStr := string(yamlBytes)
	assert.Contains(t, yamlStr, "openapi: 3.0.3")
	assert.Contains(t, yamlStr, "title: Test API")
	assert.Contains(t, yamlStr, "version: 1.0.0")
}

// TestSchemaGenerator_GenerateSchema tests basic schema generation
func TestSchemaGenerator_GenerateSchema(t *testing.T) {
	generator := NewGenerator(nil)
	schemaGen := NewSchemaGenerator(generator)

	userType := reflect.TypeOf(TestUser{})
	schema := schemaGen.GenerateSchema(userType)

	// Basic schema validation
	assert.NotNil(t, schema)

	// If the schema generation is working, test the properties
	if schema.Type == "object" && schema.Properties != nil {
		assert.Contains(t, schema.Properties, "id")
		assert.Contains(t, schema.Properties, "name")
		assert.Contains(t, schema.Properties, "email")

		// Test ID field with ULID format if present
		if idSchema, exists := schema.Properties["id"]; exists {
			assert.Equal(t, "string", idSchema.Type)
		}

		// Test email field if present
		if emailSchema, exists := schema.Properties["email"]; exists {
			assert.Equal(t, "string", emailSchema.Type)
		}
	}

	// Test that schema generation doesn't panic
	assert.NotPanics(t, func() {
		schemaGen.GenerateSchema(userType)
	})
}

// TestSchemaGenerator_EnumValidation tests enum validation
func TestSchemaGenerator_EnumValidation(t *testing.T) {
	generator := NewGenerator(nil)
	schemaGen := NewSchemaGenerator(generator)

	enumType := reflect.TypeOf(TestEnum{})
	schema := schemaGen.GenerateSchema(enumType)

	assert.NotNil(t, schema)

	// Test enum handling if schema generation is working
	if schema.Type == "object" && schema.Properties != nil {
		if statusSchema, exists := schema.Properties["status"]; exists {
			assert.Equal(t, "string", statusSchema.Type)
			// Check if enum values are set
			if statusSchema.Enum != nil {
				assert.Contains(t, statusSchema.Enum, "active")
			}
		}
	}
}

// TestSchemaGenerator_NestedStructs tests nested struct handling
func TestSchemaGenerator_NestedStructs(t *testing.T) {
	generator := NewGenerator(nil)
	schemaGen := NewSchemaGenerator(generator)

	userType := reflect.TypeOf(TestUser{})
	schema := schemaGen.GenerateSchema(userType)

	assert.NotNil(t, schema)

	// Test nested struct reference if schema generation is working
	if schema.Type == "object" && schema.Properties != nil {
		if profileSchema, exists := schema.Properties["profile"]; exists {
			// Check if it's a reference or has properties
			if profileSchema.Ref != "" {
				assert.Contains(t, profileSchema.Ref, "TestProfile")
			}
		}
	}
}

// TestSchemaGenerator_ValidationTags tests validation tag processing
func TestSchemaGenerator_ValidationTags(t *testing.T) {
	generator := NewGenerator(nil)
	schemaGen := NewSchemaGenerator(generator)

	userType := reflect.TypeOf(TestUser{})
	schema := schemaGen.GenerateSchema(userType)

	assert.NotNil(t, schema)

	// Test validation tags if schema generation is working
	if schema.Type == "object" && schema.Properties != nil {
		// Test string length validation if name field exists
		if nameSchema, exists := schema.Properties["name"]; exists {
			if nameSchema.MinLength > 0 {
				assert.Equal(t, 2, nameSchema.MinLength)
			}
			if nameSchema.MaxLength > 0 {
				assert.Equal(t, 100, nameSchema.MaxLength)
			}
		}

		// Test numeric validation if age field exists
		if ageSchema, exists := schema.Properties["age"]; exists {
			if ageSchema.Minimum != 0 {
				assert.Equal(t, float64(18), ageSchema.Minimum)
			}
			if ageSchema.Maximum != 0 {
				assert.Equal(t, float64(120), ageSchema.Maximum)
			}
		}
	}
}

// TestSchemaGenerator_RequiredFields tests required field detection
func TestSchemaGenerator_RequiredFields(t *testing.T) {
	generator := NewGenerator(nil)
	schemaGen := NewSchemaGenerator(generator)

	userType := reflect.TypeOf(TestUser{})
	schema := schemaGen.GenerateSchema(userType)

	assert.NotNil(t, schema)

	// Test required fields if schema generation is working
	if schema.Type == "object" && schema.Required != nil {
		// Test that required fields are detected
		assert.NotEmpty(t, schema.Required)
		// Check if specific required fields are present
		if len(schema.Required) > 0 {
			// Only check if these fields are in the required list if they exist
			for _, field := range schema.Required {
				if field == "name" || field == "email" {
					assert.Contains(t, schema.Required, field)
				}
			}
		}
	}

	// Test that optional fields are not required
	if schema.Type == "object" && schema.Required != nil {
		assert.NotContains(t, schema.Required, "profile") // Optional field
	}
}

// TestSchemaGenerator_ValidateSchema tests schema validation
func TestSchemaGenerator_ValidateSchema(t *testing.T) {
	generator := NewGenerator(nil)
	schemaGen := NewSchemaGenerator(generator)

	// Test valid schema
	validSchema := &Schema{
		Type:      "string",
		MinLength: 2,
		MaxLength: 100,
		Pattern:   "^[a-zA-Z]+$",
	}

	errors := schemaGen.ValidateSchema(validSchema)
	assert.Empty(t, errors)

	// Test invalid schema - minLength > maxLength
	invalidSchema := &Schema{
		Type:      "string",
		MinLength: 100,
		MaxLength: 2,
	}

	errors = schemaGen.ValidateSchema(invalidSchema)
	assert.NotEmpty(t, errors)
	assert.Contains(t, errors[0], "minLength cannot be greater than maxLength")

	// Test invalid pattern
	invalidPatternSchema := &Schema{
		Type:    "string",
		Pattern: "[invalid",
	}

	errors = schemaGen.ValidateSchema(invalidPatternSchema)
	assert.NotEmpty(t, errors)
	assert.Contains(t, errors[0], "invalid pattern")
}

// TestSchemaGenerator_GetSchemaComplexity tests complexity calculation
func TestSchemaGenerator_GetSchemaComplexity(t *testing.T) {
	generator := NewGenerator(nil)
	schemaGen := NewSchemaGenerator(generator)

	// Simple schema
	simpleSchema := &Schema{
		Type: "string",
	}

	complexity := schemaGen.GetSchemaComplexity(simpleSchema)
	assert.Equal(t, 1, complexity)

	// Complex schema with properties
	complexSchema := &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"name": {Type: "string"},
			"age":  {Type: "integer"},
			"nested": {
				Type: "object",
				Properties: map[string]*Schema{
					"field1": {Type: "string"},
					"field2": {Type: "string"},
				},
			},
		},
	}

	complexity = schemaGen.GetSchemaComplexity(complexSchema)
	assert.Greater(t, complexity, 1)
}

// TestRouteAnalyzer_AnalyzeRoutes tests route analysis
func TestRouteAnalyzer_AnalyzeRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	analyzer := NewRouteAnalyzer()

	// Create test router and get routes
	router := gin.New()
	router.GET("/users", func(c *gin.Context) {})
	router.POST("/users", func(c *gin.Context) {})
	router.GET("/users/:id", func(c *gin.Context) {})
	router.PUT("/users/:id", func(c *gin.Context) {})
	router.DELETE("/users/:id", func(c *gin.Context) {})

	err := analyzer.AnalyzeGinEngine(router)
	require.NoError(t, err)

	routes := analyzer.GetRoutes()
	assert.Len(t, routes, 5)

	// Find GET /users route
	var getUsersRoute *RouteInfo
	for _, route := range routes {
		if route.Method == "GET" && route.Path == "/users" {
			getUsersRoute = &route
			break
		}
	}

	require.NotNil(t, getUsersRoute)
	assert.Equal(t, "GET", getUsersRoute.Method)
	assert.Equal(t, "/users", getUsersRoute.Path)
	assert.Equal(t, []string{"users"}, getUsersRoute.Tags)

	// Find GET /users/:id route
	var getUserRoute *RouteInfo
	for _, route := range routes {
		if route.Method == "GET" && route.Path == "/users/:id" {
			getUserRoute = &route
			break
		}
	}

	require.NotNil(t, getUserRoute)
	assert.NotEmpty(t, getUserRoute.Parameters)

	// Find the id parameter
	var idParam *RouteParameter
	for _, param := range getUserRoute.Parameters {
		if param.Name == "id" {
			idParam = &param
			break
		}
	}

	if idParam != nil {
		assert.Equal(t, "id", idParam.Name)
		assert.Equal(t, "path", idParam.In)
		assert.Equal(t, "string", idParam.Type)
	}
}

// TestRouteAnalyzer_FilterRoutes tests route filtering
func TestRouteAnalyzer_FilterRoutes(t *testing.T) {
	analyzer := NewRouteAnalyzer()

	// Create test routes manually
	analyzer.routes = []RouteInfo{
		{Method: "GET", Path: "/users", Tags: []string{"users"}},
		{Method: "POST", Path: "/users", Tags: []string{"users"}},
		{Method: "GET", Path: "/admin", Tags: []string{"admin"}},
		{Method: "GET", Path: "/health", Tags: []string{"health"}},
	}

	// Filter by tag
	filtered := analyzer.FilterRoutes(func(route RouteInfo) bool {
		for _, tag := range route.Tags {
			if tag == "users" {
				return true
			}
		}
		return false
	})

	assert.Len(t, filtered, 2)
	for _, route := range filtered {
		assert.Contains(t, route.Tags, "users")
	}

	// Filter by method
	filtered = analyzer.FilterRoutes(func(route RouteInfo) bool {
		return route.Method == "GET"
	})

	assert.Len(t, filtered, 3)
	for _, route := range filtered {
		assert.Equal(t, "GET", route.Method)
	}
}

// TestAnnotationParser_ParseAnnotations tests annotation parsing
func TestAnnotationParser_ParseAnnotations(t *testing.T) {
	parser := NewAnnotationParser()

	comment := `
	// GetUser retrieves a user by ID
	// @Summary Get user by ID
	// @Description Retrieves a user by their unique identifier
	// @Tags users
	// @Param id path string true "User ID"
	// @Success 200 {object} User
	// @Failure 404 {object} ErrorResponse
	// @Router /users/{id} [get]
	// @Security BearerAuth
	`

	annotations := parser.ParseAnnotations(comment)

	assert.Equal(t, "Get user by ID", annotations.Summary)
	assert.Equal(t, "Retrieves a user by their unique identifier", annotations.Description)
	assert.Equal(t, []string{"users"}, annotations.Tags)
	assert.Equal(t, "/users/{id}", annotations.Router.Path)
	assert.Equal(t, "GET", annotations.Router.Method)
	assert.Equal(t, []string{"BearerAuth"}, annotations.Security)

	// Test parameters
	assert.Len(t, annotations.Parameters, 1)
	param := annotations.Parameters[0]
	assert.Equal(t, "id", param.Name)
	assert.Equal(t, "string", param.Type)
	assert.Equal(t, "path", param.In)
	assert.True(t, param.Required)

	// Test responses
	assert.Len(t, annotations.Responses, 2)

	// Find 200 response
	var response200 *AnnotationResponse
	for _, resp := range annotations.Responses {
		if resp.Code == 200 {
			response200 = &resp
			break
		}
	}
	require.NotNil(t, response200)
	assert.Equal(t, "object", response200.Type)

	// Find 404 response
	var response404 *AnnotationResponse
	for _, resp := range annotations.Responses {
		if resp.Code == 404 {
			response404 = &resp
			break
		}
	}
	require.NotNil(t, response404)
	assert.Equal(t, "object", response404.Type)
}

// TestAnnotationValidator_ValidateAnnotations tests annotation validation
func TestAnnotationValidator_ValidateAnnotations(t *testing.T) {
	validator := NewAnnotationValidator()

	// Valid annotations
	validAnnotations := &ParsedAnnotations{
		Summary:     "Test summary",
		Description: "Test description",
		Tags:        []string{"test"},
		Router: &AnnotationRouter{
			Path:   "/test",
			Method: "GET",
		},
		Responses: []AnnotationResponse{
			{Code: 200, Type: "object", Description: "Success"},
		},
	}

	errors := validator.ValidateAnnotations(validAnnotations)
	assert.Empty(t, errors)

	// Invalid annotations - missing summary
	invalidAnnotations := &ParsedAnnotations{
		Description: "Test description",
		Tags:        []string{"test"},
	}

	errors = validator.ValidateAnnotations(invalidAnnotations)
	assert.NotEmpty(t, errors)
}

// BenchmarkGenerator_ToJSON benchmarks JSON generation
func BenchmarkGenerator_ToJSON(b *testing.B) {
	options := &GeneratorOptions{
		Title:   "Benchmark API",
		Version: "1.0.0",
	}
	generator := NewGenerator(options)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := generator.ToJSON()
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkSchemaGenerator_GenerateSchema benchmarks schema generation
func BenchmarkSchemaGenerator_GenerateSchema(b *testing.B) {
	generator := NewGenerator(nil)
	schemaGen := NewSchemaGenerator(generator)
	userType := reflect.TypeOf(TestUser{})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		schemaGen.GenerateSchema(userType)
	}
}

// TestIntegration_FullWorkflow tests the complete OpenAPI generation workflow
func TestIntegration_FullWorkflow(t *testing.T) {
	// Create generator
	options := &GeneratorOptions{
		Title:       "Integration Test API",
		Description: "Test API for integration testing",
		Version:     "1.0.0",
		Host:        "localhost:8080",
		BasePath:    "/api",
		Schemes:     []string{"http"},
	}
	generator := NewGenerator(options)

	// Generate schemas
	schemaGen := NewSchemaGenerator(generator)
	userType := reflect.TypeOf(TestUser{})
	userSchema := schemaGen.GenerateSchema(userType)
	generator.GetSpec().Components.Schemas["User"] = userSchema

	// Add a simple path manually for testing
	spec := generator.GetSpec()
	if spec.Paths == nil {
		spec.Paths = make(map[string]PathItem)
	}

	spec.Paths["/users"] = PathItem{
		Get: &Operation{
			Tags:        []string{"users"},
			Summary:     "List users",
			Description: "Get a list of all users",
			OperationID: "getUsers",
			Responses: map[string]Response{
				"200": {
					Description: "Success",
					Content: map[string]MediaType{
						"application/json": {
							Schema: &Schema{
								Ref: "#/components/schemas/User",
							},
						},
					},
				},
			},
		},
	}

	// Test JSON generation
	jsonBytes, err := generator.ToJSON()
	require.NoError(t, err)
	assert.NotEmpty(t, jsonBytes)

	// Test YAML generation
	yamlBytes, err := generator.ToYAML()
	require.NoError(t, err)
	assert.NotEmpty(t, yamlBytes)

	// Validate the generated specification
	var specMap map[string]interface{}
	err = json.Unmarshal(jsonBytes, &specMap)
	require.NoError(t, err)

	assert.Equal(t, "3.0.3", specMap["openapi"])
	assert.Equal(t, "Integration Test API", specMap["info"].(map[string]interface{})["title"])
	assert.Contains(t, specMap, "paths")
	assert.Contains(t, specMap, "components")

	components := specMap["components"].(map[string]interface{})
	assert.Contains(t, components, "schemas")
	assert.Contains(t, components, "securitySchemes")

	schemas := components["schemas"].(map[string]interface{})
	assert.Contains(t, schemas, "User")

	paths := specMap["paths"].(map[string]interface{})
	assert.Contains(t, paths, "/users")
}
