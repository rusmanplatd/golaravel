package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// ActivityLogConfig holds configuration for activity logging
type ActivityLogConfig struct {
	LogName         string
	Description     string
	LogBody         bool
	LogHeaders      bool
	LogParams       bool
	LogQuery        bool
	LogResponse     bool
	LogUserAgent    bool
	LogIP           bool
	SkipSuccessOnly bool
	SkipPaths       []string
	OnlyMethods     []string
	Properties      map[string]interface{}
}

// DefaultActivityLogConfig returns default configuration
func DefaultActivityLogConfig() *ActivityLogConfig {
	return &ActivityLogConfig{
		LogName:         "default",
		Description:     "HTTP Request",
		LogBody:         true,
		LogHeaders:      false,
		LogParams:       true,
		LogQuery:        true,
		LogResponse:     false,
		LogUserAgent:    true,
		LogIP:           true,
		SkipSuccessOnly: false,
		SkipPaths:       []string{"/health", "/metrics"},
		OnlyMethods:     []string{},
		Properties:      make(map[string]interface{}),
	}
}

// ActivityLogMiddleware creates middleware for logging activities
func ActivityLogMiddleware(config *ActivityLogConfig) gin.HandlerFunc {
	if config == nil {
		config = DefaultActivityLogConfig()
	}

	return func(c *gin.Context) {
		// Skip if path is in skip list
		for _, skipPath := range config.SkipPaths {
			if strings.HasPrefix(c.Request.URL.Path, skipPath) {
				c.Next()
				return
			}
		}

		// Skip if method is not in only methods list (if specified)
		if len(config.OnlyMethods) > 0 {
			methodFound := false
			for _, method := range config.OnlyMethods {
				if c.Request.Method == method {
					methodFound = true
					break
				}
			}
			if !methodFound {
				c.Next()
				return
			}
		}

		startTime := time.Now()

		// Capture request body if needed
		var requestBody []byte
		if config.LogBody && c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// Capture response body if needed
		var responseBody *bytes.Buffer
		var writer gin.ResponseWriter
		if config.LogResponse {
			responseBody = new(bytes.Buffer)
			writer = &responseBodyWriter{
				ResponseWriter: c.Writer,
				body:           responseBody,
			}
			c.Writer = writer
		}

		// Process request
		c.Next()

		// Log the activity
		go logActivity(c, config, startTime, requestBody, responseBody)
	}
}

// responseBodyWriter captures response body
type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseBodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// logActivity logs the activity to database
func logActivity(c *gin.Context, config *ActivityLogConfig, startTime time.Time, requestBody []byte, responseBody *bytes.Buffer) {
	// Get user from context
	var userID string
	if userValue, exists := c.Get("user"); exists {
		if user, ok := userValue.(*models.User); ok {
			userID = user.ID
		}
	}

	// Build properties
	properties := make(map[string]interface{})

	// Copy config properties
	for k, v := range config.Properties {
		properties[k] = v
	}

	// Add request information
	properties["method"] = c.Request.Method
	properties["url"] = c.Request.URL.String()
	properties["path"] = c.Request.URL.Path
	properties["status_code"] = c.Writer.Status()
	properties["duration_ms"] = time.Since(startTime).Milliseconds()

	// Add IP if configured
	if config.LogIP {
		properties["ip_address"] = c.ClientIP()
		properties["remote_addr"] = c.Request.RemoteAddr
	}

	// Add user agent if configured
	if config.LogUserAgent {
		properties["user_agent"] = c.Request.UserAgent()
	}

	// Add headers if configured
	if config.LogHeaders {
		headers := make(map[string]interface{})
		for key, values := range c.Request.Header {
			if len(values) == 1 {
				headers[key] = values[0]
			} else {
				headers[key] = values
			}
		}
		properties["headers"] = headers
	}

	// Add query parameters if configured
	if config.LogQuery && len(c.Request.URL.RawQuery) > 0 {
		properties["query"] = c.Request.URL.RawQuery

		queryParams := make(map[string]interface{})
		for key, values := range c.Request.URL.Query() {
			if len(values) == 1 {
				queryParams[key] = values[0]
			} else {
				queryParams[key] = values
			}
		}
		properties["query_params"] = queryParams
	}

	// Add URL parameters if configured
	if config.LogParams {
		params := make(map[string]interface{})
		for _, param := range c.Params {
			params[param.Key] = param.Value
		}
		if len(params) > 0 {
			properties["params"] = params
		}
	}

	// Add request body if configured
	if config.LogBody && len(requestBody) > 0 {
		contentType := c.Request.Header.Get("Content-Type")
		if strings.Contains(contentType, "application/json") {
			var jsonBody interface{}
			if err := json.Unmarshal(requestBody, &jsonBody); err == nil {
				properties["request_body"] = jsonBody
			} else {
				properties["request_body"] = string(requestBody)
			}
		} else {
			properties["request_body"] = string(requestBody)
		}
	}

	// Add response body if configured
	if config.LogResponse && responseBody != nil && responseBody.Len() > 0 {
		responseData := responseBody.String()
		contentType := c.Writer.Header().Get("Content-Type")
		if strings.Contains(contentType, "application/json") {
			var jsonResponse interface{}
			if err := json.Unmarshal([]byte(responseData), &jsonResponse); err == nil {
				properties["response_body"] = jsonResponse
			} else {
				properties["response_body"] = responseData
			}
		} else {
			properties["response_body"] = responseData
		}
	}

	// Skip logging if configured to skip success only and request was successful
	if config.SkipSuccessOnly && c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
		return
	}

	// Create activity log entry
	activityLog := &models.ActivityLog{
		LogName:     config.LogName,
		Description: config.Description,
		Event:       getEventName(c),
		Properties:  properties,
		CauserType:  "User",
		CauserID:    helpers.StringPtr(userID),
		SubjectType: getSubjectType(c),
		SubjectID:   getSubjectID(c),
	}

	// Save to database
	repo := repositories.NewActivityLogRepository(nil) // Assuming repository doesn't need DB connection here
	repo.Create(activityLog)
}

// getEventName determines event name based on HTTP method and path
func getEventName(c *gin.Context) string {
	method := c.Request.Method
	path := c.Request.URL.Path

	// Remove leading slash and replace slashes with dots
	event := strings.TrimPrefix(path, "/")
	event = strings.ReplaceAll(event, "/", ".")

	// Add method prefix
	switch method {
	case "GET":
		if strings.Contains(path, "/") && len(c.Params) > 0 {
			return "viewed." + event
		}
		return "listed." + event
	case "POST":
		return "created." + event
	case "PUT", "PATCH":
		return "updated." + event
	case "DELETE":
		return "deleted." + event
	default:
		return "accessed." + event
	}
}

// getSubjectType determines subject type from URL path
func getSubjectType(c *gin.Context) string {
	path := c.Request.URL.Path
	parts := strings.Split(strings.Trim(path, "/"), "/")

	if len(parts) > 0 {
		// Convert plural to singular and capitalize
		subject := strings.TrimSuffix(parts[0], "s")
		if subject != "" {
			return strings.Title(subject)
		}
	}

	return "Unknown"
}

// getSubjectID determines subject ID from URL parameters
func getSubjectID(c *gin.Context) string {
	// Try common ID parameter names
	idParams := []string{"id", "user_id", "tenant_id", "role_id", "permission_id", "file_id", "notification_id"}

	for _, param := range idParams {
		if id := c.Param(param); id != "" {
			return id
		}
	}

	return ""
}

// HTTPActivityLogMiddleware logs HTTP requests with default configuration
func HTTPActivityLogMiddleware() gin.HandlerFunc {
	return ActivityLogMiddleware(DefaultActivityLogConfig())
}

// AuthActivityLogMiddleware logs authentication activities
func AuthActivityLogMiddleware() gin.HandlerFunc {
	config := &ActivityLogConfig{
		LogName:         "auth",
		Description:     "Authentication Activity",
		LogBody:         true,
		LogHeaders:      false,
		LogParams:       true,
		LogQuery:        false,
		LogResponse:     false,
		LogUserAgent:    true,
		LogIP:           true,
		SkipSuccessOnly: false,
		OnlyMethods:     []string{"POST"},
		Properties: map[string]interface{}{
			"category": "authentication",
		},
	}
	return ActivityLogMiddleware(config)
}

// AdminActivityLogMiddleware logs admin activities
func AdminActivityLogMiddleware() gin.HandlerFunc {
	config := &ActivityLogConfig{
		LogName:         "admin",
		Description:     "Admin Activity",
		LogBody:         true,
		LogHeaders:      false,
		LogParams:       true,
		LogQuery:        true,
		LogResponse:     false,
		LogUserAgent:    true,
		LogIP:           true,
		SkipSuccessOnly: false,
		Properties: map[string]interface{}{
			"category": "administration",
		},
	}
	return ActivityLogMiddleware(config)
}

// SecurityActivityLogMiddleware logs security-related activities
func SecurityActivityLogMiddleware() gin.HandlerFunc {
	config := &ActivityLogConfig{
		LogName:         "security",
		Description:     "Security Activity",
		LogBody:         true,
		LogHeaders:      true,
		LogParams:       true,
		LogQuery:        true,
		LogResponse:     false,
		LogUserAgent:    true,
		LogIP:           true,
		SkipSuccessOnly: false,
		Properties: map[string]interface{}{
			"category": "security",
		},
	}
	return ActivityLogMiddleware(config)
}

// DataAccessActivityLogMiddleware logs data access activities
func DataAccessActivityLogMiddleware() gin.HandlerFunc {
	config := &ActivityLogConfig{
		LogName:         "data_access",
		Description:     "Data Access Activity",
		LogBody:         false,
		LogHeaders:      false,
		LogParams:       true,
		LogQuery:        true,
		LogResponse:     false,
		LogUserAgent:    false,
		LogIP:           true,
		SkipSuccessOnly: true,
		OnlyMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		Properties: map[string]interface{}{
			"category": "data_access",
		},
	}
	return ActivityLogMiddleware(config)
}

// ConditionalActivityLogMiddleware applies activity logging based on a condition
func ConditionalActivityLogMiddleware(condition func(*gin.Context) bool, config *ActivityLogConfig) gin.HandlerFunc {
	middleware := ActivityLogMiddleware(config)
	return func(c *gin.Context) {
		if condition(c) {
			middleware(c)
		} else {
			c.Next()
		}
	}
}

// UserActivityLogMiddleware logs user-specific activities
func UserActivityLogMiddleware() gin.HandlerFunc {
	return ConditionalActivityLogMiddleware(
		func(c *gin.Context) bool {
			// Only log if user is authenticated
			_, exists := c.Get("user")
			return exists
		},
		DefaultActivityLogConfig(),
	)
}

// APIActivityLogMiddleware logs API activities
func APIActivityLogMiddleware() gin.HandlerFunc {
	config := &ActivityLogConfig{
		LogName:         "api",
		Description:     "API Activity",
		LogBody:         true,
		LogHeaders:      false,
		LogParams:       true,
		LogQuery:        true,
		LogResponse:     false,
		LogUserAgent:    true,
		LogIP:           true,
		SkipSuccessOnly: false,
		SkipPaths:       []string{"/health", "/metrics", "/favicon.ico"},
		Properties: map[string]interface{}{
			"category": "api",
		},
	}
	return ActivityLogMiddleware(config)
}

// FailedRequestActivityLogMiddleware logs only failed requests
func FailedRequestActivityLogMiddleware() gin.HandlerFunc {
	return ConditionalActivityLogMiddleware(
		func(c *gin.Context) bool {
			// Log after request is processed
			return c.Writer.Status() >= 400
		},
		&ActivityLogConfig{
			LogName:         "failed_requests",
			Description:     "Failed Request",
			LogBody:         true,
			LogHeaders:      true,
			LogParams:       true,
			LogQuery:        true,
			LogResponse:     true,
			LogUserAgent:    true,
			LogIP:           true,
			SkipSuccessOnly: false,
			Properties: map[string]interface{}{
				"category": "error",
			},
		},
	)
}
