package middleware

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
	"github.com/tdewolff/minify/v2/json"
)

// RedirectIfAuthenticated redirects authenticated users away from guest-only routes
func RedirectIfAuthenticated() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if user is authenticated
		if user, exists := c.Get("user"); exists && user != nil {
			// Redirect to dashboard or home page
			redirectURL := c.DefaultQuery("redirect", "/dashboard")
			c.Redirect(http.StatusFound, redirectURL)
			c.Abort()
			return
		}
		c.Next()
	}
}

// JSONResponseMiddleware ensures API responses are in JSON format
func JSONResponseMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Set JSON content type
		c.Header("Content-Type", "application/json")

		// Continue to next middleware
		c.Next()

		// If no response was written, send a default JSON response
		if c.Writer.Status() == http.StatusOK && c.Writer.Size() == 0 {
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"message": "Request processed successfully",
			})
		}
	}
}

// CacheMiddleware provides HTTP caching with configurable TTL
func CacheMiddleware(ttlSeconds int) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only cache GET requests
		if c.Request.Method != http.MethodGet {
			c.Next()
			return
		}

		// Set cache headers
		c.Header("Cache-Control", fmt.Sprintf("public, max-age=%d", ttlSeconds))
		c.Header("Expires", time.Now().Add(time.Duration(ttlSeconds)*time.Second).Format(http.TimeFormat))

		// Add ETag for better caching
		etag := generateETag(c.Request.URL.Path)
		c.Header("ETag", etag)

		// Check if client has cached version
		if match := c.GetHeader("If-None-Match"); match == etag {
			c.Status(http.StatusNotModified)
			c.Abort()
			return
		}

		c.Next()
	}
}

// NoCacheMiddleware prevents caching of responses
func NoCacheMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		c.Header("Pragma", "no-cache")
		c.Header("Expires", "0")
		c.Next()
	}
}

// MinifyResponseMiddleware minifies HTML, CSS, and JavaScript responses
func MinifyResponseMiddleware() gin.HandlerFunc {
	m := minify.New()
	m.AddFunc("text/css", css.Minify)
	m.AddFunc("text/html", html.Minify)
	m.AddFunc("application/javascript", js.Minify)
	m.AddFunc("application/json", json.Minify)

	return func(c *gin.Context) {
		// Create a custom response writer
		writer := &minifyResponseWriter{
			ResponseWriter: c.Writer,
			minifier:       m,
		}
		c.Writer = writer

		c.Next()

		// Minify the response if applicable
		writer.minifyAndWrite()
	}
}

// CompressionMiddleware provides gzip compression for responses
func CompressionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if client accepts gzip
		if !strings.Contains(c.GetHeader("Accept-Encoding"), "gzip") {
			c.Next()
			return
		}

		// Set compression headers
		c.Header("Content-Encoding", "gzip")
		c.Header("Vary", "Accept-Encoding")

		// Create gzip writer
		gz := gzip.NewWriter(c.Writer)
		defer gz.Close()

		// Wrap the response writer
		c.Writer = &gzipResponseWriter{
			ResponseWriter: c.Writer,
			Writer:         gz,
		}

		c.Next()
	}
}

// RequestLoggingMiddleware logs detailed request information
func RequestLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Log request details
		fmt.Printf("[REQUEST] %s %s - %s - %s\n",
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
			c.GetHeader("User-Agent"))

		// Log request body for non-GET requests (be careful with sensitive data)
		if c.Request.Method != http.MethodGet && c.Request.ContentLength > 0 {
			body, _ := c.GetRawData()
			if len(body) > 0 && len(body) < 1024 { // Only log small bodies
				fmt.Printf("[REQUEST BODY] %s\n", string(body))
			}
			// Restore body for next middleware
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
		}

		c.Next()

		// Log response time
		duration := time.Since(start)
		fmt.Printf("[REQUEST COMPLETED] %s %s - %d - %v\n",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			duration)
	}
}

// ResponseLoggingMiddleware logs response information
func ResponseLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Create a custom response writer to capture response
		writer := &responseLoggingWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
		}
		c.Writer = writer

		c.Next()

		// Log response details
		fmt.Printf("[RESPONSE] %s %s - %d - %d bytes\n",
			c.Request.Method,
			c.Request.URL.Path,
			writer.Status(),
			writer.body.Len())

		// Log response body for debugging (be careful in production)
		if writer.body.Len() > 0 && writer.body.Len() < 1024 {
			fmt.Printf("[RESPONSE BODY] %s\n", writer.body.String())
		}
	}
}

// ValidateJSONMiddleware validates that request body is valid JSON
func ValidateJSONMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only validate JSON content type
		contentType := c.GetHeader("Content-Type")
		if !strings.Contains(contentType, "application/json") {
			c.Next()
			return
		}

		// Read and validate JSON
		body, err := c.GetRawData()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Failed to read request body",
			})
			c.Abort()
			return
		}

		// Validate JSON format
		var jsonData interface{}
		if err := json.Unmarshal(body, &jsonData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid JSON format",
				"details": err.Error(),
			})
			c.Abort()
			return
		}

		// Restore body for next middleware
		c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
		c.Next()
	}
}

// ValidateContentTypeMiddleware validates request content type
func ValidateContentTypeMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip for GET requests
		if c.Request.Method == http.MethodGet {
			c.Next()
			return
		}

		contentType := c.GetHeader("Content-Type")

		// Require content type for POST, PUT, PATCH
		if contentType == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Content-Type header is required",
			})
			c.Abort()
			return
		}

		// Validate common content types
		validTypes := []string{
			"application/json",
			"application/x-www-form-urlencoded",
			"multipart/form-data",
			"text/plain",
		}

		isValid := false
		for _, validType := range validTypes {
			if strings.Contains(contentType, validType) {
				isValid = true
				break
			}
		}

		if !isValid {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{
				"error":           "Unsupported content type",
				"supported_types": validTypes,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// ConvertEmptyStringsToNull converts empty strings to null in JSON requests
func ConvertEmptyStringsToNull() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only process JSON requests
		contentType := c.GetHeader("Content-Type")
		if !strings.Contains(contentType, "application/json") {
			c.Next()
			return
		}

		// Read request body
		body, err := c.GetRawData()
		if err != nil {
			c.Next()
			return
		}

		// Parse JSON
		var data interface{}
		if err := json.Unmarshal(body, &data); err != nil {
			// Restore original body if parsing fails
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
			c.Next()
			return
		}

		// Convert empty strings to nil
		convertedData := convertEmptyStrings(data)

		// Marshal back to JSON
		convertedBody, err := json.Marshal(convertedData)
		if err != nil {
			// Restore original body if marshaling fails
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
			c.Next()
			return
		}

		// Replace request body
		c.Request.Body = io.NopCloser(bytes.NewBuffer(convertedBody))
		c.Request.ContentLength = int64(len(convertedBody))

		c.Next()
	}
}

// Helper types and functions

type minifyResponseWriter struct {
	gin.ResponseWriter
	minifier *minify.M
	body     bytes.Buffer
}

func (w *minifyResponseWriter) Write(data []byte) (int, error) {
	return w.body.Write(data)
}

func (w *minifyResponseWriter) minifyAndWrite() {
	contentType := w.Header().Get("Content-Type")

	// Try to minify based on content type
	if minified, err := w.minifier.Bytes(contentType, w.body.Bytes()); err == nil {
		w.ResponseWriter.Write(minified)
	} else {
		w.ResponseWriter.Write(w.body.Bytes())
	}
}

type gzipResponseWriter struct {
	gin.ResponseWriter
	Writer io.Writer
}

func (w *gzipResponseWriter) Write(data []byte) (int, error) {
	return w.Writer.Write(data)
}

type responseLoggingWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseLoggingWriter) Write(data []byte) (int, error) {
	w.body.Write(data)
	return w.ResponseWriter.Write(data)
}

// generateETag generates a simple ETag for caching
func generateETag(path string) string {
	// Simple ETag generation based on path and current time
	// In production, you might want to use content hash
	return fmt.Sprintf(`"%x"`, time.Now().Unix())
}

// convertEmptyStrings recursively converts empty strings to nil
func convertEmptyStrings(data interface{}) interface{} {
	switch v := data.(type) {
	case string:
		if v == "" {
			return nil
		}
		return v
	case map[string]interface{}:
		result := make(map[string]interface{})
		for key, value := range v {
			result[key] = convertEmptyStrings(value)
		}
		return result
	case []interface{}:
		result := make([]interface{}, len(v))
		for i, value := range v {
			result[i] = convertEmptyStrings(value)
		}
		return result
	default:
		return v
	}
}

// RoleMiddleware checks if user has a specific role
func RoleMiddleware(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		user, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		// Check user role (this would depend on your user model)
		// For now, this is a placeholder implementation
		userRole := getUserRole(user)
		if userRole != requiredRole && requiredRole != "" {
			c.JSON(http.StatusForbidden, gin.H{
				"error":         "Insufficient permissions",
				"required_role": requiredRole,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// PermissionMiddleware checks if user has a specific permission
func PermissionMiddleware(requiredPermission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		user, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		// Check user permissions (this would depend on your user model)
		// For now, this is a placeholder implementation
		if !userHasPermission(user, requiredPermission) && requiredPermission != "" {
			c.JSON(http.StatusForbidden, gin.H{
				"error":               "Insufficient permissions",
				"required_permission": requiredPermission,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireActiveUser ensures the user account is active
func RequireActiveUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		user, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		// Check if user is active (this would depend on your user model)
		if !isUserActive(user) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Account is not active",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireEmailVerification ensures the user's email is verified
func RequireEmailVerification() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		user, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		// Check if email is verified (this would depend on your user model)
		if !isEmailVerified(user) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Email verification required",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// Helper functions (these would be implemented based on your user model)

func getUserRole(user interface{}) string {
	// Placeholder implementation
	// In a real application, you would extract the role from the user object
	return "user"
}

func userHasPermission(user interface{}, permission string) bool {
	// Placeholder implementation
	// In a real application, you would check the user's permissions
	return true
}

func isUserActive(user interface{}) bool {
	// Placeholder implementation
	// In a real application, you would check if the user account is active
	return true
}

func isEmailVerified(user interface{}) bool {
	// Placeholder implementation
	// In a real application, you would check if the user's email is verified
	return true
}
