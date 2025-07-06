package testing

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
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// TestCase represents a base test case with common functionality
type TestCase struct {
	T          *testing.T
	App        *gin.Engine
	DB         *gorm.DB
	Logger     logger.Logger
	Mocks      map[string]*mock.Mock
	TestData   map[string]interface{}
	Factories  map[string]*database.Factory
	Assertions *Assertions
}

// HTTPTestCase represents an HTTP test case
type HTTPTestCase struct {
	*TestCase
	Request  *http.Request
	Response *httptest.ResponseRecorder
	Client   *HTTPClient
}

// DatabaseTestCase represents a database test case
type DatabaseTestCase struct {
	*TestCase
	Transaction *gorm.DB
	Seeded      map[string][]interface{}
}

// Assertions provides custom assertions for testing
type Assertions struct {
	t *testing.T
}

// HTTPClient provides methods for making HTTP requests in tests
type HTTPClient struct {
	engine *gin.Engine
	t      *testing.T
}

// MockManager manages mocks for testing
type MockManager struct {
	mocks map[string]*mock.Mock
}

// TestConfig represents test configuration
type TestConfig struct {
	DatabaseURL     string
	TestDatabase    string
	SeedDatabase    bool
	RefreshDatabase bool
	UseTransactions bool
	LogLevel        string
}

// NewTestCase creates a new test case
func NewTestCase(t *testing.T, app *gin.Engine, db *gorm.DB, logger logger.Logger) *TestCase {
	return &TestCase{
		T:          t,
		App:        app,
		DB:         db,
		Logger:     logger,
		Mocks:      make(map[string]*mock.Mock),
		TestData:   make(map[string]interface{}),
		Factories:  make(map[string]*database.Factory),
		Assertions: NewAssertions(t),
	}
}

// NewHTTPTestCase creates a new HTTP test case
func NewHTTPTestCase(t *testing.T, app *gin.Engine, db *gorm.DB, logger logger.Logger) *HTTPTestCase {
	testCase := NewTestCase(t, app, db, logger)
	return &HTTPTestCase{
		TestCase: testCase,
		Client:   NewHTTPClient(app, t),
	}
}

// NewDatabaseTestCase creates a new database test case
func NewDatabaseTestCase(t *testing.T, app *gin.Engine, db *gorm.DB, logger logger.Logger) *DatabaseTestCase {
	testCase := NewTestCase(t, app, db, logger)
	return &DatabaseTestCase{
		TestCase: testCase,
		Seeded:   make(map[string][]interface{}),
	}
}

// NewAssertions creates new assertions
func NewAssertions(t *testing.T) *Assertions {
	return &Assertions{t: t}
}

// NewHTTPClient creates a new HTTP client for testing
func NewHTTPClient(engine *gin.Engine, t *testing.T) *HTTPClient {
	return &HTTPClient{
		engine: engine,
		t:      t,
	}
}

// HTTP Test Methods

// Get makes a GET request
func (c *HTTPClient) Get(url string, headers ...map[string]string) *HTTPResponse {
	return c.makeRequest("GET", url, nil, headers...)
}

// Post makes a POST request
func (c *HTTPClient) Post(url string, body interface{}, headers ...map[string]string) *HTTPResponse {
	return c.makeRequest("POST", url, body, headers...)
}

// Put makes a PUT request
func (c *HTTPClient) Put(url string, body interface{}, headers ...map[string]string) *HTTPResponse {
	return c.makeRequest("PUT", url, body, headers...)
}

// Patch makes a PATCH request
func (c *HTTPClient) Patch(url string, body interface{}, headers ...map[string]string) *HTTPResponse {
	return c.makeRequest("PATCH", url, body, headers...)
}

// Delete makes a DELETE request
func (c *HTTPClient) Delete(url string, headers ...map[string]string) *HTTPResponse {
	return c.makeRequest("DELETE", url, nil, headers...)
}

// makeRequest makes an HTTP request
func (c *HTTPClient) makeRequest(method, url string, body interface{}, headers ...map[string]string) *HTTPResponse {
	var bodyReader io.Reader

	if body != nil {
		switch v := body.(type) {
		case string:
			bodyReader = strings.NewReader(v)
		case []byte:
			bodyReader = bytes.NewReader(v)
		default:
			jsonBody, err := json.Marshal(body)
			if err != nil {
				c.t.Fatalf("Failed to marshal request body: %v", err)
			}
			bodyReader = bytes.NewReader(jsonBody)
		}
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		c.t.Fatalf("Failed to create request: %v", err)
	}

	// Set default content type for JSON
	if body != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	// Apply headers
	for _, headerMap := range headers {
		for key, value := range headerMap {
			req.Header.Set(key, value)
		}
	}

	// Record the response
	recorder := httptest.NewRecorder()
	c.engine.ServeHTTP(recorder, req)

	return &HTTPResponse{
		ResponseRecorder: recorder,
		t:                c.t,
	}
}

// HTTPResponse wraps httptest.ResponseRecorder with additional methods
type HTTPResponse struct {
	*httptest.ResponseRecorder
	t *testing.T
}

// AssertStatus asserts the response status code
func (r *HTTPResponse) AssertStatus(expectedStatus int) *HTTPResponse {
	assert.Equal(r.t, expectedStatus, r.Code, "Expected status %d, got %d", expectedStatus, r.Code)
	return r
}

// AssertOK asserts the response is 200 OK
func (r *HTTPResponse) AssertOK() *HTTPResponse {
	return r.AssertStatus(http.StatusOK)
}

// AssertCreated asserts the response is 201 Created
func (r *HTTPResponse) AssertCreated() *HTTPResponse {
	return r.AssertStatus(http.StatusCreated)
}

// AssertNotFound asserts the response is 404 Not Found
func (r *HTTPResponse) AssertNotFound() *HTTPResponse {
	return r.AssertStatus(http.StatusNotFound)
}

// AssertUnauthorized asserts the response is 401 Unauthorized
func (r *HTTPResponse) AssertUnauthorized() *HTTPResponse {
	return r.AssertStatus(http.StatusUnauthorized)
}

// AssertForbidden asserts the response is 403 Forbidden
func (r *HTTPResponse) AssertForbidden() *HTTPResponse {
	return r.AssertStatus(http.StatusForbidden)
}

// AssertUnprocessableEntity asserts the response is 422 Unprocessable Entity
func (r *HTTPResponse) AssertUnprocessableEntity() *HTTPResponse {
	return r.AssertStatus(http.StatusUnprocessableEntity)
}

// AssertJSON asserts the response contains JSON
func (r *HTTPResponse) AssertJSON(expected interface{}) *HTTPResponse {
	var actual interface{}
	err := json.Unmarshal(r.Body.Bytes(), &actual)
	assert.NoError(r.t, err, "Response body is not valid JSON")
	assert.Equal(r.t, expected, actual, "JSON response does not match expected")
	return r
}

// AssertJSONPath asserts a specific JSON path contains expected value
func (r *HTTPResponse) AssertJSONPath(path string, expected interface{}) *HTTPResponse {
	var data map[string]interface{}
	err := json.Unmarshal(r.Body.Bytes(), &data)
	assert.NoError(r.t, err, "Response body is not valid JSON")

	actual := getJSONPath(data, path)
	assert.Equal(r.t, expected, actual, "JSON path %s does not match expected value", path)
	return r
}

// AssertJSONStructure asserts the JSON structure matches expected
func (r *HTTPResponse) AssertJSONStructure(expected map[string]interface{}) *HTTPResponse {
	var actual map[string]interface{}
	err := json.Unmarshal(r.Body.Bytes(), &actual)
	assert.NoError(r.t, err, "Response body is not valid JSON")

	assertJSONStructure(r.t, expected, actual, "")
	return r
}

// AssertHeader asserts a header value
func (r *HTTPResponse) AssertHeader(header, expected string) *HTTPResponse {
	actual := r.Header().Get(header)
	assert.Equal(r.t, expected, actual, "Header %s does not match expected value", header)
	return r
}

// AssertHeaderExists asserts a header exists
func (r *HTTPResponse) AssertHeaderExists(header string) *HTTPResponse {
	actual := r.Header().Get(header)
	assert.NotEmpty(r.t, actual, "Header %s does not exist", header)
	return r
}

// AssertCookie asserts a cookie value
func (r *HTTPResponse) AssertCookie(name, expected string) *HTTPResponse {
	cookies := r.Result().Cookies()
	for _, cookie := range cookies {
		if cookie.Name == name {
			assert.Equal(r.t, expected, cookie.Value, "Cookie %s does not match expected value", name)
			return r
		}
	}
	r.t.Errorf("Cookie %s not found", name)
	return r
}

// GetJSON returns the response body as parsed JSON
func (r *HTTPResponse) GetJSON() map[string]interface{} {
	var data map[string]interface{}
	err := json.Unmarshal(r.Body.Bytes(), &data)
	if err != nil {
		r.t.Fatalf("Failed to parse JSON response: %v", err)
	}
	return data
}

// Database Test Methods

// BeginTransaction starts a database transaction for testing
func (tc *DatabaseTestCase) BeginTransaction() {
	tc.Transaction = tc.DB.Begin()
}

// RollbackTransaction rolls back the test transaction
func (tc *DatabaseTestCase) RollbackTransaction() {
	if tc.Transaction != nil {
		tc.Transaction.Rollback()
	}
}

// Seed seeds the database with test data
func (tc *DatabaseTestCase) Seed(model string, data []interface{}) {
	for _, item := range data {
		if err := tc.DB.Create(item).Error; err != nil {
			tc.T.Fatalf("Failed to seed %s: %v", model, err)
		}
	}
	tc.Seeded[model] = data
}

// SeedFactory seeds using a factory
func (tc *DatabaseTestCase) SeedFactory(factoryName string, count int) []interface{} {
	factory, exists := tc.Factories[factoryName]
	if !exists {
		tc.T.Fatalf("Factory %s not found", factoryName)
	}

	factory.Count(count)
	result, err := factory.Create()
	if err != nil {
		tc.T.Fatalf("Failed to create %s using factory: %v", factoryName, err)
	}

	// Convert result to slice
	var items []interface{}
	if reflect.TypeOf(result).Kind() == reflect.Slice {
		slice := reflect.ValueOf(result)
		for i := 0; i < slice.Len(); i++ {
			items = append(items, slice.Index(i).Interface())
		}
	} else {
		items = append(items, result)
	}

	tc.Seeded[factoryName] = items
	return items
}

// AssertDatabaseHas asserts that a record exists in the database
func (tc *DatabaseTestCase) AssertDatabaseHas(model interface{}, conditions map[string]interface{}) {
	db := tc.DB
	if tc.Transaction != nil {
		db = tc.Transaction
	}

	query := db.Model(model)
	for key, value := range conditions {
		query = query.Where(fmt.Sprintf("%s = ?", key), value)
	}

	var count int64
	query.Count(&count)
	assert.Greater(tc.T, count, int64(0), "Expected record not found in database")
}

// AssertDatabaseMissing asserts that a record does not exist in the database
func (tc *DatabaseTestCase) AssertDatabaseMissing(model interface{}, conditions map[string]interface{}) {
	db := tc.DB
	if tc.Transaction != nil {
		db = tc.Transaction
	}

	query := db.Model(model)
	for key, value := range conditions {
		query = query.Where(fmt.Sprintf("%s = ?", key), value)
	}

	var count int64
	query.Count(&count)
	assert.Equal(tc.T, int64(0), count, "Unexpected record found in database")
}

// AssertDatabaseCount asserts the count of records in the database
func (tc *DatabaseTestCase) AssertDatabaseCount(model interface{}, expected int64) {
	db := tc.DB
	if tc.Transaction != nil {
		db = tc.Transaction
	}

	var count int64
	db.Model(model).Count(&count)
	assert.Equal(tc.T, expected, count, "Database count does not match expected")
}

// Mock Methods

// Mock creates a new mock for the given interface
func (tc *TestCase) Mock(name string, mockType interface{}) *mock.Mock {
	mockObj := &mock.Mock{}
	tc.Mocks[name] = mockObj
	return mockObj
}

// GetMock retrieves a mock by name
func (tc *TestCase) GetMock(name string) *mock.Mock {
	return tc.Mocks[name]
}

// Factory Methods

// RegisterFactory registers a factory for testing
func (tc *TestCase) RegisterFactory(name string, factory *database.Factory) {
	tc.Factories[name] = factory
}

// GetFactory retrieves a factory by name
func (tc *TestCase) GetFactory(name string) *database.Factory {
	return tc.Factories[name]
}

// Custom Assertions

// AssertArrayContains asserts that an array contains a value
func (a *Assertions) AssertArrayContains(array interface{}, value interface{}, msgAndArgs ...interface{}) {
	slice := reflect.ValueOf(array)
	if slice.Kind() != reflect.Slice {
		a.t.Errorf("Expected slice, got %T", array)
		return
	}

	for i := 0; i < slice.Len(); i++ {
		if reflect.DeepEqual(slice.Index(i).Interface(), value) {
			return
		}
	}

	a.t.Errorf("Array does not contain expected value: %v", value)
}

// AssertArrayNotContains asserts that an array does not contain a value
func (a *Assertions) AssertArrayNotContains(array interface{}, value interface{}, msgAndArgs ...interface{}) {
	slice := reflect.ValueOf(array)
	if slice.Kind() != reflect.Slice {
		a.t.Errorf("Expected slice, got %T", array)
		return
	}

	for i := 0; i < slice.Len(); i++ {
		if reflect.DeepEqual(slice.Index(i).Interface(), value) {
			a.t.Errorf("Array contains unexpected value: %v", value)
			return
		}
	}
}

// AssertStringContains asserts that a string contains a substring
func (a *Assertions) AssertStringContains(str, substr string, msgAndArgs ...interface{}) {
	assert.Contains(a.t, str, substr, msgAndArgs...)
}

// AssertStringNotContains asserts that a string does not contain a substring
func (a *Assertions) AssertStringNotContains(str, substr string, msgAndArgs ...interface{}) {
	assert.NotContains(a.t, str, substr, msgAndArgs...)
}

// AssertTimeBetween asserts that a time is between two other times
func (a *Assertions) AssertTimeBetween(actual, start, end time.Time, msgAndArgs ...interface{}) {
	assert.True(a.t, actual.After(start) && actual.Before(end),
		"Time %v is not between %v and %v", actual, start, end)
}

// Helper functions

// getJSONPath retrieves a value from a JSON object using dot notation
func getJSONPath(data map[string]interface{}, path string) interface{} {
	parts := strings.Split(path, ".")
	current := data

	for i, part := range parts {
		if i == len(parts)-1 {
			return current[part]
		}

		if next, ok := current[part].(map[string]interface{}); ok {
			current = next
		} else {
			return nil
		}
	}

	return nil
}

// assertJSONStructure recursively asserts JSON structure
func assertJSONStructure(t *testing.T, expected, actual map[string]interface{}, path string) {
	for key, expectedValue := range expected {
		currentPath := key
		if path != "" {
			currentPath = path + "." + key
		}

		actualValue, exists := actual[key]
		assert.True(t, exists, "Key %s not found in JSON at path %s", key, currentPath)

		if expectedMap, ok := expectedValue.(map[string]interface{}); ok {
			if actualMap, ok := actualValue.(map[string]interface{}); ok {
				assertJSONStructure(t, expectedMap, actualMap, currentPath)
			} else {
				t.Errorf("Expected object at %s, got %T", currentPath, actualValue)
			}
		}
	}
}

// Test Utilities

// WithTimeout runs a test with a timeout
func WithTimeout(t *testing.T, timeout time.Duration, fn func()) {
	done := make(chan bool, 1)

	go func() {
		fn()
		done <- true
	}()

	select {
	case <-done:
		// Test completed successfully
	case <-time.After(timeout):
		t.Fatalf("Test timed out after %v", timeout)
	}
}

// Parallel runs tests in parallel
func Parallel(t *testing.T, tests ...func(*testing.T)) {
	for i, test := range tests {
		t.Run(fmt.Sprintf("parallel_%d", i), func(t *testing.T) {
			t.Parallel()
			test(t)
		})
	}
}

// Benchmark runs a benchmark test
func Benchmark(b *testing.B, fn func()) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fn()
	}
}

// TestSuite represents a collection of related tests
type TestSuite struct {
	Name     string
	Tests    []TestFunc
	Setup    func(*TestCase)
	Teardown func(*TestCase)
}

// TestFunc represents a test function
type TestFunc struct {
	Name string
	Func func(*TestCase)
}

// Run runs the test suite
func (ts *TestSuite) Run(t *testing.T, app *gin.Engine, db *gorm.DB, logger logger.Logger) {
	for _, test := range ts.Tests {
		t.Run(test.Name, func(t *testing.T) {
			testCase := NewTestCase(t, app, db, logger)

			if ts.Setup != nil {
				ts.Setup(testCase)
			}

			test.Func(testCase)

			if ts.Teardown != nil {
				ts.Teardown(testCase)
			}
		})
	}
}
