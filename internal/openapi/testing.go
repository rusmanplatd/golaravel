package openapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFramework provides utilities for testing OpenAPI specifications
type TestFramework struct {
	spec      *OpenAPISpec
	generator *Generator
	server    *httptest.Server
	client    *http.Client
}

// NewTestFramework creates a new OpenAPI testing framework
func NewTestFramework(spec *OpenAPISpec) *TestFramework {
	return &TestFramework{
		spec:   spec,
		client: &http.Client{},
	}
}

// NewTestFrameworkFromGenerator creates a test framework from a generator
func NewTestFrameworkFromGenerator(generator *Generator) *TestFramework {
	return &TestFramework{
		spec:      generator.GetSpec(),
		generator: generator,
		client:    &http.Client{},
	}
}

// SetTestServer sets the test server for making requests
func (tf *TestFramework) SetTestServer(server *httptest.Server) {
	tf.server = server
}

// TestSpecificationValidity tests if the OpenAPI specification is valid
func (tf *TestFramework) TestSpecificationValidity(t *testing.T) {
	t.Run("OpenAPI Version", func(t *testing.T) {
		assert.Equal(t, "3.0.3", tf.spec.OpenAPI, "OpenAPI version should be 3.0.3")
	})

	t.Run("Required Info Fields", func(t *testing.T) {
		assert.NotEmpty(t, tf.spec.Info.Title, "API title is required")
		assert.NotEmpty(t, tf.spec.Info.Version, "API version is required")
	})

	t.Run("Paths Exist", func(t *testing.T) {
		assert.NotEmpty(t, tf.spec.Paths, "At least one path should be defined")
	})

	t.Run("Path Validation", func(t *testing.T) {
		for path, pathItem := range tf.spec.Paths {
			assert.True(t, strings.HasPrefix(path, "/"), "Path '%s' should start with '/'", path)

			// Check that at least one operation exists
			operations := []*Operation{
				pathItem.Get, pathItem.Post, pathItem.Put, pathItem.Delete,
				pathItem.Options, pathItem.Head, pathItem.Patch, pathItem.Trace,
			}

			hasOperation := false
			for _, op := range operations {
				if op != nil {
					hasOperation = true
					break
				}
			}
			assert.True(t, hasOperation, "Path '%s' should have at least one operation", path)
		}
	})

	t.Run("Component Schemas", func(t *testing.T) {
		if tf.spec.Components != nil && tf.spec.Components.Schemas != nil {
			for schemaName, schema := range tf.spec.Components.Schemas {
				assert.NotNil(t, schema, "Schema '%s' should not be nil", schemaName)
				tf.validateSchema(t, schemaName, schema)
			}
		}
	})

	t.Run("Security Schemes", func(t *testing.T) {
		if tf.spec.Components != nil && tf.spec.Components.SecuritySchemes != nil {
			for schemeName, scheme := range tf.spec.Components.SecuritySchemes {
				assert.NotEmpty(t, scheme.Type, "Security scheme '%s' should have a type", schemeName)
				tf.validateSecurityScheme(t, schemeName, scheme)
			}
		}
	})
}

// validateSchema validates an individual schema
func (tf *TestFramework) validateSchema(t *testing.T, name string, schema *Schema) {
	if schema.Ref != "" {
		// Reference schema
		assert.True(t, strings.HasPrefix(schema.Ref, "#/components/schemas/"),
			"Schema '%s' reference should start with '#/components/schemas/'", name)
	} else if schema.Type != "" {
		// Type-based schema
		validTypes := []string{"string", "number", "integer", "boolean", "array", "object"}
		assert.Contains(t, validTypes, schema.Type,
			"Schema '%s' should have a valid type", name)

		if schema.Type == "array" {
			assert.NotNil(t, schema.Items, "Array schema '%s' should have items defined", name)
		}
	}
}

// validateSecurityScheme validates a security scheme
func (tf *TestFramework) validateSecurityScheme(t *testing.T, name string, scheme SecurityScheme) {
	validTypes := []string{"apiKey", "http", "oauth2", "openIdConnect"}
	assert.Contains(t, validTypes, scheme.Type,
		"Security scheme '%s' should have a valid type", name)

	switch scheme.Type {
	case "apiKey":
		assert.NotEmpty(t, scheme.Name, "API key scheme '%s' should have a name", name)
		assert.Contains(t, []string{"query", "header", "cookie"}, scheme.In,
			"API key scheme '%s' should have valid 'in' location", name)
	case "http":
		assert.NotEmpty(t, scheme.Scheme, "HTTP scheme '%s' should have a scheme", name)
	case "oauth2":
		assert.NotNil(t, scheme.Flows, "OAuth2 scheme '%s' should have flows defined", name)
	}
}

// TestEndpointContract tests an endpoint against its OpenAPI specification
func (tf *TestFramework) TestEndpointContract(t *testing.T, method, path string, requestBody interface{}, expectedStatus int) {
	if tf.server == nil {
		t.Skip("No test server configured")
		return
	}

	// Find the operation in the spec
	pathItem, exists := tf.spec.Paths[path]
	if !exists {
		t.Errorf("Path '%s' not found in OpenAPI specification", path)
		return
	}

	var operation *Operation
	switch strings.ToUpper(method) {
	case "GET":
		operation = pathItem.Get
	case "POST":
		operation = pathItem.Post
	case "PUT":
		operation = pathItem.Put
	case "DELETE":
		operation = pathItem.Delete
	case "PATCH":
		operation = pathItem.Patch
	case "OPTIONS":
		operation = pathItem.Options
	case "HEAD":
		operation = pathItem.Head
	case "TRACE":
		operation = pathItem.Trace
	}

	if operation == nil {
		t.Errorf("Operation '%s %s' not found in OpenAPI specification", method, path)
		return
	}

	// Make the request
	url := tf.server.URL + path
	var body io.Reader

	if requestBody != nil {
		bodyBytes, err := json.Marshal(requestBody)
		require.NoError(t, err)
		body = bytes.NewBuffer(bodyBytes)
	}

	req, err := http.NewRequest(method, url, body)
	require.NoError(t, err)

	if requestBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := tf.client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Validate response status
	assert.Equal(t, expectedStatus, resp.StatusCode,
		"Response status should match expected for %s %s", method, path)

	// Validate response against schema
	tf.validateResponseAgainstSchema(t, operation, resp)
}

// validateResponseAgainstSchema validates a response against its OpenAPI schema
func (tf *TestFramework) validateResponseAgainstSchema(t *testing.T, operation *Operation, resp *http.Response) {
	statusCode := fmt.Sprintf("%d", resp.StatusCode)

	response, exists := operation.Responses[statusCode]
	if !exists {
		// Try default response
		if defaultResp, hasDefault := operation.Responses["default"]; hasDefault {
			response = defaultResp
		} else {
			t.Logf("No response schema defined for status %s", statusCode)
			return
		}
	}

	// Check content type
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		return // No content to validate
	}

	// Find matching media type
	var mediaType MediaType
	var found bool
	for ct, mt := range response.Content {
		if strings.Contains(contentType, ct) {
			mediaType = mt
			found = true
			break
		}
	}

	if !found {
		t.Logf("No schema defined for content type %s", contentType)
		return
	}

	if mediaType.Schema == nil {
		return // No schema to validate against
	}

	// Read response body
	bodyBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	if len(bodyBytes) == 0 {
		return // No content to validate
	}

	// Parse JSON response
	var responseData interface{}
	err = json.Unmarshal(bodyBytes, &responseData)
	require.NoError(t, err, "Response should be valid JSON")

	// Validate against schema (basic validation)
	tf.validateDataAgainstSchema(t, responseData, mediaType.Schema, "response")
}

// validateDataAgainstSchema performs basic schema validation
func (tf *TestFramework) validateDataAgainstSchema(t *testing.T, data interface{}, schema *Schema, context string) {
	if schema.Ref != "" {
		// Reference schema - would need to resolve reference
		return
	}

	switch schema.Type {
	case "object":
		dataMap, ok := data.(map[string]interface{})
		assert.True(t, ok, "%s should be an object", context)

		if ok && schema.Properties != nil {
			for propName, propSchema := range schema.Properties {
				if value, exists := dataMap[propName]; exists {
					tf.validateDataAgainstSchema(t, value, propSchema, fmt.Sprintf("%s.%s", context, propName))
				}
			}
		}

	case "array":
		dataSlice, ok := data.([]interface{})
		assert.True(t, ok, "%s should be an array", context)

		if ok && schema.Items != nil {
			for i, item := range dataSlice {
				tf.validateDataAgainstSchema(t, item, schema.Items, fmt.Sprintf("%s[%d]", context, i))
			}
		}

	case "string":
		_, ok := data.(string)
		assert.True(t, ok, "%s should be a string", context)

	case "number":
		_, ok := data.(float64)
		assert.True(t, ok, "%s should be a number", context)

	case "integer":
		value, ok := data.(float64)
		assert.True(t, ok, "%s should be a number", context)
		if ok {
			assert.Equal(t, value, float64(int64(value)), "%s should be an integer", context)
		}

	case "boolean":
		_, ok := data.(bool)
		assert.True(t, ok, "%s should be a boolean", context)
	}
}

// TestAllEndpoints tests all endpoints defined in the specification
func (tf *TestFramework) TestAllEndpoints(t *testing.T, authToken string) {
	if tf.server == nil {
		t.Skip("No test server configured")
		return
	}

	for path, pathItem := range tf.spec.Paths {
		operations := map[string]*Operation{
			"GET":    pathItem.Get,
			"POST":   pathItem.Post,
			"PUT":    pathItem.Put,
			"DELETE": pathItem.Delete,
			"PATCH":  pathItem.Patch,
		}

		for method, operation := range operations {
			if operation == nil {
				continue
			}

			t.Run(fmt.Sprintf("%s %s", method, path), func(t *testing.T) {
				tf.testEndpoint(t, method, path, operation, authToken)
			})
		}
	}
}

// testEndpoint tests a specific endpoint
func (tf *TestFramework) testEndpoint(t *testing.T, method, path string, operation *Operation, authToken string) {
	// Replace path parameters with test values
	testPath := tf.replacePathParameters(path, operation)

	url := tf.server.URL + testPath

	// Create request
	var body io.Reader
	if operation.RequestBody != nil && (method == "POST" || method == "PUT" || method == "PATCH") {
		testBody := tf.generateTestRequestBody(operation.RequestBody)
		if testBody != nil {
			bodyBytes, _ := json.Marshal(testBody)
			body = bytes.NewBuffer(bodyBytes)
		}
	}

	req, err := http.NewRequest(method, url, body)
	require.NoError(t, err)

	// Add headers
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}

	// Add query parameters
	if len(operation.Parameters) > 0 {
		q := req.URL.Query()
		for _, param := range operation.Parameters {
			if param.In == "query" && !param.Required {
				// Add optional test values
				switch param.Schema.Type {
				case "integer":
					q.Set(param.Name, "1")
				case "string":
					q.Set(param.Name, "test")
				case "boolean":
					q.Set(param.Name, "true")
				}
			}
		}
		req.URL.RawQuery = q.Encode()
	}

	// Make request
	resp, err := tf.client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Validate response
	assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 600,
		"Response status should be valid HTTP status code")

	// Check if response status is documented
	statusCode := fmt.Sprintf("%d", resp.StatusCode)
	_, documented := operation.Responses[statusCode]
	if !documented {
		_, hasDefault := operation.Responses["default"]
		assert.True(t, hasDefault,
			"Response status %d should be documented for %s %s", resp.StatusCode, method, path)
	}
}

// replacePathParameters replaces path parameters with test values
func (tf *TestFramework) replacePathParameters(path string, operation *Operation) string {
	testPath := path

	for _, param := range operation.Parameters {
		if param.In == "path" {
			placeholder := "{" + param.Name + "}"
			testValue := tf.generateTestValue(param.Schema)
			testPath = strings.ReplaceAll(testPath, placeholder, fmt.Sprintf("%v", testValue))
		}
	}

	return testPath
}

// generateTestRequestBody generates test data for request body
func (tf *TestFramework) generateTestRequestBody(requestBody *RequestBody) interface{} {
	if requestBody.Content == nil {
		return nil
	}

	// Try JSON content first
	if mediaType, exists := requestBody.Content["application/json"]; exists && mediaType.Schema != nil {
		return tf.generateTestData(mediaType.Schema)
	}

	// Try other content types
	for _, mediaType := range requestBody.Content {
		if mediaType.Schema != nil {
			return tf.generateTestData(mediaType.Schema)
		}
	}

	return nil
}

// generateTestData generates test data based on schema
func (tf *TestFramework) generateTestData(schema *Schema) interface{} {
	if schema.Example != nil {
		return schema.Example
	}

	switch schema.Type {
	case "object":
		obj := make(map[string]interface{})
		if schema.Properties != nil {
			for propName, propSchema := range schema.Properties {
				obj[propName] = tf.generateTestData(propSchema)
			}
		}
		return obj

	case "array":
		if schema.Items != nil {
			return []interface{}{tf.generateTestData(schema.Items)}
		}
		return []interface{}{}

	case "string":
		if schema.Format == "email" {
			return "test@example.com"
		}
		if schema.Format == "date-time" {
			return "2024-01-01T00:00:00Z"
		}
		if schema.Format == "ulid" {
			return "01ARZ3NDEKTSV4RRFFQ69G5FAV"
		}
		return "test"

	case "integer":
		return 1

	case "number":
		return 1.0

	case "boolean":
		return true

	default:
		return nil
	}
}

// generateTestValue generates a test value for a parameter
func (tf *TestFramework) generateTestValue(schema *Schema) interface{} {
	if schema.Example != nil {
		return schema.Example
	}

	switch schema.Type {
	case "string":
		if schema.Format == "ulid" {
			return "01ARZ3NDEKTSV4RRFFQ69G5FAV"
		}
		return "test"
	case "integer":
		return 1
	case "number":
		return 1.0
	case "boolean":
		return true
	default:
		return "test"
	}
}

// BenchmarkSpecGeneration benchmarks OpenAPI specification generation
func (tf *TestFramework) BenchmarkSpecGeneration(b *testing.B) {
	if tf.generator == nil {
		b.Skip("No generator available for benchmarking")
		return
	}

	b.Run("JSON Generation", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := tf.generator.ToJSON()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("YAML Generation", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := tf.generator.ToYAML()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

// TestSchemaGeneration tests schema generation from Go types
func (tf *TestFramework) TestSchemaGeneration(t *testing.T, types map[string]reflect.Type) {
	if tf.generator == nil {
		t.Skip("No generator available for schema testing")
		return
	}

	schemaGen := NewSchemaGenerator(tf.generator)

	for typeName, goType := range types {
		t.Run(typeName, func(t *testing.T) {
			schema := schemaGen.GenerateSchema(goType)
			assert.NotNil(t, schema, "Schema should be generated for type %s", typeName)

			// Basic validation
			if schema.Type == "object" {
				assert.NotNil(t, schema.Properties, "Object schema should have properties")
			}

			// Check for ULID patterns
			if schema.Properties != nil {
				for propName, propSchema := range schema.Properties {
					if strings.HasSuffix(propName, "_id") || propName == "id" {
						assert.Equal(t, "string", propSchema.Type,
							"ID field should be string type")
						if propSchema.Format != "" {
							assert.Equal(t, "ulid", propSchema.Format,
								"ID field should have ULID format")
						}
					}
				}
			}
		})
	}
}

// MockGinEngine creates a mock Gin engine for testing
func (tf *TestFramework) MockGinEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()

	// Add basic routes for testing
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	engine.GET("/users", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"data": []gin.H{
				{"id": "01ARZ3NDEKTSV4RRFFQ69G5FAV", "name": "Test User"},
			},
		})
	})

	engine.POST("/users", func(c *gin.Context) {
		c.JSON(201, gin.H{
			"message": "User created",
			"data":    gin.H{"id": "01ARZ3NDEKTSV4RRFFQ69G5FAV"},
		})
	})

	return engine
}

// TestIntegration runs a complete integration test
func (tf *TestFramework) TestIntegration(t *testing.T) {
	// Create test engine
	engine := tf.MockGinEngine()

	// Create test server
	server := httptest.NewServer(engine)
	defer server.Close()

	tf.SetTestServer(server)

	// Test specification validity
	tf.TestSpecificationValidity(t)

	// Test individual endpoints
	tf.TestEndpointContract(t, "GET", "/health", nil, 200)
	tf.TestEndpointContract(t, "GET", "/users", nil, 200)
	tf.TestEndpointContract(t, "POST", "/users", map[string]interface{}{
		"name":  "Test User",
		"email": "test@example.com",
	}, 201)
}
